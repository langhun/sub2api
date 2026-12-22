package service

import "github.com/shopspring/decimal"

// Split the balance actually deducted at confirmation, using the original
// order's credit mix. The gateway refund amount is in the payment currency.
func rechargeGiftRefundSplit(total, bonus, deducted float64) (decimal.Decimal, decimal.Decimal, bool) {
	if !finiteNonnegativeBalanceAmount(total) || !finiteNonnegativeBalanceAmount(bonus) ||
		!finiteNonnegativeBalanceAmount(deducted) || total <= 0 || bonus > total || deducted > total {
		return decimal.Zero, decimal.Zero, false
	}
	credit := decimal.NewFromFloat(total)
	gift := decimal.NewFromFloat(bonus)
	recovered := decimal.NewFromFloat(deducted)
	giftRecovered := decimal.Min(gift, recovered, recovered.Mul(gift).DivRound(credit, 18))
	return recovered.Sub(giftRecovered), giftRecovered, true
}
