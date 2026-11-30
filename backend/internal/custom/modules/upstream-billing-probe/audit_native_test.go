package upstreambillingprobe

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestNewNativeRateSyncAudit(t *testing.T) {
	observedAt := time.Date(2026, time.November, 30, 12, 30, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	loadedRate := 1.0
	account := &service.Account{
		ID:             42,
		RateMultiplier: &loadedRate,
		Extra: map[string]any{
			service.UpstreamBillingProbeEnabledExtraKey:    true,
			service.UpstreamBillingRateSyncEnabledExtraKey: true,
		},
	}
	snapshot := &service.UpstreamBillingProbeSnapshot{
		Status:     service.UpstreamBillingProbeStatusOK,
		ReceivedAt: &observedAt,
	}

	t.Run("successful write records previous and next rate", func(t *testing.T) {
		nextRate := 1.75
		audit := NewNativeRateSyncAudit(account, snapshot, 1.25, &nextRate)

		require.NotNil(t, audit)
		require.Equal(t, observedAt.UTC(), audit.CreatedAt)
		require.Equal(t, 200, audit.StatusCode)
		require.Equal(t, rateSyncAuditAction, audit.Action)
		require.Equal(t, int64(42), audit.Extra["account_id"])
		require.Equal(t, 1.25, audit.Extra["previous_rate"])
		require.Equal(t, 1.75, audit.Extra["new_rate"])
		require.Equal(t, "success", audit.Extra["outcome"])
		require.Equal(t, "upstream_probe_sync", audit.Extra["source"])
	})

	t.Run("invalid declared rate records rejection without a new rate", func(t *testing.T) {
		audit := NewNativeRateSyncAudit(account, snapshot, 1.25, nil)

		require.NotNil(t, audit)
		require.Equal(t, 409, audit.StatusCode)
		require.Equal(t, "rejected", audit.Extra["outcome"])
		require.Equal(t, "invalid_multiplier", audit.Extra["reason"])
		require.NotContains(t, audit.Extra, "new_rate")
	})

	t.Run("disabled synchronization does not create an audit", func(t *testing.T) {
		disabled := *account
		disabled.Extra = map[string]any{service.UpstreamBillingProbeEnabledExtraKey: true}

		require.Nil(t, NewNativeRateSyncAudit(&disabled, snapshot, 1.25, nil))
	})

	t.Run("failed probe does not create a rate sync audit", func(t *testing.T) {
		failed := *snapshot
		failed.Status = service.UpstreamBillingProbeStatusFailed
		require.Nil(t, NewNativeRateSyncAudit(account, &failed, 1.25, nil))
	})
}
