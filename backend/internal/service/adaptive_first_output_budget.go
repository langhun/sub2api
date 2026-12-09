package service

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
)

type adaptiveFirstOutputBudgetKey struct{}

type adaptiveFirstOutputBudget struct {
	mu       sync.Mutex
	deadline time.Time
}

type adaptiveFirstOutputAttempt struct {
	budget   *adaptiveFirstOutputBudget
	started  time.Time
	deadline time.Time
}

const adaptiveFirstOutputBudgetExceeded GatewayFailureReason = "first_output_budget_exhausted"

func adaptiveFirstOutputBudgetError() *UpstreamFailoverError {
	return &UpstreamFailoverError{
		StatusCode:               http.StatusGatewayTimeout,
		Scope:                    GatewayFailureScopeRequest,
		Reason:                   adaptiveFirstOutputBudgetExceeded,
		NextAccountAction:        NextAccountStop,
		ClientMessage:            "upstream first output time budget exhausted",
		ResponseBody:             []byte(`{"error":{"type":"first_output_timeout","message":"Upstream first output time budget exhausted"}}`),
		SafeToFailoverAfterWrite: true,
	}
}

// BeginAdaptiveFirstOutputAttempt carries the budget across account switches
// without putting a deadline on an already productive stream.
func BeginAdaptiveFirstOutputAttempt(ctx context.Context, now time.Time) (context.Context, error) {
	req := adaptiveAccountRankingFromContext(ctx)
	if req == nil || !req.scope.Stream {
		return ctx, nil
	}
	budget := &req.firstOutput
	budget.mu.Lock()
	defer budget.mu.Unlock()
	if !budget.deadline.IsZero() && !now.Before(budget.deadline) {
		return ctx, adaptiveFirstOutputBudgetError()
	}
	return context.WithValue(ctx, adaptiveFirstOutputBudgetKey{}, &adaptiveFirstOutputAttempt{budget: budget, started: now}), nil
}

func adaptiveFirstOutputLimit(ctx context.Context, start time.Time, configured time.Duration) time.Duration {
	a, _ := ctx.Value(adaptiveFirstOutputBudgetKey{}).(*adaptiveFirstOutputAttempt)
	if a == nil {
		return configured
	}
	a.budget.mu.Lock()
	defer a.budget.mu.Unlock()
	if a.deadline.IsZero() {
		if a.budget.deadline.IsZero() {
			if configured <= 0 {
				return configured
			}
			a.budget.deadline = a.started.Add(configured)
			a.deadline = a.started.Add(configured - configured/3)
		} else {
			a.deadline = a.budget.deadline
		}
	}
	remaining := a.deadline.Sub(start)
	switch {
	case remaining <= 0:
		return time.Nanosecond
	case configured <= 0 || remaining < configured:
		return remaining
	default:
		return configured
	}
}

func adaptiveFirstOutputBudgetExpired(ctx context.Context, now time.Time) bool {
	a, _ := ctx.Value(adaptiveFirstOutputBudgetKey{}).(*adaptiveFirstOutputAttempt)
	if a == nil {
		return false
	}
	a.budget.mu.Lock()
	defer a.budget.mu.Unlock()
	return !a.budget.deadline.IsZero() && !now.Before(a.budget.deadline)
}

// roundTripAdaptiveFirstOutput bounds waiting for headers without leaving a
// deadline on the underlying response body after the headers arrive.
func roundTripAdaptiveFirstOutput(req *http.Request, started time.Time, limit time.Duration,
	timeoutErr func() error, send func(*http.Request) (*http.Response, error),
) (*http.Response, error) {
	if limit <= 0 {
		return send(req)
	}
	deadline := started.Add(limit)
	if !time.Now().Before(deadline) {
		return nil, timeoutErr()
	}
	ctx, guard := newOpenAIFirstOutputHeaderGuard(req.Context(), func() {}, deadline)
	resp, err := send(req.WithContext(ctx))
	if guard.stopHeaderWait() || !time.Now().Before(deadline) {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		guard.close()
		return nil, timeoutErr()
	}
	if resp == nil || resp.Body == nil || err != nil {
		guard.close()
	} else {
		resp.Body = &openAIRequestContextReadCloser{ReadCloser: resp.Body, cleanup: guard.close}
	}
	return resp, err
}

func adaptiveStreamFirstOutputLimit(ctx context.Context, started time.Time, cfg *config.Config) time.Duration {
	if ctx.Value(adaptiveFirstOutputBudgetKey{}) == nil {
		return 0
	}
	return adaptiveFirstOutputLimit(ctx, started, streamFirstOutputTimeout(cfg))
}

func gatewayAdaptiveFirstOutputError(ctx context.Context, c *gin.Context, account *Account, phase string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !canReplayCompatibleStream(c) {
		return context.DeadlineExceeded
	}
	appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
		Platform: account.Platform, AccountID: account.ID, AccountName: account.Name,
		UpstreamStatusCode: http.StatusGatewayTimeout, Kind: "first_output_timeout",
		Message: "Upstream produced no semantic output before the deadline", Detail: "phase=" + phase,
	})
	if adaptiveFirstOutputBudgetExpired(ctx, time.Now()) {
		return adaptiveFirstOutputBudgetError()
	}
	return &UpstreamFailoverError{
		StatusCode:               http.StatusGatewayTimeout,
		Scope:                    GatewayFailureScopeAccount,
		NextAccountAction:        NextAccountRetry,
		ResponseBody:             []byte(`{"error":{"type":"first_output_timeout","message":"Upstream produced no output before the deadline"}}`),
		SafeToFailoverAfterWrite: true,
	}
}
