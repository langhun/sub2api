package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

type AdminGiftBalanceService interface {
	RechargeWithGift(context.Context, int64, string, string, decimal.Decimal, decimal.Decimal, string) (*User, error)
	ReverseRechargeGift(context.Context, int64, string, string, decimal.Decimal, string) error
	GetGiftStatistics(context.Context, GiftStatisticsFilter) ([]byte, error)
	GetUserGiftStatistics(context.Context, int64, GiftStatisticsFilter) ([]byte, error)
}

var _ AdminGiftBalanceService = (*adminServiceImpl)(nil)

var (
	maxAdminGiftAmount = decimal.RequireFromString("99999999999999999999.999999999999999999")
	errGiftAmount      = infraerrors.BadRequest("INVALID_GIFT_AMOUNT", "invalid recharge or gift amount")
	errGiftNotFound    = infraerrors.NotFound("GIFT_NOT_FOUND", "admin recharge gift not found")
	errGiftReversed    = infraerrors.Conflict("GIFT_REVERSAL_EXCEEDS_REMAINING", "amount exceeds the remaining gift")
	errGiftBalance     = infraerrors.Conflict("GIFT_INSUFFICIENT_BALANCE", "user balance is insufficient to recover the gift")
)

type adminGiftRecord struct {
	userID, originalID int64
	actor, key, notes  string
	principal, bonus   decimal.Decimal
}

func validAdminGiftAmount(amount decimal.Decimal) bool {
	return amount.Exponent() >= -18 && amount.Exponent() <= 19 &&
		!amount.IsNegative() && amount.LessThanOrEqual(maxAdminGiftAmount)
}

func (s *adminServiceImpl) RechargeWithGift(ctx context.Context, userID int64, actor, key string, principal, bonus decimal.Decimal, notes string) (*User, error) {
	if !principal.IsPositive() || !validAdminGiftAmount(principal) || !validAdminGiftAmount(bonus) {
		return nil, errGiftAmount
	}
	credited := principal.Add(bonus)
	if !validAdminGiftAmount(credited) {
		return nil, errGiftAmount
	}
	row := adminGiftRecord{userID: userID, actor: actor, key: key, notes: notes, principal: principal, bonus: bonus}
	user, fresh, err := s.applyAdminGift(ctx, row, credited)
	if err != nil {
		return nil, err
	}
	if fresh {
		s.tryAccrueAffiliateRebateForAdminRecharge(context.WithoutCancel(ctx), userID, "add", principal.InexactFloat64())
	}
	return user, nil
}

func (s *adminServiceImpl) ReverseRechargeGift(ctx context.Context, originalID int64, actor, key string, bonus decimal.Decimal, notes string) error {
	if !bonus.IsPositive() || !validAdminGiftAmount(bonus) {
		return errGiftAmount
	}
	row := adminGiftRecord{originalID: originalID, actor: actor, key: key, notes: notes, bonus: bonus}
	_, _, err := s.applyAdminGift(ctx, row, bonus.Neg())
	return err
}

func (s *adminServiceImpl) applyAdminGift(ctx context.Context, row adminGiftRecord, delta decimal.Decimal) (*User, bool, error) {
	if row.key == "" || row.actor == "" {
		return nil, false, ErrIdempotencyKeyRequired
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)
	client := tx.Client()
	var originalBonus decimal.Decimal
	if row.originalID != 0 {
		err = scanGiftRow(txCtx, client, `SELECT user_id, bonus FROM custom_admin_balance_grants
WHERE id = $1 AND original_id IS NULL AND bonus > 0 FOR NO KEY UPDATE`, []any{row.originalID}, &row.userID, &originalBonus)
		if err == sql.ErrNoRows {
			return nil, false, errGiftNotFound
		}
		if err != nil {
			return nil, false, err
		}
	}
	recordID, err := insertAdminGift(txCtx, client, row)
	if err != nil {
		return nil, false, err
	}
	if recordID != 0 {
		if row.originalID != 0 {
			var recovered decimal.Decimal
			err = scanGiftRow(txCtx, client, `SELECT COALESCE(SUM(bonus), 0) FROM custom_admin_balance_grants WHERE original_id = $1`, []any{row.originalID}, &recovered)
			if err != nil {
				return nil, false, err
			}
			if recovered.GreaterThan(originalBonus) {
				return nil, false, errGiftReversed
			}
		}
		result, err := client.ExecContext(txCtx, `UPDATE users SET balance = balance + $1::numeric, updated_at = now()
WHERE id = $2 AND deleted_at IS NULL AND balance + $1::numeric BETWEEN 0 AND $3::numeric`, delta.String(), row.userID, maxAdminGiftAmount.String())
		if err != nil {
			return nil, false, err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return nil, false, err
		}
		if changed == 0 {
			if _, err := s.userRepo.GetByID(txCtx, row.userID); err != nil {
				return nil, false, err
			}
			if delta.IsNegative() {
				return nil, false, errGiftBalance
			}
			return nil, false, errGiftAmount
		}
		if err := s.writeAdminGiftHistory(txCtx, client, row); err != nil {
			return nil, false, err
		}
	}
	user, err := s.userRepo.GetByID(txCtx, row.userID)
	if err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	if recordID != 0 {
		s.invalidateAdminBalanceCaches(ctx, row.userID)
	}
	return user, recordID != 0, nil
}

// The unique receipt survives the HTTP idempotency cache's retention window.
func insertAdminGift(ctx context.Context, client *dbent.Client, row adminGiftRecord) (int64, error) {
	args := []any{row.userID, row.actor, row.key, row.originalID, row.principal.String(), row.bonus.String(), row.notes}
	var id int64
	err := scanGiftRow(ctx, client, `INSERT INTO custom_admin_balance_grants (user_id, actor, request_key, original_id, principal, bonus, notes)
VALUES ($1, $2, $3, NULLIF($4, 0), $5, $6, $7)
ON CONFLICT (actor, request_key) DO NOTHING RETURNING id`, args, &id)
	if err != sql.ErrNoRows {
		return id, err
	}
	var identical bool
	err = scanGiftRow(ctx, client, `SELECT user_id = $1 AND COALESCE(original_id, 0) = $4 AND principal = $5 AND bonus = $6 AND notes = $7
FROM custom_admin_balance_grants WHERE actor = $2 AND request_key = $3`, args, &identical)
	if err == nil && !identical {
		return 0, ErrIdempotencyKeyConflict
	}
	return 0, err
}

func (s *adminServiceImpl) writeAdminGiftHistory(ctx context.Context, client *dbent.Client, row adminGiftRecord) error {
	bonus := row.bonus
	if row.originalID != 0 {
		bonus = bonus.Neg()
	}
	for _, entry := range []struct {
		kind   string
		amount decimal.Decimal
	}{{AdjustmentTypeAdminBalance, row.principal}, {AdjustmentTypeAdminBalanceGift, bonus}} {
		if entry.amount.IsZero() {
			continue
		}
		code, err := s.codeGeneratorOrDefault().GenerateCode(ctx, entry.kind)
		if err != nil {
			return fmt.Errorf("generate admin recharge history code: %w", err)
		}
		// Write the exact decimal value using the same transaction as the receipt.
		_, err = client.ExecContext(ctx, `INSERT INTO redeem_codes (code, type, value, status, used_by, used_at, notes, created_at)
VALUES ($1, $2, $3, $4, $5, now(), $6, now())`, code, entry.kind, entry.amount.String(), StatusUsed, row.userID, row.notes)
		if err != nil {
			return fmt.Errorf("write admin recharge history: %w", err)
		}
	}
	return nil
}

func (s *adminServiceImpl) invalidateAdminBalanceCaches(ctx context.Context, userID int64) {
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(context.WithoutCancel(ctx), userID)
	}
	if s.billingCacheService != nil {
		go func() {
			cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = s.billingCacheService.InvalidateUserBalance(cacheCtx, userID)
		}()
	}
}

func scanGiftRow(ctx context.Context, client *dbent.Client, query string, args []any, dest ...any) error {
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	return rows.Scan(dest...)
}
