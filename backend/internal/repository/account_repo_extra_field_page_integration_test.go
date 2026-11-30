//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestListByExtraFieldPageUsesStableBoundedCursor(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	repo := newAccountRepositoryWithSQL(tx.Client(), tx, nil)

	insert := func(name string, enabled bool) int64 {
		t.Helper()
		var id int64
		err := scanSingleRow(ctx, tx, `
			INSERT INTO accounts (name, platform, type, status, extra)
			VALUES ($1, 'openai', $2, 'active', jsonb_build_object('module_enabled', $3::boolean))
			RETURNING id
		`, []any{name, service.AccountTypeAPIKey, enabled}, &id)
		require.NoError(t, err)
		return id
	}

	firstID := insert("module-page-first", true)
	_ = insert("module-page-filtered", false)
	lastID := insert("module-page-last", true)

	first, err := repo.ListByExtraFieldPage(ctx, "module_enabled", true, 0, 1)
	require.NoError(t, err)
	require.Len(t, first.Accounts, 1)
	require.Equal(t, firstID, first.Accounts[0].ID)
	require.Equal(t, firstID, first.NextAfterID)
	require.True(t, first.HasMore)

	last, err := repo.ListByExtraFieldPage(ctx, "module_enabled", true, first.NextAfterID, 1)
	require.NoError(t, err)
	require.Len(t, last.Accounts, 1)
	require.Equal(t, lastID, last.Accounts[0].ID)
	require.Equal(t, lastID, last.NextAfterID)
	require.False(t, last.HasMore)
}
