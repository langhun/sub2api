package registrationprotection

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestCheckinCorrelationContractDoesNotExposeTelemetry(t *testing.T) {
	latest := time.Date(2026, 10, 15, 8, 30, 0, 0, time.UTC)
	encoded, err := json.Marshal(checkinCorrelation{
		UserID: 12, Email: "twelve@example.com", Relation: "shared_checkin_ip_ua",
		SharedDays: 3, LatestSharedAt: &latest,
	})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"user_id":12,"email":"twelve@example.com","relation":"shared_checkin_ip_ua","shared_days":3,"latest_shared_at":"2026-10-15T08:30:00Z"}`
	if string(encoded) != want {
		t.Fatalf("correlation JSON = %s, want %s", encoded, want)
	}
	for _, sensitive := range []string{"client_ip", "user_agent", "network_hash", "fingerprint_hash"} {
		if strings.Contains(string(encoded), sensitive) {
			t.Fatalf("correlation response exposes %q: %s", sensitive, encoded)
		}
	}
}

func TestCheckinCorrelationCTEUsesBoundedSuccessfulEvidence(t *testing.T) {
	for _, condition := range []string{
		"a.status_code >= 200",
		"a.status_code < 300",
		"active_user.deleted_at IS NULL",
		"INTERVAL '2 minutes'",
		"INTERVAL '90 days'",
	} {
		if !strings.Contains(checkinCorrelationCTE, condition) {
			t.Errorf("check-in correlation CTE missing condition %q", condition)
		}
	}
	if strings.Contains(checkinCorrelationCTE, "JOIN successful_checkins b") {
		t.Fatal("check-in correlations must not self-join the full 90-day event set")
	}
	if strings.Contains(checkinCorrelationCTE, "a.created_at::date") {
		t.Fatal("audit calendar-date equality can miss requests crossing local midnight")
	}
}

func TestRiskListBoundsAssociationDetailsToPagedCandidates(t *testing.T) {
	page := strings.Index(riskListQuery, "page_candidates AS (")
	if page < 0 {
		t.Fatal("risk list query must paginate candidates")
	}
	pageLimit := strings.Index(riskListQuery[page:], "LIMIT $1 OFFSET $2")
	checkinDetails := strings.Index(riskListQuery, "page_checkins AS (")
	if pageLimit < 0 || checkinDetails < page+pageLimit {
		t.Fatal("association details must be computed after candidate pagination")
	}
	for _, condition := range []string{
		"peer.member_order <= 50",
		"peer.user_id IN (SELECT user_id FROM page_candidates)",
		"WHERE r.relation_order <= 50",
		"CASE WHEN f.user_id IS NULL AND fa.user_id IS NOT NULL THEN 'fingerprint_associated_account' END",
		"UNION SELECT user_id FROM fingerprint_members",
	} {
		if !strings.Contains(riskListQuery, condition) {
			t.Errorf("risk list query missing bounded correlation condition %q", condition)
		}
	}
	if strings.Contains(riskListQuery, "JOIN custom_registration_fingerprint_events peer") ||
		strings.Contains(riskListQuery, "JOIN custom_registration_cluster_events peer") {
		t.Fatal("registration association details must not use unbounded event self-joins")
	}
}

func TestRiskListExcludesDeletedUsersFromRowsAndRelations(t *testing.T) {
	for _, condition := range []string{
		"JOIN users u ON u.id = c.user_id AND u.deleted_at IS NULL",
		"JOIN users u ON u.id = r.related_user_id AND u.deleted_at IS NULL",
		"JOIN users peer ON peer.id = edges.peer_id AND peer.deleted_at IS NULL",
		"JOIN users active_user ON active_user.id = e.user_id AND active_user.deleted_at IS NULL",
	} {
		if !strings.Contains(riskListQuery, condition) {
			t.Errorf("risk list query must exclude deleted users: missing %q", condition)
		}
	}
}

func TestRiskListBoundsFingerprintAssociationsToObservationWindow(t *testing.T) {
	start := strings.Index(riskListQuery, "fingerprint_members AS (")
	if start < 0 {
		t.Fatal("risk list query must define fingerprint association members")
	}
	end := strings.Index(riskListQuery[start:], "), fingerprint_associated_users AS (")
	if end < 0 {
		t.Fatal("risk list query must delimit fingerprint association members")
	}
	members := riskListQuery[start : start+end]
	if !strings.Contains(members, "e.registered_at >= NOW() - INTERVAL '90 days'") {
		t.Fatal("fingerprint associations must use the 90-day observation window")
	}
}

func TestCheckinCandidatesUseBroadGroupedCohortsBeforePagination(t *testing.T) {
	start := strings.Index(riskListQuery, "checkin_cohorts AS (")
	if start < 0 {
		t.Fatal("risk list query must define check-in cohorts before candidate pagination")
	}
	end := strings.Index(riskListQuery[start:], "), candidates AS (")
	if end < 0 {
		t.Fatal("risk list query must derive broad check-in candidates before pagination")
	}
	candidateEvidence := riskListQuery[start : start+end]
	for _, condition := range []string{
		"GROUP BY checkin_date, client_ip, user_agent",
		"HAVING COUNT(*) >= 2",
		"JOIN checkin_cohorts cc USING (checkin_date, client_ip, user_agent)",
		"HAVING COUNT(DISTINCT s.checkin_date) >= 3",
	} {
		if !strings.Contains(candidateEvidence, condition) {
			t.Errorf("broad check-in candidate query missing condition %q", condition)
		}
	}
	candidatesEnd := strings.Index(riskListQuery[start+end:], "), event_summary AS (")
	if candidatesEnd < 0 {
		t.Fatal("risk list query must define candidate sources")
	}
	candidateQuery := riskListQuery[start+end : start+end+candidatesEnd]
	if !strings.Contains(candidateQuery, "UNION SELECT user_id FROM checkin_users") {
		t.Fatal("check-in candidates must be derived from broad cohort evidence")
	}
	if strings.Contains(candidateEvidence, "member_order") || strings.Contains(candidateEvidence, "LIMIT 50") ||
		strings.Contains(candidateEvidence, "JOIN successful_checkins b") {
		t.Fatal("candidate eligibility must not use pairwise self-joins or detail samples")
	}
}

func TestCheckinPairDetailsArePagedSampledAndCapped(t *testing.T) {
	page := strings.Index(riskListQuery, "page_candidates AS (")
	pageLimit := strings.Index(riskListQuery[page:], "LIMIT $1 OFFSET $2")
	start := strings.Index(riskListQuery, "page_checkins AS (")
	if page < 0 || pageLimit < 0 || start < page+pageLimit {
		t.Fatal("check-in pair details must be computed after candidate pagination")
	}
	if start < 0 {
		t.Fatal("risk list query must define paged check-in subjects")
	}
	end := strings.Index(riskListQuery[start:], "), checkin_ranked AS (")
	if end < 0 {
		t.Fatal("risk list query must define pair details before display ranking")
	}
	pairQuery := riskListQuery[start : start+end]
	for _, condition := range []string{
		"JOIN checkin_cohort_members b",
		"b.member_order <= 50 OR b.user_id IN (SELECT user_id FROM page_candidates)",
		"ABS(EXTRACT(EPOCH FROM (a.audit_created_at - b.audit_created_at))) <= 600",
		"HAVING COUNT(DISTINCT a.checkin_date) >= 3",
	} {
		if !strings.Contains(pairQuery, condition) {
			t.Errorf("paged check-in pair query missing condition %q", condition)
		}
	}
	if strings.Contains(riskListQuery[:page+pageLimit], "JOIN successful_checkins b") {
		t.Fatal("pairwise check-in work must not run before candidate pagination")
	}
	if !strings.Contains(riskListQuery, "WHERE relation_order <= 50") {
		t.Fatal("check-in detail response must retain the per-account display cap")
	}
}
