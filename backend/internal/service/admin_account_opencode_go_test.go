package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func openCodeGoAdminUsageAccount(id int64, apiKey string) *Account {
	previousAttempt := time.Date(2026, time.August, 15, 8, 0, 0, 0, time.UTC)
	return &Account{
		ID:       id,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Status:   StatusActive,
		Credentials: map[string]any{
			"api_key":  apiKey,
			"base_url": "https://opencode.ai/zen/go/v1",
		},
		Extra: map[string]any{
			OpenCodeGoUsageAutoRefreshExtraKey: true,
			OpenCodeGoUsageSnapshotExtraKey: &OpenCodeGoUsageSnapshot{
				Status:        OpenCodeGoUsageStatusOK,
				LastAttemptAt: previousAttempt,
				NextRefreshAt: previousAttempt.Add(time.Hour),
			},
		},
	}
}

func TestUpdateAccountPreservesOpenCodeGoManagedStateForUnrelatedEdit(t *testing.T) {
	accountID := int64(210)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*Account{
		accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
	}}

	updated, err := (&adminServiceImpl{accountRepo: repo}).UpdateAccount(context.Background(), accountID, &UpdateAccountInput{
		Extra: map[string]any{"custom": "value"},
	})

	require.NoError(t, err)
	require.Equal(t, true, updated.Extra[OpenCodeGoUsageAutoRefreshExtraKey])
	snapshot, ok := updated.Extra[OpenCodeGoUsageSnapshotExtraKey].(*OpenCodeGoUsageSnapshot)
	require.True(t, ok)
	require.Equal(t, OpenCodeGoUsageStatusOK, snapshot.Status)
	require.Equal(t, "value", updated.Extra["custom"])
}

func TestUpdateAccountRejectsInjectedOpenCodeGoManagedKeys(t *testing.T) {
	accountID := int64(211)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*Account{
		accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
	}}

	updated, err := (&adminServiceImpl{accountRepo: repo}).UpdateAccount(context.Background(), accountID, &UpdateAccountInput{
		Extra: map[string]any{
			OpenCodeGoUsageAutoRefreshExtraKey: false,
			OpenCodeGoUsageSnapshotExtraKey:    map[string]any{"status": "forged"},
			"custom":                           "value",
		},
	})

	require.NoError(t, err)
	require.Equal(t, true, updated.Extra[OpenCodeGoUsageAutoRefreshExtraKey])
	snapshot, ok := updated.Extra[OpenCodeGoUsageSnapshotExtraKey].(*OpenCodeGoUsageSnapshot)
	require.True(t, ok)
	require.Equal(t, OpenCodeGoUsageStatusOK, snapshot.Status)
	require.Equal(t, "value", updated.Extra["custom"])
}

func TestUpdateAccountClearsOpenCodeGoManagedStateWhenIdentityChanges(t *testing.T) {
	tests := []struct {
		name  string
		input *UpdateAccountInput
	}{
		{name: "api key", input: &UpdateAccountInput{Credentials: map[string]any{"api_key": "sk-new"}}},
		{name: "base url", input: &UpdateAccountInput{Credentials: map[string]any{"base_url": "https://api.openai.com/v1"}}},
		{name: "type", input: &UpdateAccountInput{Type: AccountTypeOAuth}},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountID := int64(220 + i)
			repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*Account{
				accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
			}}

			updated, err := (&adminServiceImpl{accountRepo: repo}).UpdateAccount(context.Background(), accountID, tt.input)

			require.NoError(t, err)
			require.NotContains(t, updated.Extra, OpenCodeGoUsageAutoRefreshExtraKey)
			require.NotContains(t, updated.Extra, OpenCodeGoUsageSnapshotExtraKey)
		})
	}
}

func TestUpdateAccountExtraDropsOpenCodeGoManagedKeys(t *testing.T) {
	accountID := int64(230)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*Account{
		accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
	}}

	err := (&adminServiceImpl{accountRepo: repo}).UpdateAccountExtra(context.Background(), accountID, map[string]any{
		OpenCodeGoUsageAutoRefreshExtraKey: false,
		OpenCodeGoUsageSnapshotExtraKey:    map[string]any{"status": "forged"},
		"custom":                           "value",
	})

	require.NoError(t, err)
	require.Len(t, repo.updates[accountID], 1)
	persisted := repo.updates[accountID][0]
	require.NotContains(t, persisted, OpenCodeGoUsageAutoRefreshExtraKey)
	require.NotContains(t, persisted, OpenCodeGoUsageSnapshotExtraKey)
	require.Equal(t, "value", persisted["custom"])
}

func TestBulkUpdateAccountsDropsOpenCodeGoManagedKeys(t *testing.T) {
	accountID := int64(240)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*Account{
		accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
	}}

	_, err := (&adminServiceImpl{accountRepo: repo}).BulkUpdateAccounts(context.Background(), &BulkUpdateAccountsInput{
		AccountIDs: []int64{accountID},
		Extra: map[string]any{
			OpenCodeGoUsageAutoRefreshExtraKey: false,
			OpenCodeGoUsageSnapshotExtraKey:    map[string]any{"status": "forged"},
			"custom":                           "value",
		},
	})

	require.NoError(t, err)
	require.Len(t, repo.bulkUpdates, 1)
	require.NotContains(t, repo.bulkUpdates[0].Extra, OpenCodeGoUsageAutoRefreshExtraKey)
	require.NotContains(t, repo.bulkUpdates[0].Extra, OpenCodeGoUsageSnapshotExtraKey)
	require.Equal(t, "value", repo.bulkUpdates[0].Extra["custom"])
}

func TestCreateAccountDropsOpenCodeGoManagedKeys(t *testing.T) {
	repo := &upstreamBillingProbeAccountRepo{}
	created, err := (&adminServiceImpl{accountRepo: repo}).CreateAccount(context.Background(), &CreateAccountInput{
		Name:                 "opencode",
		Platform:             PlatformOpenAI,
		Type:                 AccountTypeAPIKey,
		Credentials:          map[string]any{"api_key": "sk-1", "base_url": "https://opencode.ai/zen/go/v1"},
		SkipDefaultGroupBind: true,
		Extra: map[string]any{
			OpenCodeGoUsageAutoRefreshExtraKey: true,
			OpenCodeGoUsageSnapshotExtraKey:    map[string]any{"status": "forged"},
			"custom":                           "value",
		},
	})

	require.NoError(t, err)
	require.NotContains(t, created.Extra, OpenCodeGoUsageAutoRefreshExtraKey)
	require.NotContains(t, created.Extra, OpenCodeGoUsageSnapshotExtraKey)
	require.Equal(t, "value", created.Extra["custom"])
}
