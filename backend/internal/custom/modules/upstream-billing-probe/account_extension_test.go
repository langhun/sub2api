package upstreambillingprobe

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUpstreamBillingProbeAccountExtensionCreateCleansManagedExtraAndEnablesOnlyEligibleAccounts(t *testing.T) {
	extension := AccountConfigurationExtension()
	enabled := true
	account := &service.Account{
		Platform: service.PlatformOpenAI,
		Type:     service.AccountTypeAPIKey,
		Extra: map[string]any{
			"custom": "kept",
			service.UpstreamBillingProbeEnabledExtraKey:    true,
			service.UpstreamBillingRateSyncEnabledExtraKey: true,
			service.UpstreamBillingProbeExtraKey:           map[string]any{"status": "stale"},
		},
	}
	err := extension.Create(&service.CreateAccountInput{Extra: map[string]any{service.UpstreamBillingProbeEnabledExtraKey: enabled}}, account)
	require.NoError(t, err)
	require.Equal(t, "kept", account.Extra["custom"])
	require.True(t, account.Extra[service.UpstreamBillingProbeEnabledExtraKey].(bool))
	require.NotContains(t, account.Extra, service.UpstreamBillingRateSyncEnabledExtraKey)
	require.NotContains(t, account.Extra, service.UpstreamBillingProbeExtraKey)

	typeSafe := &service.Account{
		Platform: service.PlatformTypeSafe,
		Type:     service.AccountTypeAPIKey,
	}
	err = extension.Create(&service.CreateAccountInput{Extra: map[string]any{service.UpstreamBillingProbeEnabledExtraKey: enabled}}, typeSafe)
	require.NoError(t, err)
	require.True(t, typeSafe.Extra[service.UpstreamBillingProbeEnabledExtraKey].(bool))

	invalid := &service.Account{Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth}
	err = extension.Create(&service.CreateAccountInput{Extra: map[string]any{service.UpstreamBillingProbeEnabledExtraKey: enabled}}, invalid)
	require.ErrorIs(t, err, service.ErrUpstreamBillingProbeAccountInvalid)

	extra := map[string]any{
		"custom": "kept",
		service.UpstreamBillingProbeEnabledExtraKey:    true,
		service.UpstreamBillingRateSyncEnabledExtraKey: true,
		service.UpstreamBillingProbeExtraKey:           map[string]any{"status": "forged"},
	}
	extension.SanitizeExtra(extra)
	require.Equal(t, "kept", extra["custom"])
	require.NotContains(t, extra, service.UpstreamBillingProbeEnabledExtraKey)
	require.NotContains(t, extra, service.UpstreamBillingRateSyncEnabledExtraKey)
	require.NotContains(t, extra, service.UpstreamBillingProbeExtraKey)
}

func TestUpstreamBillingProbeAccountExtensionUpdatePreservesUnrelatedExtraAndInvalidatesChangedIdentity(t *testing.T) {
	extension := AccountConfigurationExtension()
	previous := &service.Account{
		ID: 1, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "old"},
		Extra: map[string]any{
			"custom": "before",
			service.UpstreamBillingProbeEnabledExtraKey:    true,
			service.UpstreamBillingRateSyncEnabledExtraKey: true,
			service.UpstreamBillingProbeExtraKey:           map[string]any{"status": "ok"},
		},
	}
	updated := *previous
	updated.Credentials = map[string]any{"api_key": "new"}
	updated.Extra = map[string]any{"custom": "after"}
	err := extension.Update(previous, &updated, &service.UpdateAccountInput{Extra: map[string]any{"custom": "after"}})
	require.NoError(t, err)
	require.Equal(t, "after", updated.Extra["custom"])
	require.True(t, updated.Extra[service.UpstreamBillingProbeEnabledExtraKey].(bool))
	require.True(t, updated.Extra[service.UpstreamBillingRateSyncEnabledExtraKey].(bool))
	require.NotContains(t, updated.Extra, service.UpstreamBillingProbeExtraKey)

	disabled := false
	err = extension.Update(previous, &updated, &service.UpdateAccountInput{Extra: map[string]any{service.UpstreamBillingProbeEnabledExtraKey: disabled}})
	require.NoError(t, err)
	require.False(t, updated.Extra[service.UpstreamBillingProbeEnabledExtraKey].(bool))
	require.False(t, updated.Extra[service.UpstreamBillingRateSyncEnabledExtraKey].(bool))
}

func TestUpstreamBillingProbeAccountExtensionRejectsManualRateAndBulkRateSyncConflict(t *testing.T) {
	extension := AccountConfigurationExtension()
	enabled := true
	account := &service.Account{
		Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		Extra: map[string]any{
			service.UpstreamBillingProbeEnabledExtraKey:    true,
			service.UpstreamBillingRateSyncEnabledExtraKey: true,
		},
	}
	rate := 1.5
	updated := *account
	updated.Extra = map[string]any{
		service.UpstreamBillingProbeEnabledExtraKey:    true,
		service.UpstreamBillingRateSyncEnabledExtraKey: true,
	}
	err := extension.Update(account, &updated, &service.UpdateAccountInput{RateMultiplier: &rate})
	require.ErrorIs(t, err, service.ErrUpstreamBillingRateSyncConflict)

	bulk := &service.AccountBulkUpdate{}
	err = extension.BulkUpdate([]*service.Account{account}, &service.BulkUpdateAccountsInput{
		AccountIDs: []int64{account.ID}, Extra: map[string]any{service.UpstreamBillingProbeEnabledExtraKey: enabled}, RateMultiplier: &rate,
	}, bulk)
	require.Error(t, err)
}

func TestUpstreamBillingProbeAccountExtensionBulkEnableDisableAndIdentityInvalidation(t *testing.T) {
	extension := AccountConfigurationExtension()
	enabled := true
	disabled := false
	account := &service.Account{
		ID: 17, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "old"},
		Extra: map[string]any{
			service.UpstreamBillingProbeEnabledExtraKey:    true,
			service.UpstreamBillingRateSyncEnabledExtraKey: true,
			service.UpstreamBillingProbeExtraKey:           map[string]any{"status": "ok"},
		},
	}

	enableUpdates := &service.AccountBulkUpdate{}
	require.NoError(t, extension.BulkUpdate(
		[]*service.Account{account},
		&service.BulkUpdateAccountsInput{Extra: map[string]any{service.UpstreamBillingProbeEnabledExtraKey: enabled}},
		enableUpdates,
	))
	require.Equal(t, true, enableUpdates.Extra[service.UpstreamBillingProbeEnabledExtraKey])

	disableUpdates := &service.AccountBulkUpdate{}
	require.NoError(t, extension.BulkUpdate(
		[]*service.Account{account},
		&service.BulkUpdateAccountsInput{Extra: map[string]any{service.UpstreamBillingProbeEnabledExtraKey: disabled}},
		disableUpdates,
	))
	require.Equal(t, false, disableUpdates.Extra[service.UpstreamBillingProbeEnabledExtraKey])
	require.Equal(t, false, disableUpdates.Extra[service.UpstreamBillingRateSyncEnabledExtraKey])
	require.Nil(t, disableUpdates.Extra[service.UpstreamBillingProbeExtraKey])

	changedIdentity := &service.AccountBulkUpdate{}
	require.NoError(t, extension.BulkUpdate(
		[]*service.Account{account},
		&service.BulkUpdateAccountsInput{Credentials: map[string]any{"api_key": "new"}},
		changedIdentity,
	))
	require.Contains(t, changedIdentity.Extra, service.UpstreamBillingProbeExtraKey)
	require.Nil(t, changedIdentity.Extra[service.UpstreamBillingProbeExtraKey])

	unchangedIdentity := &service.AccountBulkUpdate{}
	require.NoError(t, extension.BulkUpdate(
		[]*service.Account{account},
		&service.BulkUpdateAccountsInput{Credentials: map[string]any{"model_mapping": map[string]any{"a": "b"}}},
		unchangedIdentity,
	))
	require.Empty(t, unchangedIdentity.Extra)
}

func TestUpstreamBillingProbeAccountExtensionValidatesTypedUpdateSettings(t *testing.T) {
	extension := AccountConfigurationExtension()
	account := &service.Account{Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey}

	tests := []struct {
		name  string
		input *service.UpdateAccountInput
	}{
		{
			name:  "invalid probe extra type",
			input: &service.UpdateAccountInput{Extra: map[string]any{service.UpstreamBillingProbeEnabledExtraKey: "true"}},
		},
		{
			name: "sync cannot be enabled while probe is explicitly disabled",
			input: &service.UpdateAccountInput{Extra: map[string]any{
				service.UpstreamBillingProbeEnabledExtraKey:    false,
				service.UpstreamBillingRateSyncEnabledExtraKey: true,
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updated := *account
			require.Error(t, extension.Update(account, &updated, tt.input))
		})
	}
}

func boolPointer(value bool) *bool { return &value }

func TestUpstreamBillingProbeAccountExtensionReconcilesCRSExtraOnlyForMatchingIdentity(t *testing.T) {
	extension := AccountConfigurationExtension()
	existing := &service.Account{
		ID: 7, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "same"},
		Extra: map[string]any{
			service.UpstreamBillingProbeEnabledExtraKey:    true,
			service.UpstreamBillingRateSyncEnabledExtraKey: true,
			service.UpstreamBillingProbeExtraKey:           map[string]any{"status": "ok"},
		},
	}
	target := &service.Account{
		Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "same"},
	}
	extra := map[string]any{"custom": "kept"}
	extension.ReconcileExtra(existing, target, extra)
	require.Equal(t, "kept", extra["custom"])
	require.True(t, extra[service.UpstreamBillingProbeEnabledExtraKey].(bool))
	require.True(t, extra[service.UpstreamBillingRateSyncEnabledExtraKey].(bool))
	require.Equal(t, existing.Extra[service.UpstreamBillingProbeExtraKey], extra[service.UpstreamBillingProbeExtraKey])

	target.Credentials = map[string]any{"api_key": "different"}
	extra = map[string]any{"custom": "kept"}
	extension.ReconcileExtra(existing, target, extra)
	require.Equal(t, "kept", extra["custom"])
	require.True(t, extra[service.UpstreamBillingProbeEnabledExtraKey].(bool))
	require.True(t, extra[service.UpstreamBillingRateSyncEnabledExtraKey].(bool))
	require.NotContains(t, extra, service.UpstreamBillingProbeExtraKey)
}
