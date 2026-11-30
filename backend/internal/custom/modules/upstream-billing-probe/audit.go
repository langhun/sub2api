package upstreambillingprobe

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const rateSyncAuditAction = "admin.accounts.upstream_billing_probe.rate_sync"

// NewNativeRateSyncAudit builds the audit event for the upstream-owned probe
// service without making the repository depend on this custom module.
func NewNativeRateSyncAudit(
	account *service.Account,
	snapshot *service.UpstreamBillingProbeSnapshot,
	previousRate float64,
	nextRate *float64,
) *service.AuditLog {
	if account == nil || snapshot == nil || snapshot.Status != service.UpstreamBillingProbeStatusOK ||
		!upstreamBillingRateSyncEnabled(account) {
		return nil
	}

	outcome := "rejected"
	reason := "invalid_multiplier"
	if nextRate != nil {
		outcome = "success"
		reason = ""
	}
	return buildRateSyncAudit(account.ID, snapshot.ReceivedAt, previousRate, nextRate, outcome, reason)
}

func newRateSyncAudit(account *Account, snapshot *UpstreamBillingProbeSnapshot, nextRate *float64, outcome, reason string) *service.AuditLog {
	if account == nil || snapshot == nil {
		return nil
	}
	return buildRateSyncAudit(account.ID, snapshot.ReceivedAt, account.BillingRateMultiplier(), nextRate, outcome, reason)
}

func buildRateSyncAudit(accountID int64, receivedAt *time.Time, previousRate float64, nextRate *float64, outcome, reason string) *service.AuditLog {
	observedAt := time.Time{}
	if receivedAt != nil {
		observedAt = receivedAt.UTC()
	}
	extra := map[string]any{
		"account_id":    accountID,
		"previous_rate": previousRate,
		"observed_at":   observedAt,
		"outcome":       outcome,
		"reason":        reason,
		"source":        upstreamBillingRateObservationSource,
	}
	if nextRate != nil {
		extra["new_rate"] = *nextRate
	}
	statusCode := 200
	if outcome != "success" {
		statusCode = 409
	}
	return &service.AuditLog{
		CreatedAt:  observedAt,
		ActorRole:  "system",
		Action:     rateSyncAuditAction,
		StatusCode: statusCode,
		Extra:      extra,
	}
}
