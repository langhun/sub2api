package repository

import (
	"context"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	dbaccount "github.com/Wei-Shaw/sub2api/ent/account"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAccountUpdateDoesNotWriteStaleRuntimeCooldown(t *testing.T) {
	for _, populated := range []bool{false, true} {
		name := "stale_empty_snapshot"
		if populated {
			name = "stale_populated_snapshot"
		}
		t.Run(name, func(t *testing.T) {
			var updateSQL string
			matcher := sqlmock.QueryMatcherFunc(func(expectedSQL, actualSQL string) error {
				if strings.HasPrefix(actualSQL, `UPDATE "accounts"`) {
					updateSQL = actualSQL
				}
				return sqlmock.QueryMatcherRegexp.Match(expectedSQL, actualSQL)
			})
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(matcher))
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })
			client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
			t.Cleanup(func() { _ = client.Close() })

			account := &service.Account{
				ID: 42, Name: "renamed", Platform: service.PlatformOpenAI,
				Type: service.AccountTypeAPIKey, Status: service.StatusActive,
				Credentials: map[string]any{"api_key": "test-key"}, Schedulable: true,
			}
			if populated {
				until := time.Now().Add(time.Hour)
				account.RateLimitedAt = &until
				account.RateLimitResetAt = &until
				account.OverloadUntil = &until
			}
			mock.ExpectQuery(`(?s)SELECT.*FOR NO KEY UPDATE`).
				WithArgs(int64(42), service.PlatformOpenAI, service.AccountTypeAPIKey, `{"api_key":"test-key"}`, nil).
				WillReturnRows(sqlmock.NewRows([]string{
					"identity", "ollama_identity", "proxy_identity", "probe_enabled", "rate_sync",
					"probe", "ollama_session", "ollama_auto", "ollama_snapshot", "opencode_identity",
					"opencode_auto", "opencode_snapshot", "grok_observed_models", "upstream_model_metadata",
				}).AddRow(true, false, true, nil, nil, nil, nil, nil, nil, false, nil, nil, nil, nil))
			mock.ExpectBegin()
			mock.ExpectExec(`UPDATE "accounts"`).WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectQuery(`SELECT .* FROM "accounts" WHERE "id" = \$1`).
				WithArgs(int64(42)).
				WillReturnRows(sqlmock.NewRows(dbaccount.Columns).AddRow(
					int64(42), time.Now(), time.Now(), nil, "renamed", nil, service.PlatformOpenAI,
					service.AccountTypeAPIKey, []byte(`{"api_key":"test-key"}`), []byte(`{}`), nil, nil,
					1, nil, 1, 1.0, service.StatusActive, nil, nil, nil, false, true, nil, nil,
					nil, int64(0), nil, nil, nil, nil, nil, nil, service.QuotaDimensionGlobal,
				))
			mock.ExpectCommit()

			repo := newAccountRepositoryWithSQL(client, db, nil)
			_, err = repo.updateLockedAccount(context.Background(), client, account, nil, nil, nil)
			require.NoError(t, err)
			require.NoError(t, mock.ExpectationsWereMet())
			require.NotEmpty(t, updateSQL)
			for _, field := range []string{
				"rate_limited_at", "rate_limit_reset_at", "overload_until",
				"temp_unschedulable_until", "temp_unschedulable_reason", "cooldown_generation",
			} {
				require.NotContains(t, updateSQL, `"`+field+`"`, "ordinary edits must leave runtime cooldowns to their conditional writers")
			}
		})
	}
}
