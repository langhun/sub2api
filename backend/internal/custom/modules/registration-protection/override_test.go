package registrationprotection

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	activitycontract "github.com/Wei-Shaw/sub2api/internal/custom/modules/activity/contract"
	registrationsettings "github.com/Wei-Shaw/sub2api/internal/custom/modules/registration-protection/settings"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func expectRiskProfile(mock sqlmock.Sqlmock, action string, expires any, paid bool) {
	mock.ExpectQuery("SELECT risk_score, risk_action, risk_signals").WithArgs(int64(986)).
		WillReturnRows(sqlmock.NewRows([]string{"risk_score", "risk_action", "risk_signals", "risk_expires_at", "payment_unlocked", "manual_checkin_blocked", "manual_checkin_reason"}).
			AddRow(2, action, `["exact_fingerprint_repeat"]`, expires, paid, false, ""))
}

func TestManualCheckinBlockStopsCheckinWithoutBlockingAPIKeyCreation(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	policy := NewPolicy(policySettingsStub{}, NewStore(db))
	mock.ExpectQuery("SELECT risk_score, risk_action, risk_signals").WithArgs(int64(986)).
		WillReturnRows(sqlmock.NewRows([]string{"risk_score", "risk_action", "risk_signals", "risk_expires_at", "payment_unlocked", "manual_checkin_blocked", "manual_checkin_reason"}).
			AddRow(0, RiskActionNone, `[]`, nil, false, true, "manual review"))
	err := policy.CheckinRewardAllowed(context.Background(), 986)
	require.Error(t, err)
	require.Equal(t, "CHECKIN_ACCESS_DISABLED", infraerrors.Reason(err))

	mock.ExpectQuery("SELECT risk_score, risk_action, risk_signals").WithArgs(int64(986)).
		WillReturnRows(sqlmock.NewRows([]string{"risk_score", "risk_action", "risk_signals", "risk_expires_at", "payment_unlocked", "manual_checkin_blocked", "manual_checkin_reason"}).
			AddRow(0, RiskActionNone, `[]`, nil, false, true, "manual review"))
	require.NoError(t, policy.AllowAPIKeyCreation(context.Background(), 986))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCheckinAvailabilityReflectsExistingRewardRestriction(t *testing.T) {
	db, mock := newFingerprintSQLMock(t)
	defer func() { _ = db.Close() }()
	policy := NewPolicy(policySettingsStub{}, NewStore(db))

	mock.ExpectQuery("SELECT risk_score, risk_action, risk_signals").WithArgs(int64(986)).
		WillReturnRows(sqlmock.NewRows([]string{"risk_score", "risk_action", "risk_signals", "risk_expires_at", "payment_unlocked", "manual_checkin_blocked", "manual_checkin_reason"}).
			AddRow(0, RiskActionNone, `[]`, nil, false, true, "manual review"))

	var provider activitycontract.CheckinAvailabilityProvider = policy
	availability, err := provider.CheckinAvailability(context.Background(), 986)
	require.NoError(t, err)
	require.False(t, availability.Allowed)
	require.Equal(t, "reward_restricted", availability.Reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCheckinAvailabilityMatchesExistingRiskActionPolicy(t *testing.T) {
	for _, tc := range []struct {
		name    string
		action  string
		allowed bool
	}{
		{name: "high risk", action: RiskActionHigh},
		{name: "manual lock", action: RiskActionManualLock},
		{name: "manual unlock", action: RiskActionManualUnlock, allowed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := newFingerprintSQLMock(t)
			defer func() { _ = db.Close() }()
			policy := NewPolicy(policySettingsStub{}, NewStore(db))
			mock.ExpectQuery("SELECT risk_score, risk_action, risk_signals").WithArgs(int64(986)).
				WillReturnRows(sqlmock.NewRows([]string{"risk_score", "risk_action", "risk_signals", "risk_expires_at", "payment_unlocked", "manual_checkin_blocked", "manual_checkin_reason"}).
					AddRow(0, tc.action, `[]`, nil, false, false, ""))

			availability, err := policy.CheckinAvailability(context.Background(), 986)
			require.NoError(t, err)
			require.Equal(t, tc.allowed, availability.Allowed)
			if !tc.allowed {
				require.Equal(t, "reward_restricted", availability.Reason)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestManualCheckinBlockSurvivesAutomaticExpiryAndPaymentUnlock(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings map[string]string
		paid     bool
	}{
		{name: "expiry", settings: map[string]string{registrationsettings.KeyPaymentUnlock: "false"}},
		{name: "payment unlock", settings: map[string]string{registrationsettings.KeyPaymentUnlock: "true"}, paid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := newFingerprintSQLMock(t)
			defer func() { _ = db.Close() }()
			past := time.Now().Add(-time.Hour)
			mock.ExpectQuery("SELECT risk_score, risk_action, risk_signals").WithArgs(int64(986)).
				WillReturnRows(sqlmock.NewRows([]string{"risk_score", "risk_action", "risk_signals", "risk_expires_at", "payment_unlocked", "manual_checkin_blocked", "manual_checkin_reason"}).
					AddRow(3, RiskActionMedium, `[]`, past, false, true, "manual review"))
			if tc.paid {
				mock.ExpectQuery("SELECT COALESCE\\(SUM").WithArgs(int64(986)).
					WillReturnRows(sqlmock.NewRows([]string{"paid"}).AddRow(20.0))
				mock.ExpectExec("UPDATE custom_registration_risk_profiles").WithArgs(int64(986)).
					WillReturnResult(sqlmock.NewResult(0, 1))
			}
			policy := NewPolicy(policySettingsStub{values: tc.settings}, NewStore(db))
			err := policy.CheckinRewardAllowed(context.Background(), 986)
			require.Error(t, err)
			require.Equal(t, "CHECKIN_ACCESS_DISABLED", infraerrors.Reason(err))
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestManualRiskDecisionTakesPrecedenceOverPaymentsAndExpiry(t *testing.T) {
	for _, action := range []string{RiskActionManualLock, RiskActionManualUnlock} {
		t.Run(action, func(t *testing.T) {
			db, mock := newFingerprintSQLMock(t)
			defer func() { _ = db.Close() }()
			expectRiskProfile(mock, action, time.Now().Add(-time.Hour), true)
			decision, err := NewRiskStore(db, nil).Decision(context.Background(), 986)
			require.NoError(t, err)
			require.Equal(t, action, decision.Action)
			require.Equal(t, []string{"exact_fingerprint_repeat"}, decision.Signals)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestManualOverrideEnforcesBenefitGates(t *testing.T) {
	for _, action := range []string{RiskActionManualLock, RiskActionManualUnlock} {
		for _, operation := range []string{"checkin", "api_key", "reward"} {
			t.Run(action+"/"+operation, func(t *testing.T) {
				db, mock := newFingerprintSQLMock(t)
				defer func() { _ = db.Close() }()
				policy := NewPolicy(policySettingsStub{}, NewStore(db))
				expectRiskProfile(mock, action, nil, true)
				var err error
				switch operation {
				case "checkin":
					err = policy.CheckinRewardAllowed(context.Background(), 986)
				case "api_key":
					err = policy.AllowAPIKeyCreation(context.Background(), 986)
				case "reward":
					var blocked bool
					blocked, err = policy.IsRewardBlocked(context.Background(), 986)
					require.NoError(t, err)
					require.Equal(t, action == RiskActionManualLock, blocked)
				}
				if operation != "reward" && action == RiskActionManualLock {
					require.Error(t, err)
				} else {
					require.NoError(t, err)
				}
				require.NoError(t, mock.ExpectationsWereMet())
			})
		}
	}
}

func TestLowScoreObservationKeepsExistingEligibility(t *testing.T) {
	for _, repeat := range []bool{false, true} {
		t.Run(map[bool]string{false: "ordinary", true: "duplicate"}[repeat], func(t *testing.T) {
			db, mock := newFingerprintSQLMock(t)
			defer func() { _ = db.Close() }()
			policy := NewPolicy(policySettingsStub{}, NewStore(db))
			expectRiskProfile(mock, RiskActionNone, nil, false)
			mock.ExpectQuery("SELECT COALESCE\\(BOOL_OR").WithArgs(int64(986)).WillReturnRows(sqlmock.NewRows([]string{"blocked"}).AddRow(repeat))
			err := policy.CheckinRewardAllowed(context.Background(), 986)
			if repeat {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestAutomaticRiskExpiryAndPaymentUnlockRemainEffective(t *testing.T) {
	for _, paid := range []bool{false, true} {
		t.Run(map[bool]string{false: "expired", true: "paid"}[paid], func(t *testing.T) {
			db, mock := newFingerprintSQLMock(t)
			defer func() { _ = db.Close() }()
			expectRiskProfile(mock, RiskActionMedium, time.Now().Add(-time.Hour), false)
			settings := policySettingsStub{values: map[string]string{registrationsettings.KeyPaymentUnlock: "false"}}
			if paid {
				settings.values[registrationsettings.KeyPaymentUnlock] = "true"
				mock.ExpectQuery("SELECT COALESCE\\(SUM").WithArgs(int64(986)).WillReturnRows(sqlmock.NewRows([]string{"paid"}).AddRow(10.0))
				mock.ExpectExec("UPDATE custom_registration_risk_profiles").WithArgs(int64(986)).WillReturnResult(sqlmock.NewResult(0, 1))
			}
			decision, err := NewRiskStore(db, settings).Decision(context.Background(), 986)
			require.NoError(t, err)
			require.Equal(t, RiskActionNone, decision.Action)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
