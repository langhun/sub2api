package service

import "sync"

// AccountConfigurationExtension provides application-owned configuration
// behavior at account create, update, and bulk-update seams.
type AccountConfigurationExtension struct {
	Create                  func(input *CreateAccountInput, account *Account) error
	Update                  func(previous, updated *Account, input *UpdateAccountInput) error
	PersistenceExtraUpdates func(input *UpdateAccountInput) map[string]any
	MergeLockedExtra        func(current, candidate map[string]any, account *Account, identityUnchanged bool, explicitUpdates map[string]any) map[string]any
	NeedsTargets            func(input *BulkUpdateAccountsInput) bool
	BulkUpdate              func(targets []*Account, input *BulkUpdateAccountsInput, updates *AccountBulkUpdate) error
	ReconcileExtra          func(existing, target *Account, extra map[string]any)
	SanitizeExtra           func(updates map[string]any)
}

var accountConfigurationExtensionRegistry struct {
	sync.RWMutex
	extension AccountConfigurationExtension
}

// RegisterAccountConfigurationExtension installs an account configuration
// extension and returns a function that restores the previous registration.
func RegisterAccountConfigurationExtension(extension AccountConfigurationExtension) func() {
	accountConfigurationExtensionRegistry.Lock()
	previous := accountConfigurationExtensionRegistry.extension
	accountConfigurationExtensionRegistry.extension = extension
	accountConfigurationExtensionRegistry.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			accountConfigurationExtensionRegistry.Lock()
			accountConfigurationExtensionRegistry.extension = previous
			accountConfigurationExtensionRegistry.Unlock()
		})
	}
}

func currentAccountConfigurationExtension() AccountConfigurationExtension {
	accountConfigurationExtensionRegistry.RLock()
	defer accountConfigurationExtensionRegistry.RUnlock()
	return accountConfigurationExtensionRegistry.extension
}

// SanitizeAccountConfigurationExtra removes managed keys from an untrusted
// account Extra payload before a request adapter adds explicitly supported
// compatibility fields.
func SanitizeAccountConfigurationExtra(updates map[string]any) {
	if sanitize := currentAccountConfigurationExtension().SanitizeExtra; sanitize != nil {
		sanitize(updates)
	}
}

// MergeLockedAccountConfigurationExtra allows a module to reconcile its
// managed Extra keys from the latest row state while the repository holds the
// account lock. The core repository remains responsible for locking and
// persisting the returned map, not feature-specific key policy.
func MergeLockedAccountConfigurationExtra(
	current, candidate map[string]any,
	account *Account,
	identityUnchanged bool,
	explicitUpdates map[string]any,
) map[string]any {
	merged := make(map[string]any, len(candidate)+len(explicitUpdates))
	for key, value := range candidate {
		merged[key] = value
	}
	for key, value := range explicitUpdates {
		merged[key] = value
	}
	if merge := currentAccountConfigurationExtension().MergeLockedExtra; merge != nil {
		return merge(current, merged, account, identityUnchanged, explicitUpdates)
	}
	return merged
}
