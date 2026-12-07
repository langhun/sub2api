package registrationprotection

const riskListQuery = `WITH ` + checkinCorrelationCTE + `,
	active_fingerprints AS (
		SELECT DISTINCT fingerprint_hash
		FROM custom_registration_fingerprint_events
		WHERE is_repeat = TRUE AND registered_at >= NOW() - INTERVAL '90 days'
	), fingerprint_users AS (
		SELECT e.user_id, COUNT(*) AS event_count, MAX(e.registered_at) AS last_event_at
		FROM custom_registration_fingerprint_events e
		JOIN active_fingerprints af USING (fingerprint_hash)
		WHERE e.user_id IS NOT NULL AND e.is_repeat = TRUE
		  AND e.registered_at >= NOW() - INTERVAL '90 days'
		GROUP BY e.user_id
	), fingerprint_members AS (
		SELECT e.fingerprint_hash, e.user_id, MAX(e.registered_at) AS last_registered_at
		FROM custom_registration_fingerprint_events e
		JOIN active_fingerprints af USING (fingerprint_hash)
		JOIN users active_user ON active_user.id = e.user_id AND active_user.deleted_at IS NULL
		WHERE e.user_id IS NOT NULL
		  AND e.registered_at >= NOW() - INTERVAL '90 days'
		GROUP BY e.fingerprint_hash, e.user_id
	), fingerprint_associated_users AS (
		SELECT DISTINCT user_id
		FROM fingerprint_members
	), fingerprint_members_ranked AS (
		SELECT fm.*,
		       row_number() OVER (
		           PARTITION BY fm.fingerprint_hash
		           ORDER BY fm.last_registered_at DESC, fm.user_id
		       ) AS member_order
		FROM fingerprint_members fm
	), cluster_pairs AS (
		SELECT network_hash, user_agent_hash,
		       COUNT(*) FILTER (WHERE registered_at >= NOW() - INTERVAL '6 hours') AS count_6h,
		       COUNT(*) FILTER (WHERE registered_at >= NOW() - INTERVAL '24 hours') AS count_24h
		FROM custom_registration_cluster_events
		WHERE registered_at >= NOW() - INTERVAL '24 hours'
		GROUP BY network_hash, user_agent_hash
		HAVING COUNT(*) FILTER (WHERE registered_at >= NOW() - INTERVAL '6 hours') >= 3
		    OR COUNT(*) FILTER (WHERE registered_at >= NOW() - INTERVAL '24 hours') >= 5
	), cluster_users AS (
		SELECT e.user_id, COUNT(*) AS event_count, MAX(e.registered_at) AS last_event_at
		FROM custom_registration_cluster_events e
		JOIN cluster_pairs cp USING (network_hash, user_agent_hash)
		WHERE e.user_id IS NOT NULL AND e.registered_at >= NOW() - INTERVAL '24 hours'
		GROUP BY e.user_id
	), cluster_members AS (
		SELECT DISTINCT e.network_hash, e.user_agent_hash, e.user_id
		FROM custom_registration_cluster_events e
		JOIN cluster_pairs cp USING (network_hash, user_agent_hash)
		JOIN users active_user ON active_user.id = e.user_id AND active_user.deleted_at IS NULL
		WHERE e.user_id IS NOT NULL AND e.registered_at >= NOW() - INTERVAL '24 hours'
	), cluster_members_ranked AS (
		SELECT cm.*,
		       row_number() OVER (
		           PARTITION BY cm.network_hash, cm.user_agent_hash
		           ORDER BY cm.user_id
		       ) AS member_order
		FROM cluster_members cm
	), checkin_cohorts AS (
		SELECT checkin_date, client_ip, user_agent
		FROM successful_checkins
		GROUP BY checkin_date, client_ip, user_agent
		HAVING COUNT(*) >= 2
	), checkin_users AS (
		SELECT s.user_id, MAX(s.audit_created_at) AS last_event_at
		FROM successful_checkins s
		JOIN checkin_cohorts cc USING (checkin_date, client_ip, user_agent)
		GROUP BY s.user_id
		HAVING COUNT(DISTINCT s.checkin_date) >= 3
	), candidates AS (
		SELECT user_id FROM custom_registration_risk_profiles
		WHERE risk_score > 0 OR risk_action <> 'none' OR risk_signals <> '[]'::jsonb OR manual_checkin_blocked = TRUE
		UNION SELECT user_id FROM fingerprint_members
		UNION SELECT user_id FROM cluster_users
		UNION SELECT user_id FROM checkin_users
	), event_summary AS (
		SELECT c.user_id, f.event_count AS fingerprint_repeats,
		       cl.event_count AS cluster_registrations,
		       GREATEST(f.last_event_at, cl.last_event_at, ch.last_event_at) AS last_event_at,
		       array_remove(ARRAY[
		           CASE WHEN f.user_id IS NOT NULL THEN 'fingerprint_repeat' END,
		           CASE WHEN f.user_id IS NULL AND fa.user_id IS NOT NULL THEN 'fingerprint_associated_account' END,
		           CASE WHEN cl.user_id IS NOT NULL THEN 'network_ua_cluster' END,
		           CASE WHEN ch.user_id IS NOT NULL THEN 'shared_checkin_ip_ua' END
		       ], NULL) AS event_sources
		FROM candidates c
		LEFT JOIN fingerprint_users f USING (user_id)
		LEFT JOIN fingerprint_associated_users fa USING (user_id)
		LEFT JOIN cluster_users cl USING (user_id)
		LEFT JOIN checkin_users ch USING (user_id)
	), page_candidates AS (
		SELECT c.user_id, COALESCE(u.email, '') AS email,
		       COALESCE(p.risk_score, 0) AS risk_score,
		       COALESCE(p.risk_action, 'none') AS risk_action,
		       COALESCE(p.risk_signals, '[]'::jsonb) AS risk_signals,
		       p.risk_expires_at,
		       COALESCE(p.payment_unlocked, FALSE) AS payment_unlocked,
		       COALESCE(p.manual_checkin_blocked, FALSE) AS manual_checkin_blocked,
		       COALESCE(p.manual_checkin_reason, '') AS manual_checkin_reason,
		       (p.user_id IS NOT NULL) AS profile_present,
		       (p.user_id IS NULL) AS event_only,
		       COALESCE(es.event_sources, ARRAY[]::text[]) AS event_sources,
		       COALESCE(es.fingerprint_repeats, 0) AS fingerprint_repeats,
		       COALESCE(es.cluster_registrations, 0) AS cluster_registrations,
		       es.last_event_at,
		       row_number() OVER (
		           ORDER BY COALESCE(p.updated_at, es.last_event_at, u.created_at) DESC, c.user_id DESC
		       ) AS page_order
		FROM candidates c
		JOIN users u ON u.id = c.user_id AND u.deleted_at IS NULL
		LEFT JOIN custom_registration_risk_profiles p ON p.user_id = c.user_id
		LEFT JOIN event_summary es ON es.user_id = c.user_id
		ORDER BY COALESCE(p.updated_at, es.last_event_at, u.created_at) DESC, c.user_id DESC
		LIMIT $1 OFFSET $2
	), page_checkins AS (
		SELECT s.*
		FROM successful_checkins s
		JOIN page_candidates p ON p.user_id = s.user_id
	), checkin_cohort_members AS (
		SELECT s.*,
		       row_number() OVER (
		           PARTITION BY s.checkin_date, s.client_ip, s.user_agent
		           ORDER BY s.audit_created_at DESC, s.user_id
		       ) AS member_order
		FROM successful_checkins s
	), checkin_pair_days AS (
		SELECT a.user_id, b.user_id AS related_user_id,
		       COUNT(DISTINCT a.checkin_date)::integer AS shared_days,
		       MAX(GREATEST(a.audit_created_at, b.audit_created_at)) AS latest_shared_at
		FROM page_checkins a
		JOIN checkin_cohort_members b
		  ON a.checkin_date = b.checkin_date
		 AND a.client_ip = b.client_ip
		 AND a.user_agent = b.user_agent
		 AND b.user_id <> a.user_id
		 AND (b.member_order <= 50 OR b.user_id IN (SELECT user_id FROM page_candidates))
		 AND ABS(EXTRACT(EPOCH FROM (a.audit_created_at - b.audit_created_at))) <= 600
		GROUP BY a.user_id, b.user_id
		HAVING COUNT(DISTINCT a.checkin_date) >= 3
	), checkin_ranked AS (
		SELECT d.*,
		       row_number() OVER (
		           PARTITION BY d.user_id
		           ORDER BY d.latest_shared_at DESC, d.related_user_id
		       ) AS relation_order
		FROM checkin_pair_days d
	), checkin_summary AS (
		SELECT user_id, SUM(shared_days) AS checkin_pair_days,
		       MAX(latest_shared_at) AS last_event_at
		FROM checkin_ranked
		WHERE relation_order <= 50
		GROUP BY user_id
	), checkin_correlations AS (
		SELECT r.user_id, jsonb_agg(
			jsonb_build_object(
				'user_id', r.related_user_id, 'email', COALESCE(u.email, ''),
				'relation', 'shared_checkin_ip_ua', 'shared_days', r.shared_days,
				'latest_shared_at', r.latest_shared_at
			)
			ORDER BY r.latest_shared_at DESC, r.related_user_id
		) AS correlations
		FROM checkin_ranked r
		JOIN users u ON u.id = r.related_user_id AND u.deleted_at IS NULL
		WHERE r.relation_order <= 50
		GROUP BY r.user_id
	), fingerprint_edges AS (
		SELECT DISTINCT p.user_id AS subject_id, peer.user_id AS peer_id,
		       'exact_fingerprint' AS signal_type
		FROM page_candidates p
		JOIN fingerprint_members subject ON subject.user_id = p.user_id
		JOIN fingerprint_members_ranked peer
		  ON peer.fingerprint_hash = subject.fingerprint_hash
		 AND peer.user_id <> subject.user_id
		 AND (peer.member_order <= 50 OR peer.user_id IN (SELECT user_id FROM page_candidates))
	), cluster_edges AS (
		SELECT DISTINCT p.user_id AS subject_id, peer.user_id AS peer_id,
		       'network_ua_cluster' AS signal_type
		FROM page_candidates p
		JOIN cluster_members subject ON subject.user_id = p.user_id
		JOIN cluster_members_ranked peer
		  ON peer.network_hash = subject.network_hash
		 AND peer.user_agent_hash = subject.user_agent_hash
		WHERE peer.user_id <> subject.user_id
		  AND (peer.member_order <= 50 OR peer.user_id IN (SELECT user_id FROM page_candidates))
	), related_edges AS (
		SELECT subject_id, peer_id, signal_type FROM fingerprint_edges
		UNION ALL
		SELECT subject_id, peer_id, signal_type FROM cluster_edges
	), related_ranked AS (
		SELECT edges.subject_id, edges.peer_id, edges.signal_types,
		       row_number() OVER (PARTITION BY edges.subject_id ORDER BY edges.peer_id) AS relation_order
		FROM (
			SELECT subject_id, peer_id, array_agg(DISTINCT signal_type ORDER BY signal_type) AS signal_types
			FROM related_edges
			GROUP BY subject_id, peer_id
		) edges
	), related AS (
		SELECT edges.subject_id, jsonb_agg(
			jsonb_build_object('user_id', edges.peer_id, 'email', COALESCE(peer.email, ''), 'signal_types', edges.signal_types)
			ORDER BY edges.relation_order
		) AS related_accounts
		FROM related_ranked edges
		JOIN users peer ON peer.id = edges.peer_id AND peer.deleted_at IS NULL
		WHERE edges.relation_order <= 50
		GROUP BY edges.subject_id
	)
	SELECT p.user_id, p.email, p.risk_score, p.risk_action, p.risk_signals,
	       p.risk_expires_at, p.payment_unlocked, p.manual_checkin_blocked,
	       p.manual_checkin_reason, COALESCE(r.related_accounts, '[]'::jsonb),
	       p.profile_present, p.event_only, to_json(p.event_sources),
	       jsonb_build_object(
	           'fingerprint_repeats', p.fingerprint_repeats,
	           'cluster_registrations', p.cluster_registrations,
	           'checkin_pair_days', COALESCE(ch.checkin_pair_days, 0)
	       ),
	       GREATEST(p.last_event_at, ch.last_event_at),
	       COALESCE(cc.correlations, '[]'::jsonb)
	FROM page_candidates p
	LEFT JOIN related r ON r.subject_id = p.user_id
	LEFT JOIN checkin_summary ch ON ch.user_id = p.user_id
	LEFT JOIN checkin_correlations cc ON cc.user_id = p.user_id
	ORDER BY p.page_order`

const riskInspectQuery = `WITH ` + checkinCorrelationCTE + `,
	active_fingerprints AS (
		SELECT DISTINCT fingerprint_hash
		FROM custom_registration_fingerprint_events
		WHERE is_repeat = TRUE AND registered_at >= NOW() - INTERVAL '90 days'
	), fingerprint_users AS (
		SELECT e.user_id, COUNT(*) AS event_count, MAX(e.registered_at) AS last_event_at
		FROM custom_registration_fingerprint_events e
		JOIN active_fingerprints af USING (fingerprint_hash)
		WHERE e.user_id = $1 AND e.is_repeat = TRUE
		  AND e.registered_at >= NOW() - INTERVAL '90 days'
		GROUP BY e.user_id
	), fingerprint_members AS (
		SELECT e.fingerprint_hash, e.user_id, MAX(e.registered_at) AS last_registered_at
		FROM custom_registration_fingerprint_events e
		JOIN active_fingerprints af USING (fingerprint_hash)
		JOIN users active_user ON active_user.id = e.user_id AND active_user.deleted_at IS NULL
		WHERE e.user_id IS NOT NULL
		  AND e.registered_at >= NOW() - INTERVAL '90 days'
		GROUP BY e.fingerprint_hash, e.user_id
	), fingerprint_associated_users AS (
		SELECT DISTINCT user_id
		FROM fingerprint_members
		WHERE user_id = $1
	), fingerprint_members_ranked AS (
		SELECT fm.*,
		       row_number() OVER (
		           PARTITION BY fm.fingerprint_hash
		           ORDER BY fm.last_registered_at DESC, fm.user_id
		       ) AS member_order
		FROM fingerprint_members fm
	), cluster_pairs AS (
		SELECT network_hash, user_agent_hash,
		       COUNT(*) FILTER (WHERE registered_at >= NOW() - INTERVAL '6 hours') AS count_6h,
		       COUNT(*) FILTER (WHERE registered_at >= NOW() - INTERVAL '24 hours') AS count_24h
		FROM custom_registration_cluster_events
		WHERE registered_at >= NOW() - INTERVAL '24 hours'
		GROUP BY network_hash, user_agent_hash
		HAVING COUNT(*) FILTER (WHERE registered_at >= NOW() - INTERVAL '6 hours') >= 3
		    OR COUNT(*) FILTER (WHERE registered_at >= NOW() - INTERVAL '24 hours') >= 5
	), cluster_users AS (
		SELECT e.user_id, COUNT(*) AS event_count, MAX(e.registered_at) AS last_event_at
		FROM custom_registration_cluster_events e
		JOIN cluster_pairs cp USING (network_hash, user_agent_hash)
		WHERE e.user_id = $1 AND e.registered_at >= NOW() - INTERVAL '24 hours'
		GROUP BY e.user_id
	), cluster_members AS (
		SELECT DISTINCT e.network_hash, e.user_agent_hash, e.user_id
		FROM custom_registration_cluster_events e
		JOIN cluster_pairs cp USING (network_hash, user_agent_hash)
		JOIN users active_user ON active_user.id = e.user_id AND active_user.deleted_at IS NULL
		WHERE e.user_id IS NOT NULL AND e.registered_at >= NOW() - INTERVAL '24 hours'
	), cluster_members_ranked AS (
		SELECT cm.*,
		       row_number() OVER (
		           PARTITION BY cm.network_hash, cm.user_agent_hash
		           ORDER BY cm.user_id
		       ) AS member_order
		FROM cluster_members cm
	), checkin_cohorts AS (
		SELECT checkin_date, client_ip, user_agent
		FROM successful_checkins
		GROUP BY checkin_date, client_ip, user_agent
		HAVING COUNT(*) >= 2
	), checkin_users AS (
		SELECT s.user_id, MAX(s.audit_created_at) AS last_event_at
		FROM successful_checkins s
		JOIN checkin_cohorts cc USING (checkin_date, client_ip, user_agent)
		WHERE s.user_id = $1
		GROUP BY s.user_id
		HAVING COUNT(DISTINCT s.checkin_date) >= 3
	), event_summary AS (
		SELECT u.id AS user_id, COALESCE(f.event_count, 0) AS fingerprint_repeats,
		       COALESCE(cl.event_count, 0) AS cluster_registrations,
		       GREATEST(f.last_event_at, cl.last_event_at, ch.last_event_at) AS last_event_at,
		       array_remove(ARRAY[
		           CASE WHEN f.user_id IS NOT NULL THEN 'fingerprint_repeat' END,
		           CASE WHEN f.user_id IS NULL AND fa.user_id IS NOT NULL THEN 'fingerprint_associated_account' END,
		           CASE WHEN cl.user_id IS NOT NULL THEN 'network_ua_cluster' END,
		           CASE WHEN ch.user_id IS NOT NULL THEN 'shared_checkin_ip_ua' END
		       ], NULL) AS event_sources
		FROM users u
		LEFT JOIN fingerprint_users f ON f.user_id = u.id
		LEFT JOIN fingerprint_associated_users fa ON fa.user_id = u.id
		LEFT JOIN cluster_users cl ON cl.user_id = u.id
		LEFT JOIN checkin_users ch ON ch.user_id = u.id
		WHERE u.id = $1 AND u.deleted_at IS NULL
	), page_candidates AS (
		SELECT u.id AS user_id, COALESCE(u.email, '') AS email,
		       COALESCE(p.risk_score, 0) AS risk_score,
		       COALESCE(p.risk_action, 'none') AS risk_action,
		       COALESCE(p.risk_signals, '[]'::jsonb) AS risk_signals,
		       p.risk_expires_at,
		       COALESCE(p.payment_unlocked, FALSE) AS payment_unlocked,
		       COALESCE(p.manual_checkin_blocked, FALSE) AS manual_checkin_blocked,
		       COALESCE(p.manual_checkin_reason, '') AS manual_checkin_reason,
		       (p.user_id IS NOT NULL) AS profile_present,
		       (p.user_id IS NULL AND (COALESCE(array_length(es.event_sources, 1), 0) > 0)) AS event_only,
		       COALESCE(es.event_sources, ARRAY[]::text[]) AS event_sources,
		       COALESCE(es.fingerprint_repeats, 0) AS fingerprint_repeats,
		       COALESCE(es.cluster_registrations, 0) AS cluster_registrations,
		       es.last_event_at,
		       1 AS page_order
		FROM users u
		LEFT JOIN custom_registration_risk_profiles p ON p.user_id = u.id
		LEFT JOIN event_summary es ON es.user_id = u.id
		WHERE u.id = $1 AND u.deleted_at IS NULL
	), page_checkins AS (
		SELECT s.*
		FROM successful_checkins s
		JOIN page_candidates p ON p.user_id = s.user_id
	), checkin_cohort_members AS (
		SELECT s.*,
		       row_number() OVER (
		           PARTITION BY s.checkin_date, s.client_ip, s.user_agent
		           ORDER BY s.audit_created_at DESC, s.user_id
		       ) AS member_order
		FROM successful_checkins s
	), checkin_pair_days AS (
		SELECT a.user_id, b.user_id AS related_user_id,
		       COUNT(DISTINCT a.checkin_date)::integer AS shared_days,
		       MAX(GREATEST(a.audit_created_at, b.audit_created_at)) AS latest_shared_at
		FROM page_checkins a
		JOIN checkin_cohort_members b
		  ON a.checkin_date = b.checkin_date
		 AND a.client_ip = b.client_ip
		 AND a.user_agent = b.user_agent
		 AND b.user_id <> a.user_id
		 AND b.member_order <= 50
		 AND ABS(EXTRACT(EPOCH FROM (a.audit_created_at - b.audit_created_at))) <= 600
		GROUP BY a.user_id, b.user_id
		HAVING COUNT(DISTINCT a.checkin_date) >= 3
	), checkin_ranked AS (
		SELECT d.*,
		       row_number() OVER (
		           PARTITION BY d.user_id
		           ORDER BY d.latest_shared_at DESC, d.related_user_id
		       ) AS relation_order
		FROM checkin_pair_days d
	), checkin_summary AS (
		SELECT user_id, SUM(shared_days) AS checkin_pair_days,
		       MAX(latest_shared_at) AS last_event_at
		FROM checkin_ranked
		WHERE relation_order <= 50
		GROUP BY user_id
	), checkin_correlations AS (
		SELECT r.user_id, jsonb_agg(
			jsonb_build_object(
				'user_id', r.related_user_id, 'email', COALESCE(u.email, ''),
				'relation', 'shared_checkin_ip_ua', 'shared_days', r.shared_days,
				'latest_shared_at', r.latest_shared_at
			)
			ORDER BY r.latest_shared_at DESC, r.related_user_id
		) AS correlations
		FROM checkin_ranked r
		JOIN users u ON u.id = r.related_user_id AND u.deleted_at IS NULL
		WHERE r.relation_order <= 50
		GROUP BY r.user_id
	), fingerprint_edges AS (
		SELECT DISTINCT p.user_id AS subject_id, peer.user_id AS peer_id,
		       'exact_fingerprint' AS signal_type
		FROM page_candidates p
		JOIN fingerprint_members subject ON subject.user_id = p.user_id
		JOIN fingerprint_members_ranked peer
		  ON peer.fingerprint_hash = subject.fingerprint_hash
		 AND peer.user_id <> subject.user_id
		 AND peer.member_order <= 50
	), cluster_edges AS (
		SELECT DISTINCT p.user_id AS subject_id, peer.user_id AS peer_id,
		       'network_ua_cluster' AS signal_type
		FROM page_candidates p
		JOIN cluster_members subject ON subject.user_id = p.user_id
		JOIN cluster_members_ranked peer
		  ON peer.network_hash = subject.network_hash
		 AND peer.user_agent_hash = subject.user_agent_hash
		WHERE peer.user_id <> subject.user_id
		  AND peer.member_order <= 50
	), related_edges AS (
		SELECT subject_id, peer_id, signal_type FROM fingerprint_edges
		UNION ALL
		SELECT subject_id, peer_id, signal_type FROM cluster_edges
	), related_ranked AS (
		SELECT edges.subject_id, edges.peer_id, edges.signal_types,
		       row_number() OVER (PARTITION BY edges.subject_id ORDER BY edges.peer_id) AS relation_order
		FROM (
			SELECT subject_id, peer_id, array_agg(DISTINCT signal_type ORDER BY signal_type) AS signal_types
			FROM related_edges
			GROUP BY subject_id, peer_id
		) edges
	), related AS (
		SELECT edges.subject_id, jsonb_agg(
			jsonb_build_object('user_id', edges.peer_id, 'email', COALESCE(peer.email, ''), 'signal_types', edges.signal_types)
			ORDER BY edges.relation_order
		) AS related_accounts
		FROM related_ranked edges
		JOIN users peer ON peer.id = edges.peer_id AND peer.deleted_at IS NULL
		WHERE edges.relation_order <= 50
		GROUP BY edges.subject_id
	)
	SELECT p.user_id, p.email, p.risk_score, p.risk_action, p.risk_signals,
	       p.risk_expires_at, p.payment_unlocked, p.manual_checkin_blocked,
	       p.manual_checkin_reason, COALESCE(r.related_accounts, '[]'::jsonb),
	       p.profile_present, p.event_only, to_json(p.event_sources),
	       jsonb_build_object(
	           'fingerprint_repeats', p.fingerprint_repeats,
	           'cluster_registrations', p.cluster_registrations,
	           'checkin_pair_days', COALESCE(ch.checkin_pair_days, 0)
	       ),
	       GREATEST(p.last_event_at, ch.last_event_at),
	       COALESCE(cc.correlations, '[]'::jsonb)
	FROM page_candidates p
	LEFT JOIN related r ON r.subject_id = p.user_id
	LEFT JOIN checkin_summary ch ON ch.user_id = p.user_id
	LEFT JOIN checkin_correlations cc ON cc.user_id = p.user_id`
