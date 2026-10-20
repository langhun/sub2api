package service

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type openAIQuotaCooldownRepo struct {
	AccountRepository
	until   time.Time
	reason  string
	err     error
	account *Account
}

func (r *openAIQuotaCooldownRepo) GetByID(ctx context.Context, _ int64) (*Account, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if r.account == nil {
		return nil, ErrNoAvailableAccounts
	}
	account := *r.account
	if r.account.Credentials != nil {
		account.Credentials = make(map[string]any, len(r.account.Credentials))
		for key, value := range r.account.Credentials {
			account.Credentials[key] = value
		}
	}
	return &account, nil
}

func (r *openAIQuotaCooldownRepo) SetTempUnschedulable(ctx context.Context, _ int64, until time.Time, reason string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.until, r.reason = until, reason
	return r.err
}

func TestOpenAIPoolQuotaExhaustionCoolsAccountBeforeNextRequest(t *testing.T) {
	for _, status := range []int{http.StatusPaymentRequired, http.StatusForbidden, http.StatusTooManyRequests} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			repo := &openAIQuotaCooldownRepo{}
			svc := &OpenAIGatewayService{accountRepo: repo}
			account := &Account{
				ID: 204546, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
				Status: StatusActive, Schedulable: true,
				Credentials: map[string]any{"pool_mode": true},
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			before := time.Now()
			disabled := svc.handleOpenAIAccountUpstreamError(ctx, account, status, nil,
				[]byte(`{"error":{"code":"insufficient_quota","message":"用户额度不足"}}`), "gpt-5.5")

			require.True(t, disabled, "deterministic quota failure must release the account")
			require.True(t, repo.until.After(before), "pool mode must not skip persisted quota cooldown")
			require.True(t, repo.until.Before(before.Add(11*time.Minute)), "quota cooldown must be finite")
			require.Contains(t, repo.reason, "openai_upstream_quota_exhausted")
			require.True(t, svc.isOpenAIAccountRuntimeBlocked(account))
			require.True(t, svc.isOpenAIAccountRequestRuntimeBlocked(account, "gpt-5.5"), "a stale snapshot must not discard a newly observed quota failure")
			require.True(t, svc.isOpenAIAccountRequestRuntimeBlocked(account, "gpt-5.6-sol"), "site balance applies to all models")
			freshAccount := *account
			freshAccount.TempUnschedulableUntil = &repo.until
			require.False(t, freshAccount.IsSchedulable(), "subsequent requests must skip the persisted account")
		})
	}
}

func TestOpenAIPoolQuotaCooldownWriteFailureStillReleasesAccount(t *testing.T) {
	svc := &OpenAIGatewayService{accountRepo: &openAIQuotaCooldownRepo{err: errors.New("database unavailable")}}
	account := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"pool_mode": true}}
	require.True(t, svc.handleOpenAIAccountUpstreamError(context.Background(), account, http.StatusForbidden, nil,
		[]byte(`{"error":{"code":"insufficient_quota","message":"insufficient balance"}}`), "gpt-5.5"))
	require.True(t, svc.isOpenAIAccountRuntimeBlocked(account))
	require.True(t, svc.isOpenAIAccountRequestRuntimeBlocked(account, "gpt-5.5"))
	svc.ClearAccountSchedulingBlock(account.ID)
	require.False(t, svc.isOpenAIAccountRequestRuntimeBlocked(account, "gpt-5.5"), "an explicit administrator reset must release the local block")
}

func TestOpenAIQuotaCooldownSurvivesOverlappingLongerRuntimeBlock(t *testing.T) {
	for _, quotaFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "quota_after_rate_limit", true: "quota_before_rate_limit"}[quotaFirst], func(t *testing.T) {
			svc := &OpenAIGatewayService{accountRepo: &openAIQuotaCooldownRepo{err: errors.New("database unavailable")}}
			account := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
			quotaFailure := func() {
				require.True(t, svc.handleOpenAIAccountUpstreamError(context.Background(), account, http.StatusForbidden, nil,
					[]byte(`{"error":{"code":"insufficient_quota","message":"insufficient balance"}}`), "gpt-5.5"))
			}
			longDeadline := time.Now().Add(time.Hour)
			if quotaFirst {
				quotaFailure()
			}
			svc.BlockAccountScheduling(account, longDeadline, "429")
			if !quotaFirst {
				quotaFailure()
			}
			require.True(t, svc.isOpenAIAccountRequestRuntimeBlocked(account, "gpt-5.5"), "a longer overlapping rate limit must not erase local quota protection against a stale snapshot")
			require.True(t, svc.isOpenAIAccountRequestRuntimeBlocked(account, "gpt-5.6-sol"))
			require.Equal(t, longDeadline, svc.peekOpenAIAccountRuntimeBlock(account).until, "installing quota protection must not shorten another runtime block")
			svc.openaiAccountQuotaBlockUntil.Store(account.ID, time.Now().Add(-time.Second))
			require.False(t, svc.isOpenAIAccountRequestRuntimeBlocked(account, "gpt-5.5"), "a longer unrelated runtime block must not extend expired local quota protection when persistence is empty")
		})
	}
}

func TestOpenAIPoolQuotaCooldownDoesNotPenalizeOrdinaryRateLimitOrPolicy(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{
		{http.StatusTooManyRequests, `{"error":{"code":"rate_limit_exceeded","message":"rate limit exceeded"}}`},
		{http.StatusForbidden, `{"error":{"code":"content_policy","message":"content not allowed"}}`},
	} {
		repo := &openAIQuotaCooldownRepo{}
		svc := &OpenAIGatewayService{accountRepo: repo}
		account := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"pool_mode": true}}
		require.False(t, svc.handleOpenAIAccountUpstreamError(context.Background(), account, tc.status, nil, []byte(tc.body), "gpt-5.5"))
		require.True(t, repo.until.IsZero())
		require.False(t, svc.isOpenAIAccountRuntimeBlocked(account))
	}
}

func TestOpenAIQuotaCooldownHonorsCustomErrorCodeSelection(t *testing.T) {
	repo := &openAIQuotaCooldownRepo{}
	svc := &OpenAIGatewayService{accountRepo: repo}
	account := &Account{
		ID:       43,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"custom_error_codes_enabled": true,
			"custom_error_codes":         []any{float64(http.StatusUnauthorized)},
		},
	}

	disabled := svc.handleOpenAIAccountUpstreamError(context.Background(), account, http.StatusTooManyRequests, nil,
		[]byte(`{"error":{"code":"insufficient_quota","message":"insufficient balance"}}`), "gpt-5.5")

	require.False(t, disabled, "an unselected status code must remain governed by the custom error-code policy")
	require.True(t, repo.until.IsZero(), "unselected quota failures must not persist account cooldown")
	require.False(t, svc.isOpenAIAccountRuntimeBlocked(account))
}

func TestRecheckAccountSchedulableLatestRejectsGrokModelScopedCooldowns(t *testing.T) {
	for _, tc := range []struct {
		name  string
		block func(*Account, string, time.Time)
	}{
		{
			name: "model quota",
			block: func(account *Account, model string, until time.Time) {
				markGrokModelQuotaBlock(account.ID, model, until)
			},
		},
		{
			name: "team model rate limit",
			block: func(account *Account, model string, until time.Time) {
				markGrokTeamModelRateLimit(account, model, until)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := &Account{
				ID:          time.Now().UnixNano()%1_000_000 + 40_000,
				Platform:    PlatformGrok,
				Type:        AccountTypeOAuth,
				Status:      StatusActive,
				Schedulable: true,
				Credentials: map[string]any{
					"team_id":       "team-recheck-" + tc.name,
					"model_mapping": map[string]any{"gpt-5": "grok-4.5"},
				},
			}
			tc.block(account, "grok-4.5", time.Now().Add(time.Hour))
			repo := &openAIQuotaCooldownRepo{account: account}
			svc := &OpenAIGatewayService{accountRepo: repo}

			_, schedulable, err := svc.RecheckAccountSchedulableLatest(context.Background(), account, "gpt-5")

			require.NoError(t, err)
			require.False(t, schedulable, "post-WaitPlan checks must honor the canonical model cooldown")
			_, siblingSchedulable, err := svc.RecheckAccountSchedulableLatest(context.Background(), account, "gpt-4o")
			require.NoError(t, err)
			require.True(t, siblingSchedulable, "a model-scoped cooldown must not block an unrelated model")
		})
	}
}

func TestRecheckAccountSchedulableLatestRevalidatesGroupPlatformAndCapability(t *testing.T) {
	groupID := int64(88)
	selected := &Account{ID: 44, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true, GroupIDs: []int64{groupID}}
	contract := OpenAIAccountRecheckOptions{GroupID: &groupID, Platform: PlatformOpenAI, RequiredCapability: OpenAIEndpointCapabilityChatCompletions}
	for _, tc := range []struct {
		name   string
		mutate func(*Account)
	}{
		{name: "group removed", mutate: func(a *Account) { a.GroupIDs = nil }},
		{name: "platform changed", mutate: func(a *Account) { a.Platform = PlatformGrok }},
		{name: "capability removed", mutate: func(a *Account) { a.Credentials = map[string]any{"openai_capabilities": []any{"embeddings"}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			latest := *selected
			tc.mutate(&latest)
			svc := &OpenAIGatewayService{accountRepo: &openAIQuotaCooldownRepo{account: &latest}}
			_, schedulable, err := svc.RecheckAccountSchedulableLatest(context.Background(), selected, "gpt-5", contract)
			require.NoError(t, err)
			require.False(t, schedulable)
		})
	}
}

func TestIsOpenAIAccountQuotaExhaustedError(t *testing.T) {
	tests := []struct {
		name   string
		status int
		msg    string
		body   string
		want   bool
	}{
		{name: "chinese balance message", status: http.StatusForbidden, msg: "用户额度不足, 剩余额度: ¥-0.000868", want: true},
		{name: "structured insufficient quota", status: http.StatusForbidden, body: `{"error":{"code":"insufficient_quota","message":"quota exceeded"}}`, want: true},
		{name: "plain payment required", status: http.StatusPaymentRequired, msg: "payment required: insufficient balance", want: true},
		{name: "temporary forbidden", status: http.StatusForbidden, msg: "forbidden content policy", want: false},
		{name: "temporary rate limit", status: http.StatusTooManyRequests, msg: "rate limit exceeded", want: false},
		{name: "structured rate limit overrides ambiguous quota wording", status: http.StatusTooManyRequests, msg: "quota exhausted", body: `{"error":{"code":"rate_limit_exceeded","type":"rate_limit_error"}}`, want: false},
		{name: "usage window is not exhausted balance", status: http.StatusTooManyRequests, body: `{"error":{"type":"usage_limit_reached","message":"usage limit reached","resets_in_seconds":3600}}`, want: false},
		{name: "OpenCode Go window is not exhausted balance", status: http.StatusTooManyRequests, body: `{"error":{"type":"GoUsageLimitError","message":"5-hour usage limit reached. Resets in 4hr 59min."}}`, want: false},
		{name: "explicit billing code overrides generic error type", status: http.StatusTooManyRequests, body: `{"error":{"code":"insufficient_quota","type":"rate_limit_error","message":"quota exhausted"}}`, want: true},
		{name: "payment required balance with generic rate wrapper", status: http.StatusPaymentRequired, body: `{"error":{"type":"rate_limit_error","message":"insufficient balance"}}`, want: true},
		{name: "forbidden balance with generic rate wrapper", status: http.StatusForbidden, body: `{"error":{"type":"rate_limit_error","message":"用户余额不足"}}`, want: true},
		{name: "rate limited balance with generic rate wrapper", status: http.StatusTooManyRequests, body: `{"error":{"type":"rate_limit_error","message":"insufficient balance"}}`, want: true},
		{name: "positive remaining balance", status: http.StatusForbidden, msg: "账户余额: ¥10, 剩余额度: ¥8", want: false},
		{name: "unrelated server error", status: http.StatusServiceUnavailable, msg: "upstream unavailable", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, isOpenAIAccountQuotaExhaustedError(tt.status, tt.msg, []byte(tt.body)))
		})
	}
}

func TestNewOpenAIUpstreamFailoverErrorQuotaSkipsSameAccountRetry(t *testing.T) {
	err := newOpenAIUpstreamFailoverError(
		http.StatusForbidden,
		nil,
		[]byte(`{"error":{"code":"insufficient_quota","message":"用户额度不足"}}`),
		"用户额度不足",
		true,
	)
	require.False(t, err.RetryableOnSameAccount)
	require.Equal(t, GatewayFailureScopeAccount, err.Scope)
	require.Equal(t, NextAccountRetry, err.NextAccountAction)
	require.True(t, err.ShouldClearStickyAccountBinding())
}

func TestUpstreamFailoverErrorStickyBindingDisposition(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  *UpstreamFailoverError
		want bool
	}{
		{name: "account failure", err: &UpstreamFailoverError{Scope: GatewayFailureScopeAccount, NextAccountAction: NextAccountRetry}, want: true},
		{name: "legacy retry account failure", err: &UpstreamFailoverError{NextAccountAction: NextAccountLegacyRetry}, want: true},
		{name: "request failure", err: &UpstreamFailoverError{Scope: GatewayFailureScopeRequest, NextAccountAction: NextAccountRetry}},
		{name: "provider failure", err: &UpstreamFailoverError{Scope: GatewayFailureScopeProvider, NextAccountAction: NextAccountRetry}},
		{name: "routing sentinel", err: &UpstreamFailoverError{Reason: SmartRoutingAccountUnavailableReason, NextAccountAction: NextAccountRetry}},
		{name: "do not retry", err: &UpstreamFailoverError{Scope: GatewayFailureScopeAccount, NextAccountAction: NextAccountStop}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.err.ShouldClearStickyAccountBinding())
		})
	}
}

func TestNewOpenAIAccountFailoverErrorPoolModeCapsTransientSameAccountRetry(t *testing.T) {
	account := &Account{
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"pool_mode": true,
		},
	}
	err := newOpenAIUpstreamFailoverError(
		http.StatusServiceUnavailable,
		nil,
		[]byte(`{"error":{"message":"upstream unavailable"}}`),
		"upstream unavailable",
		true,
	)
	// The account-specific wrapper applies the one-retry pool-site cap.
	err = (&OpenAIGatewayService{}).newOpenAIAccountFailoverErrorWithClassificationHeaders(
		account,
		http.StatusServiceUnavailable,
		nil,
		nil,
		[]byte(`{"error":{"message":"upstream unavailable"}}`),
		"upstream unavailable",
		false,
		err.RetryableOnSameAccount,
	)
	require.Equal(t, 1, err.SameAccountRetryMax)
}
