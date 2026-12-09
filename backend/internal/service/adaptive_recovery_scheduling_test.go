package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	accountranking "github.com/Wei-Shaw/sub2api/internal/custom/modules/account-ranking"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/stretchr/testify/require"
)

type adaptiveRecoverySessionCache struct {
	SessionLimitCache
	sessions map[int64]string
}

type adaptiveRecoverySchedulingRepo struct{ stubOpenAIAccountRepo }

func (r adaptiveRecoverySchedulingRepo) ListSchedulableByGroupIDAndPlatforms(_ context.Context, _ int64, _ []string) ([]Account, error) {
	return r.accounts, nil
}

func (c *adaptiveRecoverySessionCache) RegisterSession(_ context.Context, accountID int64, session string, maxSessions int, _ time.Duration) (bool, error) {
	if active := c.sessions[accountID]; active != "" && active != session && maxSessions == 1 {
		return false, nil
	}
	c.sessions[accountID] = session
	return true, nil
}

func TestAdaptiveGatewayBusyRecoveryDoesNotConsumeSessionQuota(t *testing.T) {
	const busyID, healthyID = 58475, 58476
	const session = "recovery-request"
	const model = "claude-sonnet-4-20250514"
	busy := Account{
		ID: busyID, Platform: PlatformAnthropic, Type: AccountTypeOAuth,
		Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 1,
		Extra: map[string]any{"max_sessions": 1},
	}
	healthy := Account{
		ID: healthyID, Platform: PlatformAnthropic, Type: AccountTypeAPIKey,
		Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 2,
	}
	for _, tc := range []struct {
		name         string
		modelRouting bool
	}{
		{name: "pool"},
		{name: "model routing", modelRouting: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groupID := int64(adaptiveAccountRankingNonce.Add(1))
			group := &Group{
				ID: groupID, Platform: PlatformAnthropic, Status: StatusActive, Hydrated: true,
				ModelRoutingEnabled: tc.modelRouting,
				ModelRouting:        map[string][]int64{model: {busyID}},
			}
			sessions := &adaptiveRecoverySessionCache{sessions: make(map[int64]string)}
			var acquiredIDs []int64
			svc := &GatewayService{
				accountRepo: adaptiveRecoverySchedulingRepo{stubOpenAIAccountRepo{accounts: []Account{busy, healthy}}},
				concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{
					acquireResults: map[int64]bool{busyID: false},
					acquiredIDs:    &acquiredIDs,
				}),
				sessionLimitCache: sessions,
				cfg: &config.Config{Gateway: config.GatewayConfig{Scheduling: config.GatewaySchedulingConfig{
					LoadBatchEnabled:         true,
					StickySessionWaitTimeout: time.Second, StickySessionMaxWaiting: 10,
					FallbackWaitTimeout: time.Second, FallbackMaxWaiting: 10,
				}}},
			}
			ctx := context.WithValue(t.Context(), ctxkey.Group, group)
			rankedCtx := WithAdaptiveAccountRanking(ctx, groupID, model, "/v1/messages", false)
			ranking := adaptiveAccountRankingFromContext(rankedCtx)
			before := time.Now().Add(-16 * time.Second)
			failed, admitted := adaptiveAccountRanking.Begin(ranking.scope, busyID, ranking.id, before)
			require.True(t, admitted)
			adaptiveAccountRanking.Finish(failed, accountranking.UpstreamFailed, 0, before)

			selection, err := svc.SelectAccountWithLoadAwareness(rankedCtx, &groupID, session, model, nil, "", 0)
			require.NoError(t, err)
			require.EqualValues(t, healthyID, selection.Account.ID)
			require.True(t, selection.Acquired)
			require.Equal(t, []int64{busyID, healthyID}, acquiredIDs)
			defer selection.ReleaseFunc()

			selection, err = svc.SelectAccountWithLoadAwareness(ctx, &groupID, "regular-request", model, map[int64]struct{}{healthyID: {}}, "", 0)
			require.NoError(t, err, "unused recovery candidate must not consume the only session slot")
			require.EqualValues(t, busyID, selection.WaitPlan.AccountID)
			require.Equal(t, "regular-request", sessions.sessions[busyID])
		})
	}
}
