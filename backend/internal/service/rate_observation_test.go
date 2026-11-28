package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRateObservationEvaluatorIsSharedBySchedulerAndProfitPreview(t *testing.T) {
	var evaluated []int64
	restore := RegisterRateObservationEvaluator(func(account *Account, _ time.Time) RateObservation {
		evaluated = append(evaluated, account.ID)
		return RateObservation{
			Rate:      0.4,
			Available: true,
			Source:    "external",
			Warnings:  []string{"observation_warning"},
		}
	})
	defer restore()

	rate := 0.8
	account := &Account{
		ID:             17,
		Name:           "observed",
		Platform:       PlatformOpenAI,
		Type:           AccountTypeAPIKey,
		RateMultiplier: &rate,
		Extra:          map[string]any{UpstreamBillingRateSyncEnabledExtraKey: true},
	}

	gotRate, ok := openAISchedulingRate(account, time.Now(), nil)
	require.True(t, ok)
	require.Equal(t, 0.4, gotRate)

	report := PreviewProfitAdmission([]ProfitPreviewGroupInput{{
		Group:    profitControlTestGroup(99, 0, 0),
		Accounts: []*Account{account},
	}}, time.Now())[0]
	require.Equal(t, "external", report.Verdicts[0].RateSource)
	require.Equal(t, []string{"observation_warning"}, report.Verdicts[0].Warnings)
	require.Equal(t, []int64{17, 17}, evaluated, "both consumers must call the registered evaluator")
}

func TestEvaluateRateObservationWithoutEvaluatorIsUnavailable(t *testing.T) {
	restore := RegisterRateObservationEvaluator(nil)
	defer restore()

	observation := EvaluateRateObservation(&Account{ID: 1}, time.Now())
	require.Equal(t, RateObservation{}, observation)
}
