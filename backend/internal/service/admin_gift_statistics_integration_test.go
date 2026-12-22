//go:build integration

package service_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	_ "github.com/Wei-Shaw/sub2api/ent/runtime"
	custommigrations "github.com/Wei-Shaw/sub2api/internal/custom/migrations"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	_ "github.com/lib/pq"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestGiftStatisticsPostgres(t *testing.T) {
	dsn := os.Getenv("SUB2API_GIFT_TEST_DSN")
	if dsn == "" {
		t.Skip("set SUB2API_GIFT_TEST_DSN to a fresh sub2api_gift_test_* database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	var name string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT current_database()`).Scan(&name))
	require.True(t, strings.HasPrefix(name, "sub2api_gift_test_"), "use an isolated, disposable test database")
	require.NoError(t, repository.ApplyMigrations(ctx, db))
	require.NoError(t, custommigrations.Apply(ctx, db))
	require.NoError(t, custommigrations.Apply(ctx, db))
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	users := repository.NewUserRepository(client, db)
	admin := service.NewAdminService(nil, users, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, client,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil).(service.AdminGiftBalanceService)
	u, err := client.User.Create().SetEmail("gift-test@example.test").SetUsername("Test Gift").SetPasswordHash("unused").SetBalance(38.50).Save(ctx)
	require.NoError(t, err)
	amount := decimal.RequireFromString
	assertBalance := func(expected string) {
		t.Helper()
		var balance string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT trim_scale(balance)::text FROM users WHERE id = $1`, u.ID).Scan(&balance))
		require.Equal(t, expected, balance)
	}
	const actor = "admin:9"
	for range 2 {
		updated, err := admin.RechargeWithGift(ctx, u.ID, actor, "test-recharge", amount("100.000000000000000001"), amount("20"), "manual top-up")
		require.NoError(t, err)
		require.Equal(t, 158.50, updated.Balance)
	}
	assertBalance("158.500000000000000001")
	_, err = admin.RechargeWithGift(ctx, u.ID, actor, "test-recharge", amount("100"), amount("21"), "manual top-up")
	require.Equal(t, "IDEMPOTENCY_KEY_CONFLICT", infraerrors.Reason(err))
	_, err = admin.RechargeWithGift(ctx, u.ID, actor, "test-invalid", amount("100"), amount("1e-99999999"), "manual top-up")
	require.Equal(t, "INVALID_GIFT_AMOUNT", infraerrors.Reason(err))
	var receipt int64
	require.NoError(t, db.QueryRow(`SELECT id FROM custom_admin_balance_grants WHERE request_key = 'test-recharge' AND principal = 100.000000000000000001 AND bonus = 20`).Scan(&receipt))
	var historyCount int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM redeem_codes WHERE used_by = $1 AND type IN ('admin_balance', 'admin_balance_gift')`, u.ID).Scan(&historyCount))
	require.Equal(t, 2, historyCount)

	_, err = db.Exec(`ALTER TABLE redeem_codes ADD CONSTRAINT test_gift_transaction CHECK (notes <> 'force rollback')`)
	require.NoError(t, err)
	_, err = admin.RechargeWithGift(ctx, u.ID, actor, "test-rollback", amount("7"), amount("2"), "force rollback")
	require.Error(t, err)
	assertBalance("158.500000000000000001")
	var rolledBack int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM custom_admin_balance_grants WHERE request_key = 'test-rollback'`).Scan(&rolledBack))
	require.Zero(t, rolledBack)
	_, err = admin.RechargeWithGift(ctx, u.ID, actor, "test-no-bonus", amount("3"), decimal.Zero, "no gift")
	require.NoError(t, err)
	assertBalance("161.500000000000000001")

	type reversalResult struct {
		key string
		err error
	}
	results := make(chan reversalResult, 2)
	for _, key := range []string{"reverse-one", "reverse-two"} {
		go func(key string) {
			results <- reversalResult{key, admin.ReverseRechargeGift(ctx, receipt, actor, key, amount("15"), "partial reversal")}
		}(key)
	}
	succeeded := ""
	for range 2 {
		result := <-results
		if result.err == nil {
			require.Empty(t, succeeded)
			succeeded = result.key
		} else {
			require.Equal(t, "GIFT_REVERSAL_EXCEEDS_REMAINING", infraerrors.Reason(result.err))
		}
	}
	require.NotEmpty(t, succeeded)
	require.NoError(t, admin.ReverseRechargeGift(ctx, receipt, actor, succeeded, amount("15"), "partial reversal"))
	assertBalance("146.500000000000000001")
	_, err = db.Exec(`UPDATE users SET balance = 2 WHERE id = $1`, u.ID)
	require.NoError(t, err)
	err = admin.ReverseRechargeGift(ctx, receipt, actor, "reversal-insufficient", amount("5"), "insufficient")
	require.Equal(t, "GIFT_INSUFFICIENT_BALANCE", infraerrors.Reason(err))
	assertBalance("2")

	seedHistoricalGifts(t, db, u.ID)
	data, err := admin.GetGiftStatistics(ctx, service.GiftStatisticsFilter{Search: "test gift", Limit: 10})
	require.NoError(t, err)
	var report struct {
		Totals map[string]any `json:"totals"`
		Users  []struct {
			ID  int64  `json:"id"`
			Net string `json:"net"`
		} `json:"users"`
		Sources  map[string]string `json:"sources"`
		LuckLoss string            `json:"luck_loss"`
		Coverage struct {
			Disputed int `json:"disputed_orders"`
			Unknown  int `json:"unknown_refunds"`
		} `json:"coverage"`
	}
	require.NoError(t, json.Unmarshal(data, &report))
	require.Equal(t, map[string]any{"granted": "56", "recovered": "20", "net": "36", "users": float64(1)}, report.Totals)
	require.Equal(t, map[string]string{"normal": "1", "luck": "5", "online": "30", "admin": "20"}, report.Sources)
	require.Equal(t, "-2", report.LuckLoss)
	require.Equal(t, 1, report.Coverage.Unknown)
	require.Equal(t, 1, report.Coverage.Disputed)
	require.Len(t, report.Users, 1)
	require.Equal(t, u.ID, report.Users[0].ID)
	require.Equal(t, "36", report.Users[0].Net)
	start := time.Date(2025, 1, 21, 0, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	end := start.AddDate(0, 0, 1)
	data, err = admin.GetUserGiftStatistics(ctx, u.ID, service.GiftStatisticsFilter{Source: "online", From: &start, Before: &end, Limit: 10})
	require.NoError(t, err)
	var detail struct {
		Totals map[string]string `json:"totals"`
		Count  int               `json:"count"`
	}
	require.NoError(t, json.Unmarshal(data, &detail))
	require.Equal(t, 1, detail.Count)
	require.Equal(t, "-5", detail.Totals["net"])
	_, err = db.Exec(`UPDATE users SET deleted_at = NOW() WHERE id = $1`, u.ID)
	require.NoError(t, err)
	data, err = admin.GetGiftStatistics(ctx, service.GiftStatisticsFilter{Limit: 10})
	require.NoError(t, err)
	require.Contains(t, string(data), `"deleted": true`)
	require.NotContains(t, string(data), u.Email)
}

func seedHistoricalGifts(t *testing.T, db *sql.DB, userID int64) {
	t.Helper()
	_, err := db.Exec(`INSERT INTO checkins (user_id, checkin_date, reward_amount, streak_days, checkin_type)
VALUES ($1, '2025-01-10', 1, 1, 'normal'), ($1, '2025-01-11', 5, 2, 'luck'),
       ($1, '2025-01-12', -2, 3, 'luck'), ($1, '2025-01-13', 0, 4, 'luck')`, userID)
	require.NoError(t, err)
	for _, fixture := range []struct {
		trade            string
		bonus            int
		legacy           int
		complete, refund bool
		audit            string
	}{
		{"overlap", 20, 20, true, true, `{"balanceDeducted":30,"giftBonusRecovered":5}`},
		{"native", 10, 0, true, true, `{"refundAmount":25,"balanceDeducted":20}`},
		{"disputed", 25, 20, true, false, ""},
		{"unfinished", 40, 0, false, false, ""},
	} {
		var id int64
		err := db.QueryRow(`INSERT INTO payment_orders(user_id, amount, pay_amount, bonus_amount, out_trade_no, expires_at, completed_at, refund_at, status)
VALUES ($1, 120, 100, $2, $3, NOW(), CASE WHEN $4 THEN '2025-01-20T07:00:00Z'::timestamptz END,
    CASE WHEN $5 THEN '2025-01-21T10:00:00Z'::timestamptz END, CASE WHEN $5 THEN 'PARTIALLY_REFUNDED' WHEN $4 THEN 'COMPLETED' ELSE 'PENDING' END) RETURNING id`,
			userID, fixture.bonus, "gift-test-"+fixture.trade, fixture.complete, fixture.refund).Scan(&id)
		require.NoError(t, err)
		if fixture.legacy > 0 {
			_, err = db.Exec(`INSERT INTO custom_recharge_promotion_orders (payment_order_id, user_id, mode, payment_amount, pay_amount, base_credit, bonus_credit, final_credit)
VALUES ($1, $2, 'percentage', 100, 100, 120 - $3::numeric, $3, 120)`, id, userID, fixture.legacy)
			require.NoError(t, err)
		}
		if fixture.audit != "" {
			_, err = db.Exec(`INSERT INTO payment_audit_logs(order_id, action, detail) VALUES ($1, 'REFUND_SUCCESS', $2)`, strconv.FormatInt(id, 10), fixture.audit)
			require.NoError(t, err)
		}
	}
}
