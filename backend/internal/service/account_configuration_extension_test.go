package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpstreamBillingProbeAccountExtensionRegistryRunsForCreateUpdateAndBulkUpdate(t *testing.T) {
	restore := RegisterAccountConfigurationExtension(AccountConfigurationExtension{
		Create: func(_ *CreateAccountInput, account *Account) error {
			if account.Extra == nil {
				account.Extra = make(map[string]any)
			}
			account.Extra["extension_create"] = true
			return nil
		},
		Update: func(_ *Account, account *Account, _ *UpdateAccountInput) error {
			if account.Extra == nil {
				account.Extra = make(map[string]any)
			}
			account.Extra["extension_update"] = true
			return nil
		},
		NeedsTargets: func(input *BulkUpdateAccountsInput) bool {
			return input.Name == "bulk"
		},
		BulkUpdate: func(targets []*Account, _ *BulkUpdateAccountsInput, updates *AccountBulkUpdate) error {
			require.Len(t, targets, 1)
			if updates.Extra == nil {
				updates.Extra = make(map[string]any)
			}
			updates.Extra["extension_bulk"] = true
			return nil
		},
		SanitizeExtra: func(updates map[string]any) {
			delete(updates, "managed_extension")
		},
	})
	defer restore()

	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*Account{
		1: {ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive},
	}}
	svc := &adminServiceImpl{accountRepo: repo}

	created, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name: "new", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "key"}, SkipDefaultGroupBind: true,
	})
	require.NoError(t, err)
	require.Equal(t, true, created.Extra["extension_create"])

	updated, err := svc.UpdateAccount(context.Background(), 1, &UpdateAccountInput{Name: "updated"})
	require.NoError(t, err)
	require.Equal(t, true, updated.Extra["extension_update"])

	_, err = svc.BulkUpdateAccounts(context.Background(), &BulkUpdateAccountsInput{
		AccountIDs: []int64{1}, Name: "bulk",
	})
	require.NoError(t, err)
	require.Equal(t, true, repo.bulkUpdates[0].Extra["extension_bulk"])

	require.NoError(t, svc.UpdateAccountExtra(context.Background(), 1, map[string]any{
		"managed_extension": "forged",
		"custom":            "kept",
	}))
	require.Equal(t, map[string]any{"custom": "kept"}, repo.updates[1][0])
}

func TestAccountConfigurationExtensionPropagatesCreateFailure(t *testing.T) {
	wantErr := errors.New("extension rejected account")
	restore := RegisterAccountConfigurationExtension(AccountConfigurationExtension{
		Create: func(_ *CreateAccountInput, _ *Account) error { return wantErr },
	})
	defer restore()

	_, err := (&adminServiceImpl{accountRepo: &upstreamBillingProbeAccountRepo{}}).CreateAccount(
		context.Background(),
		&CreateAccountInput{
			Name: "test", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
			Credentials: map[string]any{"api_key": "key"}, SkipDefaultGroupBind: true,
		},
	)
	require.ErrorIs(t, err, wantErr)
}
