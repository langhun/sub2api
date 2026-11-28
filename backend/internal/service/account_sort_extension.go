package service

import "sync"

// AccountSortExpressionExtension contributes an optional SQL ordering
// expression for account fields owned by an application extension.
type AccountSortExpressionExtension func(sortBy, extraSQL string) (expression string, ok bool)

var accountSortExtensionRegistry struct {
	sync.RWMutex
	extension AccountSortExpressionExtension
}

// RegisterAccountSortExpressionExtension installs the application's generic
// account sort extension and returns a function that restores the prior one.
func RegisterAccountSortExpressionExtension(extension AccountSortExpressionExtension) func() {
	accountSortExtensionRegistry.Lock()
	previous := accountSortExtensionRegistry.extension
	accountSortExtensionRegistry.extension = extension
	accountSortExtensionRegistry.Unlock()

	return func() {
		accountSortExtensionRegistry.Lock()
		accountSortExtensionRegistry.extension = previous
		accountSortExtensionRegistry.Unlock()
	}
}

// ResolveAccountSortExpression lets repositories apply registered extension
// ordering without importing feature-specific criteria.
func ResolveAccountSortExpression(sortBy, extraSQL string) (string, bool) {
	accountSortExtensionRegistry.RLock()
	extension := accountSortExtensionRegistry.extension
	accountSortExtensionRegistry.RUnlock()
	if extension == nil {
		return "", false
	}
	return extension(sortBy, extraSQL)
}
