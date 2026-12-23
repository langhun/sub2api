package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRechargeGiftRefundSplitUsesActualDeduction(t *testing.T) {
	for _, tt := range []struct {
		name             string
		deduction        float64
		principal, bonus string
	}{
		{"partial", 30, "25", "5"}, {"full", 120, "100", "20"}, {"no deduction", 0, "0", "0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			principal, bonus, ok := rechargeGiftRefundSplit(120, 20, tt.deduction)
			require.True(t, ok)
			require.Equal(t, tt.principal, principal.String())
			require.Equal(t, tt.bonus, bonus.String())
		})
	}
	_, _, ok := rechargeGiftRefundSplit(20, 30, 10)
	require.False(t, ok)
}
