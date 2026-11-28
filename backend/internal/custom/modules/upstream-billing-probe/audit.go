package upstreambillingprobe

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const rateSyncAuditAction = "admin.accounts.upstream_billing_probe.rate_sync"

func newRateSyncAudit(account *Account, snapshot *UpstreamBillingProbeSnapshot, nextRate *float64, outcome, reason string) *service.AuditLog {
	if account == nil || snapshot == nil {
		return nil
	}
	observedAt := time.Time{}
	if snapshot.ReceivedAt != nil {
		observedAt = snapshot.ReceivedAt.UTC()
	}
	extra := map[string]any{
		"account_id":   account.ID,
		"previous_rate": account.BillingRateMultiplier(),
		"observed_at":  observedAt,
		"outcome":      outcome,
		"reason":       reason,
		"source":       upstreamBillingRateObservationSource,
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
