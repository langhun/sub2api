package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildAccountForCreateAcceptsTypeSafeAPIKeyWithProbeEnabled(t *testing.T) {
	enabled := true
	account, err := buildAccountForCreate(&CreateAccountInput{
		Name:         "typesafe",
		Platform:     PlatformTypeSafe,
		Type:         AccountTypeAPIKey,
		Credentials:  map[string]any{"api_key": "ts-key", "base_url": "https://api.typesafe.ai"},
		ProbeEnabled: &enabled,
	}, map[string]any{})
	require.NoError(t, err)
	require.Equal(t, true, account.Extra[UpstreamBillingProbeEnabledExtraKey])
}
