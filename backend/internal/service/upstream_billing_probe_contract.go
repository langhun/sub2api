package service

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// These extra keys remain account-contract constants while the probe runner
// itself is owned by the custom Overlay module. Task 3 will replace the
// temporary snapshot bridge with the generic atomic account extension.
const (
	UpstreamBillingProbeExtraKey           = "upstream_billing_probe"
	UpstreamBillingProbeEnabledExtraKey    = "upstream_billing_probe_enabled"
	UpstreamBillingRateSyncEnabledExtraKey = "upstream_billing_rate_sync_enabled"
	UpstreamBillingProbeStatusOK           = "ok"
	UpstreamBillingProbeStatusUnsupported  = "unsupported"
	UpstreamBillingProbeStatusFailed       = "failed"
)

var ErrUpstreamBillingProbeAccountInvalid = infraerrors.BadRequest("UPSTREAM_BILLING_PROBE_ACCOUNT_INVALID", "account is not an API key account")
var ErrUpstreamBillingProbeIdentityChanged = infraerrors.Conflict(
	"UPSTREAM_BILLING_PROBE_IDENTITY_CHANGED", "account identity changed during upstream billing probe; retry the probe",
)
var (
	ErrUpstreamBillingRateSyncBulkConflict = infraerrors.Conflict("UPSTREAM_BILLING_RATE_SYNC_BULK_CONFLICT", "account rate multiplier cannot be changed in bulk while upstream billing rate sync is enabled")
	ErrUpstreamBillingRateSyncConflict     = infraerrors.Conflict("UPSTREAM_BILLING_RATE_SYNC_CONFLICT", "account rate multiplier cannot be changed while upstream billing rate sync is enabled")
)

// UpstreamBillingProbeSnapshot is a temporary repository-port DTO. It is
// intentionally limited to the persistence adapter and will be removed when
// Task 3 generalizes account snapshot updates.
type UpstreamBillingProbeSnapshot struct {
	Status               string         `json:"status"`
	Data                 map[string]any `json:"data,omitempty"`
	ReceivedAt           *time.Time     `json:"received_at,omitempty"`
	FreshUntil           *time.Time     `json:"fresh_until,omitempty"`
	LastAttemptAt        time.Time      `json:"last_attempt_at"`
	NextProbeAt          time.Time      `json:"next_probe_at"`
	FailureCount         int            `json:"failure_count,omitempty"`
	HTTPStatus           int            `json:"http_status,omitempty"`
	LastError            string         `json:"last_error,omitempty"`
	SyncedRateMultiplier *float64       `json:"synced_rate_multiplier,omitempty"`
}

func IsUpstreamBillingProbeIdentity(platform, accountType string) bool {
	return accountType == AccountTypeAPIKey && domain.IsConcretePlatform(platform)
}

func isUpstreamBillingProbeAccount(account *Account) bool {
	return account != nil && IsUpstreamBillingProbeIdentity(account.Platform, account.Type)
}

func upstreamBillingProbeEnabled(account *Account) bool {
	if account == nil || account.Extra == nil {
		return false
	}
	value, ok := account.Extra[UpstreamBillingProbeEnabledExtraKey].(bool)
	return ok && value
}

func upstreamBillingRateSyncEnabled(account *Account) bool {
	if account == nil || account.Extra == nil {
		return false
	}
	value, ok := account.Extra[UpstreamBillingRateSyncEnabledExtraKey].(bool)
	return ok && value && upstreamBillingProbeEnabled(account)
}

func decodeUpstreamBillingProbeSnapshot(extra map[string]any) *UpstreamBillingProbeSnapshot {
	if extra == nil {
		return nil
	}
	raw, exists := extra[UpstreamBillingProbeExtraKey]
	if !exists {
		return nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var snapshot UpstreamBillingProbeSnapshot
	if err := json.Unmarshal(encoded, &snapshot); err != nil || (snapshot.Status != UpstreamBillingProbeStatusOK && snapshot.Status != UpstreamBillingProbeStatusFailed && snapshot.Status != UpstreamBillingProbeStatusUnsupported) {
		return nil
	}
	return &snapshot
}

func upstreamBillingRateAt(data map[string]any, now time.Time) (float64, bool) {
	if data == nil {
		return 0, false
	}
	if peakEnabled, ok := data["peak_rate_enabled"].(bool); ok && peakEnabled {
		if timezoneName, ok := data["timezone"].(string); ok {
			if location, err := time.LoadLocation(timezoneName); err == nil {
				if start, ok1 := data["peak_start"].(string); ok1 {
					if end, ok2 := data["peak_end"].(string); ok2 {
						if multiplier, ok3 := data["peak_rate_multiplier"].(float64); ok3 && multiplier >= 0 && !math.IsNaN(multiplier) && !math.IsInf(multiplier, 0) {
							if startAt, e1 := time.Parse("15:04", start); e1 == nil {
								if endAt, e2 := time.Parse("15:04", end); e2 == nil {
									minute := now.In(location).Hour()*60 + now.In(location).Minute()
									if minute >= startAt.Hour()*60+startAt.Minute() && minute < endAt.Hour()*60+endAt.Minute() {
										return multiplier, true
									}
								}
							}
						}
					}
				}
			}
		}
	}
	value, ok := data["effective_rate_multiplier"].(float64)
	return value, ok && value >= 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

func probeTimePtr(value time.Time) *time.Time { return &value }

// retryAfter remains shared by existing usage refreshers; the Overlay probe
// has its own copy for its runner state machine.
func retryAfter(header http.Header, now time.Time) time.Duration {
	value := strings.TrimSpace(header.Get("Retry-After"))
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil && at.After(now) {
		return at.Sub(now)
	}
	return 0
}

func safeProbeError(err error) string {
	if errors.Is(err, ErrUpstreamBillingProbeAccountInvalid) {
		return ErrUpstreamBillingProbeAccountInvalid.Error()
	}
	return "probe_failed"
}
