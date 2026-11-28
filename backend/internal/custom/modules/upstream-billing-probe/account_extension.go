package upstreambillingprobe

import (
	"reflect"
	"strconv"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// AccountConfigurationExtension returns the account lifecycle callbacks owned
// by the upstream billing probe Overlay.
func AccountConfigurationExtension() service.AccountConfigurationExtension {
	return service.AccountConfigurationExtension{
		Create:                  prepareProbeAccountCreate,
		Update:                  prepareProbeAccountUpdate,
		PersistenceExtraUpdates: probePersistenceExtraUpdates,
		MergeLockedExtra:        mergeLockedProbeExtra,
		NeedsTargets:            probeBulkUpdateNeedsTargets,
		BulkUpdate:              prepareProbeAccountBulkUpdate,
		ReconcileExtra:          reconcileProbeExtra,
		SanitizeExtra:           sanitizeProbeExtraUpdates,
	}
}

func probePersistenceExtraUpdates(input *service.UpdateAccountInput) map[string]any {
	if input == nil || input.Extra == nil {
		return nil
	}
	updates := make(map[string]any, 2)
	if value, exists := input.Extra[service.UpstreamBillingProbeEnabledExtraKey]; exists {
		updates[service.UpstreamBillingProbeEnabledExtraKey] = value
	}
	if value, exists := input.Extra[service.UpstreamBillingRateSyncEnabledExtraKey]; exists {
		updates[service.UpstreamBillingRateSyncEnabledExtraKey] = value
	}
	return updates
}

func mergeLockedProbeExtra(
	current, candidate map[string]any,
	account *service.Account,
	identityUnchanged bool,
	explicitUpdates map[string]any,
) map[string]any {
	extra := cloneProbeExtra(candidate)
	sanitizeProbeExtraUpdates(extra)
	if account == nil || !IsUpstreamBillingProbeIdentity(account.Platform, account.Type) {
		return extra
	}
	enabled, enabledPresent := current[service.UpstreamBillingProbeEnabledExtraKey].(bool)
	if requested, ok := explicitUpdates[service.UpstreamBillingProbeEnabledExtraKey].(bool); ok {
		enabled, enabledPresent = requested, true
	}
	rateSyncEnabled, rateSyncPresent := current[service.UpstreamBillingRateSyncEnabledExtraKey].(bool)
	if requested, ok := explicitUpdates[service.UpstreamBillingRateSyncEnabledExtraKey].(bool); ok {
		rateSyncEnabled, rateSyncPresent = requested, true
	}
	explicitlyDisabled := explicitUpdates[service.UpstreamBillingProbeEnabledExtraKey] == false
	if explicitlyDisabled {
		rateSyncEnabled, rateSyncPresent = false, true
	}
	if !enabled {
		rateSyncEnabled, rateSyncPresent = false, rateSyncPresent || enabledPresent
	}
	if enabledPresent {
		extra[service.UpstreamBillingProbeEnabledExtraKey] = enabled
	}
	if rateSyncPresent {
		extra[service.UpstreamBillingRateSyncEnabledExtraKey] = rateSyncEnabled
	}
	if identityUnchanged && !explicitlyDisabled {
		if snapshot, exists := current[service.UpstreamBillingProbeExtraKey]; exists {
			extra[service.UpstreamBillingProbeExtraKey] = snapshot
		}
	}
	return extra
}

func cloneProbeExtra(extra map[string]any) map[string]any {
	if extra == nil {
		return make(map[string]any)
	}
	cloned := make(map[string]any, len(extra))
	for key, value := range extra {
		cloned[key] = value
	}
	return cloned
}

func probeBulkUpdateNeedsTargets(input *service.BulkUpdateAccountsInput) bool {
	if input == nil || input.Extra == nil {
		return false
	}
	_, exists := input.Extra[service.UpstreamBillingProbeEnabledExtraKey]
	return exists
}

func sanitizeProbeExtraUpdates(updates map[string]any) {
	delete(updates, service.UpstreamBillingProbeEnabledExtraKey)
	delete(updates, service.UpstreamBillingRateSyncEnabledExtraKey)
	delete(updates, service.UpstreamBillingProbeExtraKey)
}

func reconcileProbeExtra(existing, target *service.Account, extra map[string]any) {
	delete(extra, service.UpstreamBillingProbeEnabledExtraKey)
	delete(extra, service.UpstreamBillingRateSyncEnabledExtraKey)
	delete(extra, service.UpstreamBillingProbeExtraKey)
	if existing == nil || target == nil ||
		!IsUpstreamBillingProbeIdentity(target.Platform, target.Type) {
		return
	}
	probeEnabled := false
	if enabled, ok := existing.Extra[service.UpstreamBillingProbeEnabledExtraKey]; ok {
		extra[service.UpstreamBillingProbeEnabledExtraKey] = enabled
		probeEnabled, _ = enabled.(bool)
	}
	if enabled, ok := existing.Extra[service.UpstreamBillingRateSyncEnabledExtraKey].(bool); ok {
		extra[service.UpstreamBillingRateSyncEnabledExtraKey] = enabled && probeEnabled
	}
	if reflect.DeepEqual(probeAccountIdentity(existing), probeAccountIdentity(target)) {
		if snapshot, ok := existing.Extra[service.UpstreamBillingProbeExtraKey]; ok {
			extra[service.UpstreamBillingProbeExtraKey] = snapshot
		}
	}
}

func prepareProbeAccountCreate(input *service.CreateAccountInput, account *service.Account) error {
	if account.Extra != nil {
		delete(account.Extra, service.UpstreamBillingProbeEnabledExtraKey)
		delete(account.Extra, service.UpstreamBillingRateSyncEnabledExtraKey)
		delete(account.Extra, service.UpstreamBillingProbeExtraKey)
	}
	probeEnabled, _ := input.Extra[service.UpstreamBillingProbeEnabledExtraKey].(bool)
	if !probeEnabled {
		return nil
	}
	if !IsUpstreamBillingProbeIdentity(account.Platform, account.Type) {
		return service.ErrUpstreamBillingProbeAccountInvalid
	}
	if account.Extra == nil {
		account.Extra = make(map[string]any)
	}
	account.Extra[service.UpstreamBillingProbeEnabledExtraKey] = true
	return nil
}

func prepareProbeAccountUpdate(previous, updated *service.Account, input *service.UpdateAccountInput) error {
	requestedProbeEnabled := probeEnabledFromExtra(input.Extra, service.UpstreamBillingProbeEnabledExtraKey)
	requestedRateSyncEnabled := probeEnabledFromExtra(input.Extra, service.UpstreamBillingRateSyncEnabledExtraKey)
	if input.Extra != nil {
		if raw, exists := input.Extra[service.UpstreamBillingProbeEnabledExtraKey]; exists {
			enabled, ok := raw.(bool)
			if !ok {
				return infraerrors.BadRequest("INVALID_UPSTREAM_BILLING_PROBE_ENABLED", "upstream_billing_probe_enabled must be a boolean")
			}
			if requestedProbeEnabled != nil && *requestedProbeEnabled != enabled {
				return infraerrors.BadRequest("CONFLICTING_UPSTREAM_BILLING_PROBE_ENABLED", "conflicting upstream_billing_probe_enabled values")
			}
			requestedProbeEnabled = &enabled
		}
		if raw, exists := input.Extra[service.UpstreamBillingRateSyncEnabledExtraKey]; exists {
			enabled, ok := raw.(bool)
			if !ok {
				return infraerrors.BadRequest("INVALID_UPSTREAM_BILLING_RATE_SYNC_ENABLED", "upstream_billing_rate_sync_enabled must be a boolean")
			}
			if requestedRateSyncEnabled != nil && *requestedRateSyncEnabled != enabled {
				return infraerrors.BadRequest("CONFLICTING_UPSTREAM_BILLING_RATE_SYNC_ENABLED", "conflicting upstream_billing_rate_sync_enabled values")
			}
			requestedRateSyncEnabled = &enabled
		}
	}
	if requestedRateSyncEnabled != nil && *requestedRateSyncEnabled {
		if requestedProbeEnabled != nil && !*requestedProbeEnabled {
			return infraerrors.BadRequest("UPSTREAM_BILLING_RATE_SYNC_REQUIRES_PROBE", "upstream billing rate sync requires upstream billing probe")
		}
		enabled := true
		requestedProbeEnabled = &enabled
	}
	if requestedProbeEnabled != nil && !*requestedProbeEnabled {
		disabled := false
		requestedRateSyncEnabled = &disabled
	}
	if (requestedProbeEnabled != nil && *requestedProbeEnabled) ||
		(requestedRateSyncEnabled != nil && *requestedRateSyncEnabled) {
		if !IsUpstreamBillingProbeIdentity(updated.Platform, updated.Type) {
			return service.ErrUpstreamBillingProbeAccountInvalid
		}
	}
	if updated.Extra == nil && (requestedProbeEnabled != nil || requestedRateSyncEnabled != nil) {
		updated.Extra = make(map[string]any)
	}
	if updated.Extra != nil {
		// Managed state is never accepted from the ordinary Extra payload.
		delete(updated.Extra, service.UpstreamBillingProbeEnabledExtraKey)
		delete(updated.Extra, service.UpstreamBillingRateSyncEnabledExtraKey)
		delete(updated.Extra, service.UpstreamBillingProbeExtraKey)
		if previous.Extra != nil {
			for _, key := range []string{
				service.UpstreamBillingProbeEnabledExtraKey,
				service.UpstreamBillingRateSyncEnabledExtraKey,
				service.UpstreamBillingProbeExtraKey,
			} {
				if value, exists := previous.Extra[key]; exists {
					updated.Extra[key] = value
				}
			}
		}
	}
	if requestedProbeEnabled != nil {
		updated.Extra[service.UpstreamBillingProbeEnabledExtraKey] = *requestedProbeEnabled
	}
	if requestedRateSyncEnabled != nil {
		updated.Extra[service.UpstreamBillingRateSyncEnabledExtraKey] = *requestedRateSyncEnabled
	}
	if !reflect.DeepEqual(probeAccountIdentity(previous), probeAccountIdentity(updated)) && updated.Extra != nil {
		delete(updated.Extra, service.UpstreamBillingProbeExtraKey)
		if !IsUpstreamBillingProbeIdentity(updated.Platform, updated.Type) {
			delete(updated.Extra, service.UpstreamBillingProbeEnabledExtraKey)
			delete(updated.Extra, service.UpstreamBillingRateSyncEnabledExtraKey)
		}
	}
	if input.RateMultiplier != nil && probeRateSyncEnabled(updated) {
		return service.ErrUpstreamBillingRateSyncConflict
	}
	return nil
}

func prepareProbeAccountBulkUpdate(targets []*service.Account, input *service.BulkUpdateAccountsInput, updates *service.AccountBulkUpdate) error {
	if updates.Extra != nil {
		delete(updates.Extra, service.UpstreamBillingProbeEnabledExtraKey)
		delete(updates.Extra, service.UpstreamBillingRateSyncEnabledExtraKey)
		delete(updates.Extra, service.UpstreamBillingProbeExtraKey)
	}
	requestedProbeEnabled := probeEnabledFromExtra(input.Extra, service.UpstreamBillingProbeEnabledExtraKey)
	if requestedProbeEnabled != nil {
		for _, account := range targets {
			if account == nil || !IsUpstreamBillingProbeIdentity(account.Platform, account.Type) {
				return service.ErrUpstreamBillingProbeAccountInvalid
			}
		}
		if updates.Extra == nil {
			updates.Extra = make(map[string]any)
		}
		updates.Extra[service.UpstreamBillingProbeEnabledExtraKey] = *requestedProbeEnabled
		if !*requestedProbeEnabled {
			updates.Extra[service.UpstreamBillingRateSyncEnabledExtraKey] = false
			updates.Extra[service.UpstreamBillingProbeExtraKey] = nil
		}
	}
	if probeIdentityCredentialsChanged(input.Credentials) || input.ProxyID != nil {
		if updates.Extra == nil {
			updates.Extra = make(map[string]any)
		}
		updates.Extra[service.UpstreamBillingProbeExtraKey] = nil
	}
	if input.RateMultiplier != nil {
		syncEnabledCount := 0
		for _, account := range targets {
			if probeRateSyncEnabled(account) {
				syncEnabledCount++
			}
		}
		if syncEnabledCount > 0 {
			return service.ErrUpstreamBillingRateSyncBulkConflict.WithMetadata(map[string]string{
				"count": strconv.Itoa(syncEnabledCount),
			})
		}
	}
	return nil
}

func probeEnabledFromExtra(extra map[string]any, key string) *bool {
	value, exists := extra[key]
	if !exists {
		return nil
	}
	enabled, ok := value.(bool)
	if !ok {
		return nil
	}
	return &enabled
}

func probeIdentityCredentialsChanged(credentials map[string]any) bool {
	for _, key := range []string{"api_key", "base_url", "header_override_enabled", "header_overrides"} {
		if _, ok := credentials[key]; ok {
			return true
		}
	}
	return false
}

func probeAccountIdentity(account *service.Account) map[string]any {
	if account == nil {
		return nil
	}
	identity := map[string]any{"platform": account.Platform, "type": account.Type, "proxy_id": nil}
	if account.ProxyID != nil {
		identity["proxy_id"] = *account.ProxyID
	}
	for _, key := range []string{"api_key", "base_url", "header_override_enabled", "header_overrides"} {
		if value, ok := account.Credentials[key]; ok {
			identity[key] = value
		}
	}
	return identity
}

func probeRateSyncEnabled(account *service.Account) bool {
	if account == nil || account.Extra == nil {
		return false
	}
	enabled, _ := account.Extra[service.UpstreamBillingRateSyncEnabledExtraKey].(bool)
	probe, _ := account.Extra[service.UpstreamBillingProbeEnabledExtraKey].(bool)
	return enabled && probe
}
