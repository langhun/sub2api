package service

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	accountranking "github.com/Wei-Shaw/sub2api/internal/custom/modules/account-ranking"
)

type adaptiveAccountRankingKey struct{}
type adaptiveRecoveryAccountKey struct{}

type adaptiveAccountRankingRequest struct {
	scope        accountranking.Scope
	id           uint64
	bound        atomic.Int64
	firstOutput  adaptiveFirstOutputBudget
	trialOffered atomic.Bool
}

var (
	adaptiveAccountRanking      accountranking.Store
	adaptiveAccountRankingNonce atomic.Uint64
)

// WithAdaptiveAccountRanking scopes observations to the ingress group and
// public request. A group's model alias can map differently in another group.
func WithAdaptiveAccountRanking(ctx context.Context, groupID int64, model, endpoint string, stream bool) context.Context {
	model = strings.TrimSpace(model)
	if groupID <= 0 || model == "" || len(model) > 256 || endpoint == "" {
		return ctx
	}
	return context.WithValue(ctx, adaptiveAccountRankingKey{}, &adaptiveAccountRankingRequest{
		scope: accountranking.Scope{GroupID: groupID, Model: model, Endpoint: endpoint, Stream: stream},
		id:    adaptiveAccountRankingNonce.Add(1),
	})
}

func adaptiveAccountRankingFromContext(ctx context.Context) *adaptiveAccountRankingRequest {
	if state := SmartRoutingStateFromContext(ctx); state != nil && state.ContinuityLocked {
		return nil
	}
	if geminiCachedContentBoundFromContext(ctx) {
		return nil
	}
	req, _ := ctx.Value(adaptiveAccountRankingKey{}).(*adaptiveAccountRankingRequest)
	return req
}

func adaptiveRecoverySelectionContext(ctx context.Context, req *adaptiveAccountRankingRequest, excluded map[int64]struct{}, bound int64) (context.Context, int64) {
	if req == nil {
		return ctx, 0
	}
	req.bound.Store(bound)
	_, guardian := openAIGuardianParentAffinityFromContext(ctx)
	if bound != 0 || len(excluded) != 0 || SmartRoutingRetryAccountID(ctx) > 0 || guardian ||
		!req.trialOffered.CompareAndSwap(false, true) {
		return ctx, 0
	}
	id := adaptiveAccountRanking.RecoveryCandidate(req.scope, excluded, time.Now())
	if id == 0 {
		return ctx, 0
	}
	return context.WithValue(ctx, adaptiveRecoveryAccountKey{}, id), id
}

func acceptAdaptiveRecoverySelection(selection *AccountSelectionResult, id int64) bool {
	if selection == nil {
		return false
	}
	if selection.Account != nil && selection.Account.ID == id && selection.Acquired {
		return true
	}
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
	return false
}

func filterAdaptiveRecoveryAccounts(ctx context.Context, accounts []Account) []Account {
	id := adaptiveRecoveryAccountID(ctx)
	if id == 0 {
		return accounts
	}
	for i := range accounts {
		if accounts[i].ID == id && accounts[i].Platform != PlatformGemini {
			return accounts[i : i+1 : i+1]
		}
	}
	return nil
}

func adaptiveRecoveryAccountID(ctx context.Context) int64 {
	id, _ := ctx.Value(adaptiveRecoveryAccountKey{}).(int64)
	return id
}

// AdaptiveAccountUnavailableReason marks a local admission veto. Failover may
// try a different account without recording this as another upstream failure.
const AdaptiveAccountUnavailableReason GatewayFailureReason = "adaptive_account_unavailable"

type AdaptiveAccountAttempt struct {
	attempt accountranking.Attempt
	stream  bool
}

func BeginAdaptiveAccountAttempt(ctx context.Context, account *Account) (*AdaptiveAccountAttempt, error) {
	req := adaptiveAccountRankingFromContext(ctx)
	if req == nil || account == nil || account.ID <= 0 || account.Platform == PlatformGemini {
		return nil, nil
	}
	now := time.Now()
	if req.bound.Load() == account.ID {
		attempt := adaptiveAccountRanking.BeginBound(req.scope, account.ID, req.id, now)
		return &AdaptiveAccountAttempt{attempt: attempt, stream: req.scope.Stream}, nil
	}
	attempt, admitted := adaptiveAccountRanking.Begin(req.scope, account.ID, req.id, now)
	if !admitted {
		return nil, &UpstreamFailoverError{
			StatusCode: http.StatusServiceUnavailable,
			Scope:      GatewayFailureScopeRequest,
			Reason:     AdaptiveAccountUnavailableReason,
		}
	}
	return &AdaptiveAccountAttempt{attempt: attempt, stream: req.scope.Stream}, nil
}

func (a *AdaptiveAccountAttempt) Finish(ctx context.Context, firstTokenMs *int, err error, observed bool) {
	if a == nil {
		return
	}
	outcome := accountranking.Unobserved
	firstToken := time.Duration(0)
	if observed && ctx.Err() == nil {
		if err == nil {
			outcome = accountranking.Succeeded
			if a.stream && firstTokenMs != nil && *firstTokenMs >= 0 {
				firstToken = time.Duration(*firstTokenMs) * time.Millisecond
				if firstToken == 0 {
					firstToken = time.Nanosecond
				}
			}
		} else if isAdaptiveAccountFailure(err) {
			outcome = accountranking.UpstreamFailed
		}
	}
	adaptiveAccountRanking.Finish(a.attempt, outcome, firstToken, time.Now())
}

func isAdaptiveAccountFailure(err error) bool {
	var failure *UpstreamFailoverError
	if !errors.As(err, &failure) || !failure.ShouldRetryNextAccount() ||
		!failure.ShouldReportAccountScheduleFailure() || failure.RequestScopedTransient ||
		failure.ConnectionResetBeforeOutput || failure.BoundUpstreamPassthrough ||
		failure.Reason == openAIRequestBodyTooLargeReason ||
		failure.Scope == GatewayFailureScopeRequest || failure.Scope == GatewayFailureScopeProvider ||
		errors.Is(err, context.Canceled) {
		return false
	}
	if failure.Scope == GatewayFailureScopeAccount {
		return true
	}
	// Legacy failover literals omit Scope. The gateway chose the upstream
	// credential, so an upstream 401 is attributable. Leave ambiguous 4xx alone.
	return failure.Scope == "" && (failure.StatusCode == http.StatusUnauthorized ||
		failure.StatusCode == http.StatusRequestTimeout || failure.StatusCode >= 500)
}

// adaptiveAccountPriorityPasses applies score tiers before normal priority
// and load. An existing binding is exempt, but explicit retry exclusions win.
func adaptiveAccountPriorityPasses(req *adaptiveAccountRankingRequest, excluded map[int64]struct{}, bound int64) []map[int64]struct{} {
	if req == nil {
		return nil
	}
	req.bound.Store(bound)
	scores := adaptiveAccountRanking.Snapshot(req.scope, req.id, time.Now())
	var thresholds []int
	hard := excluded
	var cloned bool
	for id, score := range scores {
		if _, alreadyExcluded := excluded[id]; id == bound || alreadyExcluded {
			continue
		}
		if score > 0 {
			if !slices.Contains(thresholds, score) {
				thresholds = append(thresholds, score)
			}
			continue
		}
		if !cloned {
			hard = make(map[int64]struct{}, len(excluded)+len(scores))
			maps.Copy(hard, excluded)
			cloned = true
		}
		hard[id] = struct{}{}
	}
	if !cloned && len(thresholds) == 0 {
		return nil
	}
	slices.Sort(thresholds)
	passes := make([]map[int64]struct{}, 0, len(thresholds)+1)
	thresholds = append(thresholds, accountranking.NeutralScore)
	for i := len(thresholds) - 1; i > 0; i-- {
		pass := make(map[int64]struct{}, len(hard)+len(scores))
		maps.Copy(pass, hard)
		for id, score := range scores {
			if id != bound && score < thresholds[i] {
				pass[id] = struct{}{}
			}
		}
		passes = append(passes, pass)
	}
	return append(passes, hard)
}
