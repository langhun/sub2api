package service

import (
	"net/http"
	"strconv"
	"strings"
	"time"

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
