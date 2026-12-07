package registrationprotection

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func riskTestRouter(db *sql.DB) *gin.Engine {
	router := gin.New()
	NewModule(db, nil).RegisterRoutes(router.Group("/admin"))
	return router
}

type riskListTestItem struct {
	riskListItem
	ProfilePresent bool     `json:"profile_present"`
	EventOnly      bool     `json:"event_only"`
	EventSources   []string `json:"event_sources"`
	EventCounts    struct {
		FingerprintRepeats   int `json:"fingerprint_repeats"`
		ClusterRegistrations int `json:"cluster_registrations"`
		CheckinPairDays      int `json:"checkin_pair_days"`
	} `json:"event_counts"`
	LastEventAt     *time.Time `json:"last_event_at"`
	RelatedAccounts []struct {
		UserID      int64    `json:"user_id"`
		Email       string   `json:"email"`
		SignalTypes []string `json:"signal_types"`
		Relation    string   `json:"relation"`
	} `json:"related_accounts"`
}

func TestRiskListIncludesLowScoresAndRetainsHistoricalEvidence(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	expired := time.Now().UTC().Add(-48 * time.Hour)
	// The predicate must retain low-score and expired evidence, even when the
	// scoring action is none. Limits use a lookahead row for pagination.
	mock.ExpectQuery("WITH successful_checkins AS").
		WithArgs(3, 0).
		WillReturnRows(sqlmock.NewRows(riskListColumns()).
			AddRow(986, "test4@example.com", 2, "none", `["exact_fingerprint_repeat"]`, expired, false, false, "", `[{"user_id":741,"email":"other@example.com","signal_types":["exact_fingerprint"]}]`, true, false, `["fingerprint_repeat"]`, `{"fingerprint_repeats":1,"cluster_registrations":0,"checkin_pair_days":0}`, expired, `[]`).
			AddRow(985, "test3@example.com", 2, "none", `["fast_checkin","fast_checkin"]`, nil, false, true, "manual review", `[]`, true, false, `[]`, `{"fingerprint_repeats":0,"cluster_registrations":0,"checkin_pair_days":0}`, nil, `[]`).
			AddRow(741, "other@example.com", 3, "medium", `[]`, expired, false, false, "", `[]`, true, false, `[]`, `{"fingerprint_repeats":0,"cluster_registrations":0,"checkin_pair_days":0}`, nil, `[]`))

	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk?limit=2", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var result struct {
		Items   []riskListItem `json:"items"`
		HasMore bool           `json:"has_more"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
	require.Len(t, result.Items, 2)
	require.True(t, result.HasMore)
	require.Equal(t, "observe", result.Items[0].Action)
	require.Equal(t, 2, result.Items[0].Score)
	require.Equal(t, "fingerprint_repeat", result.Items[0].Evidence[0].Detail)
	require.Contains(t, rec.Body.String(), "test4@example.com")
	require.Equal(t, []riskRelatedAccount{{UserID: 741, Email: "other@example.com", SignalTypes: []string{"exact_fingerprint"}}}, result.Items[0].RelatedAccounts)
	require.Equal(t, "observe", result.Items[1].Action)
	require.Equal(t, []string{"fast_checkin"}, result.Items[1].Signals)
	require.Len(t, result.Items[1].Evidence, 1)
	require.True(t, result.Items[1].ManualCheckinBlocked)
	require.Equal(t, "manual review", result.Items[1].ManualCheckinReason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRiskListFiltersEmptyProfilesAndKeepsEventCandidateUnions(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("WITH successful_checkins AS").WithArgs(101, 100).
		WillReturnRows(sqlmock.NewRows(riskListColumns()))
	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk?limit=100&offset=100", nil))
	require.NoError(t, mock.ExpectationsWereMet())
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"items":[],"has_more":false}`, rec.Body.String())
}

func TestRiskListCapsOversizedLimitAtDefaultPageSize(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("WITH successful_checkins AS").WithArgs(101, 0).
		WillReturnRows(sqlmock.NewRows(riskListColumns()))

	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk?limit=500", nil))

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"items":[],"has_more":false}`, rec.Body.String())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRiskListIncludesEmptyProfilesAndDeduplicatedEventOnlyUsers(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("WITH successful_checkins AS").WithArgs(4, 0).
		WillReturnRows(sqlmock.NewRows(riskListColumns()).
			AddRow(986, "profile@example.com", 1, "none", `["exact_fingerprint_repeat"]`, nil, false, false, "", `[]`, true, false, `["fingerprint_repeat"]`, `{"fingerprint_repeats":1,"cluster_registrations":0,"checkin_pair_days":0}`, time.Date(2026, 10, 16, 11, 0, 0, 0, time.UTC), `[]`).
			AddRow(741, "events@example.com", 0, "none", `[]`, nil, false, false, "", `[{"user_id":603,"email":"peer@example.com","signal_types":["exact_fingerprint","network_ua_cluster"]}]`, false, true, `["fingerprint_repeat","network_ua_cluster"]`, `{"fingerprint_repeats":2,"cluster_registrations":1,"checkin_pair_days":0}`, time.Date(2026, 10, 16, 12, 0, 0, 0, time.UTC), `[]`).
			AddRow(852, "checkin-only@example.com", 0, "none", `[]`, nil, false, false, "", `[]`, false, true, `["shared_checkin_ip_ua"]`, `{"fingerprint_repeats":0,"cluster_registrations":0,"checkin_pair_days":4}`, time.Date(2026, 10, 16, 12, 0, 0, 0, time.UTC), `[{"user_id":741,"email":"events@example.com","relation":"shared_checkin_ip_ua","shared_days":4,"latest_shared_at":"2026-10-16T12:00:00Z"}]`))

	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk?limit=3", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var result struct {
		Items   []riskListTestItem `json:"items"`
		HasMore bool               `json:"has_more"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
	require.Len(t, result.Items, 3)
	require.False(t, result.HasMore)
	require.True(t, result.Items[0].ProfilePresent)
	require.False(t, result.Items[0].EventOnly)
	require.Equal(t, "observe", result.Items[0].Action)
	require.Equal(t, 1, result.Items[0].Score)
	require.Equal(t, []string{"exact_fingerprint_repeat"}, result.Items[0].Signals)
	eventOnly := result.Items[1]
	require.False(t, eventOnly.ProfilePresent)
	require.True(t, eventOnly.EventOnly)
	require.Equal(t, []string{"fingerprint_repeat", "network_ua_cluster"}, eventOnly.EventSources)
	require.Equal(t, 2, eventOnly.EventCounts.FingerprintRepeats)
	require.Equal(t, 1, eventOnly.EventCounts.ClusterRegistrations)
	require.Zero(t, eventOnly.EventCounts.CheckinPairDays)
	require.NotNil(t, eventOnly.LastEventAt)
	require.Equal(t, time.Date(2026, 10, 16, 12, 0, 0, 0, time.UTC), *eventOnly.LastEventAt)
	require.Len(t, eventOnly.RelatedAccounts, 1)
	require.ElementsMatch(t, []string{"exact_fingerprint", "network_ua_cluster"}, eventOnly.RelatedAccounts[0].SignalTypes)
	checkinOnly := result.Items[2]
	require.False(t, checkinOnly.ProfilePresent)
	require.True(t, checkinOnly.EventOnly)
	require.Equal(t, []string{"shared_checkin_ip_ua"}, checkinOnly.EventSources)
	require.Zero(t, checkinOnly.EventCounts.FingerprintRepeats)
	require.Zero(t, checkinOnly.EventCounts.ClusterRegistrations)
	require.Equal(t, 4, checkinOnly.EventCounts.CheckinPairDays)
	require.Len(t, checkinOnly.CheckinCorrelations, 1)
	require.Equal(t, "shared_checkin_ip_ua", checkinOnly.CheckinCorrelations[0].Relation)
	require.Equal(t, 4, checkinOnly.CheckinCorrelations[0].SharedDays)
	require.NotContains(t, rec.Body.String(), "203.0.113.9")
	require.NotContains(t, rec.Body.String(), "Mozilla/5.0")
	require.NotContains(t, rec.Body.String(), strings.Repeat("a", 64))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRiskListPaginatesAfterCandidateDeduplication(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("WITH successful_checkins AS").WithArgs(2, 1).
		WillReturnRows(sqlmock.NewRows(riskListColumns()).AddRow(741, "events@example.com", 0, "none", `[]`, nil, false, false, "", `[]`, false, true, `["fingerprint_repeat"]`, `{"fingerprint_repeats":2,"cluster_registrations":0,"checkin_pair_days":0}`, time.Now().UTC(), `[]`))
	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk?limit=1&offset=1", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var result struct {
		Items   []riskListTestItem `json:"items"`
		HasMore bool               `json:"has_more"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
	require.Len(t, result.Items, 1)
	require.False(t, result.HasMore)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRiskListNextPageAndEmptyState(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("WITH successful_checkins AS").WithArgs(101, 100).
		WillReturnRows(sqlmock.NewRows(riskListColumns()))
	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk?offset=100", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"items":[],"has_more":false}`, rec.Body.String())
	require.NoError(t, mock.ExpectationsWereMet())
}

func riskListColumns() []string {
	return []string{"user_id", "email", "risk_score", "risk_action", "risk_signals", "risk_expires_at", "payment_unlocked", "manual_checkin_blocked", "manual_checkin_reason", "related_accounts", "profile_present", "event_only", "event_sources", "event_counts", "last_event_at", "checkin_correlations"}
}

func TestRiskListRejectsInvalidOffset(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	for _, offset := range []string{"-1", "invalid", "99999999999999999999999999"} {
		rec := httptest.NewRecorder()
		riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk?offset="+offset, nil))
		require.Equal(t, http.StatusBadRequest, rec.Code)
	}
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRiskGroupListBuildsCompleteGroupsBeforePagination(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("WITH successful_checkins AS").WithArgs(maxRiskGroupCandidates+1, 0).
		WillReturnRows(sqlmock.NewRows(riskListColumns()).
			AddRow(11, "one@example.com", 0, "none", `[]`, nil, false, false, "", `[{"user_id":12,"email":"two@example.com","signal_types":["exact_fingerprint"]}]`, true, false, `[]`, `{"fingerprint_repeats":0,"cluster_registrations":0,"checkin_pair_days":0}`, nil, `[]`).
			AddRow(12, "two@example.com", 0, "none", `[]`, nil, false, false, "", `[{"user_id":11,"email":"one@example.com","signal_types":["exact_fingerprint"]}]`, true, false, `[]`, `{"fingerprint_repeats":0,"cluster_registrations":0,"checkin_pair_days":0}`, nil, `[]`).
			AddRow(13, "solo@example.com", 0, "none", `[]`, nil, false, false, "", `[]`, true, false, `[]`, `{"fingerprint_repeats":0,"cluster_registrations":0,"checkin_pair_days":0}`, nil, `[]`))
	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk/groups?limit=2", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var response struct {
		Groups  []riskGroup `json:"groups"`
		HasMore bool        `json:"has_more"`
		Partial bool        `json:"partial"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	require.Len(t, response.Groups, 2)
	require.False(t, response.HasMore)
	require.False(t, response.Partial)
	var related riskGroup
	for _, group := range response.Groups {
		if group.MemberCount == 2 {
			related = group
			break
		}
	}
	require.Len(t, related.Members, 2)
	require.Equal(t, "exact", related.StrongestCategory)
	require.NotContains(t, rec.Body.String(), strings.Repeat("a", 64))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRiskGroupActionRejectsMissingScopeWithoutWrites(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/registration-risk/groups/actions", strings.NewReader(
		`{"group_id":"opaque","user_ids":[1],"actions":["lock"],"reason":"review"}`,
	)))
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRiskGroupsMarkSampledEvidenceIncomplete(t *testing.T) {
	items := make([]riskListItem, 2)
	items[0] = riskListItem{
		UserID:          1,
		RelatedAccounts: []riskRelatedAccount{{UserID: 3, SignalTypes: []string{"network_ua_cluster"}}},
	}
	items[1] = riskListItem{UserID: 2}
	require.True(t, riskItemsPartial(items))

	items[0].RelatedAccounts = nil
	for i := 0; i < 50; i++ {
		items[0].RelatedAccounts = append(items[0].RelatedAccounts, riskRelatedAccount{UserID: int64(i + 3)})
	}
	require.True(t, riskItemsPartial(items))
}

func TestRiskOverrideRequiresDurableAudit(t *testing.T) {
	for _, tc := range []struct {
		name, path, action string
		rows               int64
		auditErr           bool
		status             int
	}{
		{"lock", "lock", RiskActionManualLock, 1, false, http.StatusOK},
		{"unlock", "unlock", RiskActionManualUnlock, 1, false, http.StatusOK},
		{"missing profile", "lock", RiskActionManualLock, 0, false, http.StatusNotFound},
		{"audit unavailable", "lock", RiskActionManualLock, 1, true, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := newFingerprintSQLMock(t)
			defer func() { _ = db.Close() }()
			mock.ExpectBegin()
			mock.ExpectExec("INSERT INTO custom_registration_risk_profiles").WithArgs(int64(986), tc.action, "reviewed duplicate").WillReturnResult(sqlmock.NewResult(0, tc.rows))
			if tc.rows > 0 {
				audit := mock.ExpectExec("INSERT INTO custom_registration_risk_audit").WithArgs(int64(986), tc.action, "reviewed duplicate")
				if tc.auditErr {
					audit.WillReturnError(errors.New("unavailable"))
				} else {
					audit.WillReturnResult(sqlmock.NewResult(1, 1))
				}
			}
			if tc.status == http.StatusOK {
				mock.ExpectCommit()
			} else {
				mock.ExpectRollback()
			}
			rec := httptest.NewRecorder()
			riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/registration-risk/986/"+tc.path, strings.NewReader(`{"reason":" reviewed duplicate "}`)))
			require.Equal(t, tc.status, rec.Code)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRiskOverrideRejectsInvalidReasonsWithoutWrites(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	for _, body := range []string{`{`, `{"reason":"  "}`, `{"reason":"` + strings.Repeat("a", 501) + `"}`} {
		rec := httptest.NewRecorder()
		riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/registration-risk/986/lock", strings.NewReader(body)))
		require.Equal(t, http.StatusBadRequest, rec.Code)
	}
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestManualCheckinBlockCanBeAddedForAnUnflaggedUserAndIsAudited(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO custom_registration_risk_profiles").WithArgs(int64(986), "manual review: reward farming").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO custom_registration_risk_audit").WithArgs(int64(986), "manual_checkin_block", "manual review: reward farming").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/registration-risk/manual-checkin-block", strings.NewReader(
		`{"user_id":986,"reason":"manual review: reward farming"}`,
	)))
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"user_id":986,"manual_checkin_blocked":true}`, rec.Body.String())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestManualCheckinBlockCanBeClearedWithAnAuditReason(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE custom_registration_risk_profiles\\s+SET manual_checkin_blocked = FALSE, manual_checkin_reason = '', updated_at = NOW\\(\\)\\s+WHERE user_id = \\$1$").
		WithArgs(int64(986)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO custom_registration_risk_audit").WithArgs(int64(986), "manual_checkin_unblock", "review completed").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/registration-risk/986/manual-checkin-unblock", strings.NewReader(
		`{"reason":"review completed"}`,
	)))
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"user_id":986,"manual_checkin_blocked":false}`, rec.Body.String())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestManualCheckinUnblockIsIdempotentForAlreadyClearedProfile(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE custom_registration_risk_profiles\\s+SET manual_checkin_blocked = FALSE, manual_checkin_reason = '', updated_at = NOW\\(\\)\\s+WHERE user_id = \\$1$").
		WithArgs(int64(986)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO custom_registration_risk_audit").WithArgs(int64(986), "manual_checkin_unblock", "retry after timeout").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/registration-risk/986/manual-checkin-unblock", strings.NewReader(
		`{"reason":"retry after timeout"}`,
	)))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"user_id":986,"manual_checkin_blocked":false}`, rec.Body.String())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestManualCheckinBlockRejectsMissingReasonWithoutWrites(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/registration-risk/manual-checkin-block", strings.NewReader(
		`{"user_id":986,"reason":" "}`,
	)))
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestManualRiskSearchFindsUserByID(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("SELECT u.id, u.email, COALESCE\\(p.manual_checkin_blocked").
		WithArgs(int64(986)).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "email", "manual_checkin_blocked", "manual_checkin_reason"}).
			AddRow(986, "user@example.com", false, ""))
	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk/search?query=986", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"user_id":986,"email":"user@example.com","manual_checkin_blocked":false,"manual_checkin_reason":""}`, rec.Body.String())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRiskGroupListAppliesServerFiltersAndSummaryBeforePagination(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("WITH successful_checkins AS").WithArgs(maxRiskGroupCandidates+1, 0).
		WillReturnRows(sqlmock.NewRows(riskListColumns()).
			AddRow(11, "one@example.com", 0, "none", `[]`, nil, false, false, "", `[{"user_id":12,"email":"two@example.com","signal_types":["exact_fingerprint"]}]`, true, false, `[]`, `{"fingerprint_repeats":0,"cluster_registrations":0,"checkin_pair_days":0}`, nil, `[]`).
			AddRow(12, "two@example.com", 5, "high", `["exact_fingerprint_repeat"]`, nil, false, false, "", `[{"user_id":11,"email":"one@example.com","signal_types":["exact_fingerprint"]}]`, true, false, `[]`, `{"fingerprint_repeats":1,"cluster_registrations":0,"checkin_pair_days":0}`, nil, `[]`).
			AddRow(13, "solo@example.com", 0, "none", `[]`, nil, false, false, "", `[]`, true, false, `[]`, `{"fingerprint_repeats":0,"cluster_registrations":0,"checkin_pair_days":0}`, nil, `[]`))

	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk/groups?group_type=cluster&pending_only=true&search=two", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var response struct {
		Groups        []riskGroup      `json:"groups"`
		FilteredTotal int              `json:"filtered_total"`
		Summary       riskGroupSummary `json:"summary"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	require.Len(t, response.Groups, 1)
	require.Equal(t, 1, response.FilteredTotal)
	require.Equal(t, riskGroupSummary{
		TotalGroups:     2,
		ClusterGroups:   1,
		SingletonGroups: 1,
		ExactGroups:     1,
		PendingAccounts: 1,
	}, response.Summary)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRiskGroupActionsRejectConflictingActionsAndSupportAllLifecycleActions(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/registration-risk/groups/actions", strings.NewReader(
		`{"group_id":"g1","user_ids":[11],"actions":["lock","unlock"],"reason":"conflict","request_id":"req-conflict"}`,
	)))
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.NoError(t, mock.ExpectationsWereMet())

	db2, mock2 := newFingerprintSQLMock(t)
	defer func() { _ = db2.Close() }()
	mock2.ExpectQuery("WITH successful_checkins AS").WithArgs(maxRiskGroupCandidates+1, 0).
		WillReturnRows(sqlmock.NewRows(riskListColumns()).
			AddRow(11, "one@example.com", 0, "none", `[]`, nil, false, false, "", `[]`, false, true, `["fingerprint_repeat"]`, `{"fingerprint_repeats":1,"cluster_registrations":0,"checkin_pair_days":0}`, nil, `[]`))
	groups := buildRiskGroups([]riskListItem{{UserID: 11, Email: "one@example.com", EventOnly: true}}, false)
	groupID := groups[0].GroupID

	mock2.ExpectQuery("SELECT payload_hash, response FROM custom_registration_risk_group_requests").
		WithArgs("req-unlock-unblock").WillReturnError(sql.ErrNoRows)
	mock2.ExpectExec("INSERT INTO custom_registration_risk_group_requests").
		WithArgs("req-unlock-unblock", groupID, sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
	mock2.ExpectBegin()
	mock2.ExpectExec("INSERT INTO custom_registration_risk_profiles").
		WithArgs(int64(11), false, "").WillReturnResult(sqlmock.NewResult(0, 1))
	mock2.ExpectExec("INSERT INTO custom_registration_risk_audit").
		WithArgs(int64(11), "manual_checkin_unblock", "verified customer", groupID, "req-unlock-unblock").WillReturnResult(sqlmock.NewResult(1, 1))
	mock2.ExpectExec("INSERT INTO custom_registration_risk_profiles").
		WithArgs(int64(11), RiskActionManualUnlock, "verified customer").WillReturnResult(sqlmock.NewResult(0, 1))
	mock2.ExpectExec("INSERT INTO custom_registration_risk_audit").
		WithArgs(int64(11), RiskActionManualUnlock, "verified customer", groupID, "req-unlock-unblock").WillReturnResult(sqlmock.NewResult(1, 1))
	mock2.ExpectCommit()
	mock2.ExpectExec("UPDATE custom_registration_risk_group_requests").
		WithArgs("req-unlock-unblock", sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))

	rec2 := httptest.NewRecorder()
	riskTestRouter(db2).ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/admin/registration-risk/groups/actions", strings.NewReader(
		`{"group_id":"`+groupID+`","user_ids":[11],"actions":["checkin_unblock","unlock"],"reason":"verified customer","request_id":"req-unlock-unblock"}`,
	)))
	require.Equal(t, http.StatusOK, rec2.Code, rec2.Body.String())
	require.Contains(t, rec2.Body.String(), `"ok":true`)
	require.NoError(t, mock2.ExpectationsWereMet())
}

func TestInspectUserAndAuditTimeline(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	mock.ExpectQuery("SELECT id FROM users WHERE LOWER\\(email\\)").WithArgs("alice@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(88)))
	mock.ExpectQuery("WITH successful_checkins AS").WithArgs(int64(88)).
		WillReturnRows(sqlmock.NewRows(riskListColumns()).
			AddRow(88, "alice@example.com", 3, "medium", `["cluster_6h"]`, nil, false, false, "", `[]`, true, false, `["network_ua_cluster"]`, `{"fingerprint_repeats":0,"cluster_registrations":3,"checkin_pair_days":0}`, now, `[]`))
	mock.ExpectQuery("SELECT id, COALESCE\\(user_id, 0\\), action, reason").WithArgs(int64(88), 50).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "action", "reason", "risk_score", "signals", "group_id", "request_id", "created_at"}).
			AddRow(int64(5), int64(88), "manual_lock", "reviewed cluster", 3, `["cluster_6h"]`, "g1", "req-1", now))

	rec := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/registration-risk/inspect?query=alice@example.com", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var inspectResp struct {
		Item  riskListTestItem `json:"item"`
		Audit []riskAuditItem  `json:"audit"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &inspectResp))
	require.Equal(t, int64(88), inspectResp.Item.UserID)
	require.Equal(t, "medium", inspectResp.Item.Action)
	require.Len(t, inspectResp.Audit, 1)
	require.Equal(t, "manual_lock", inspectResp.Audit[0].Action)
	require.Equal(t, "reviewed cluster", inspectResp.Audit[0].Reason)

	mock.ExpectQuery("SELECT id, COALESCE\\(user_id, 0\\), action, reason").WithArgs(int64(88), 20).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "action", "reason", "risk_score", "signals", "group_id", "request_id", "created_at"}).
			AddRow(int64(5), int64(88), "manual_lock", "reviewed cluster", 3, `["cluster_6h"]`, "g1", "req-1", now))
	recAudit := httptest.NewRecorder()
	riskTestRouter(db).ServeHTTP(recAudit, httptest.NewRequest(http.MethodGet, "/admin/registration-risk/88/audit?limit=20", nil))
	require.Equal(t, http.StatusOK, recAudit.Code, recAudit.Body.String())
	require.Contains(t, recAudit.Body.String(), `"manual_lock"`)
	require.NoError(t, mock.ExpectationsWereMet())
}
