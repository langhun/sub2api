package upstreambillingprobe

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	upstreamBillingRateObservationSource = "upstream_probe_sync"
	upstreamBillingWarningMissing        = "probe_snapshot_missing"
	upstreamBillingWarningStale          = "probe_snapshot_stale"
	upstreamBillingWarningFailed         = "probe_failed"
	upstreamBillingWarningUnsupported    = "probe_unsupported"
)

// NewRateObservationEvaluator adapts the probe-owned snapshot and its current
// time-dependent multiplier policy to the service's generic rate observation
// extension point.
func NewRateObservationEvaluator() service.RateObservationEvaluator {
	return evaluateUpstreamBillingRateObservation
}

func evaluateUpstreamBillingRateObservation(account *Account, at time.Time) service.RateObservation {
	if !isUpstreamBillingProbeAccount(account) {
		return service.RateObservation{}
	}

	observation := service.RateObservation{}
	if upstreamBillingRateSyncEnabled(account) {
		observation.Source = upstreamBillingRateObservationSource
	}

	snapshot := decodeUpstreamBillingProbeSnapshot(account.Extra)
	if snapshot == nil {
		observation.Warnings = appendObservationWarning(observation.Warnings, upstreamBillingWarningMissing, observation.Source != "")
		return observation
	}
	switch snapshot.Status {
	case service.UpstreamBillingProbeStatusFailed:
		observation.Warnings = appendObservationWarning(observation.Warnings, upstreamBillingWarningFailed, observation.Source != "")
	case service.UpstreamBillingProbeStatusUnsupported:
		observation.Warnings = appendObservationWarning(observation.Warnings, upstreamBillingWarningUnsupported, observation.Source != "")
	case service.UpstreamBillingProbeStatusOK:
		if snapshot.FreshUntil == nil || !at.Before(*snapshot.FreshUntil) {
			observation.Warnings = appendObservationWarning(observation.Warnings, upstreamBillingWarningStale, observation.Source != "")
		}
	}

	if (snapshot.Status != service.UpstreamBillingProbeStatusOK && snapshot.Status != service.UpstreamBillingProbeStatusFailed) ||
		snapshot.ReceivedAt == nil || snapshot.ReceivedAt.IsZero() {
		return observation
	}
	receivedAt := *snapshot.ReceivedAt
	freshUntil := snapshot.FreshUntil
	if freshUntil == nil && snapshot.Status == service.UpstreamBillingProbeStatusOK {
		interval := snapshot.NextProbeAt.Sub(receivedAt)
		if interval > 0 {
			inferredFreshUntil := receivedAt.Add(2 * interval)
			freshUntil = &inferredFreshUntil
		}
	}
	if freshUntil == nil || !freshUntil.After(receivedAt) || at.Before(receivedAt) || at.After(*freshUntil) {
		return observation
	}

	rate, ok := upstreamBillingRateAt(snapshot.Data, at)
	if ok {
		observation.Rate = rate
		observation.Available = true
	}
	return observation
}

func appendObservationWarning(warnings []string, warning string, enabled bool) []string {
	if enabled {
		return append(warnings, warning)
	}
	return warnings
}
