package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestAdaptiveAccountFailureRequiresUpstreamAttribution(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"legacy upstream outage", &UpstreamFailoverError{StatusCode: 503}, true},
		{"legacy upstream credential rejected", &UpstreamFailoverError{StatusCode: 401}, true},
		{"known site-specific 400", &UpstreamFailoverError{StatusCode: 400, Scope: GatewayFailureScopeAccount}, true},
		{"unknown 400", &UpstreamFailoverError{StatusCode: 400}, false},
		{"invalid input", &UpstreamFailoverError{StatusCode: 400, Scope: GatewayFailureScopeRequest}, false},
		{"request budget", &UpstreamFailoverError{StatusCode: 503, Reason: SmartRoutingAttemptBudgetExceededReason}, false},
		{"shared rate limit", &UpstreamFailoverError{StatusCode: 429, Scope: GatewayFailureScopeProvider}, false},
		{"body exceeds upstream limit", &UpstreamFailoverError{StatusCode: 413, Scope: GatewayFailureScopeAccount, Reason: openAIRequestBodyTooLargeReason}, false},
		{"provider-wide overload", &UpstreamFailoverError{StatusCode: 503, Scope: GatewayFailureScopeProvider}, false},
		{"stale reused connection", &UpstreamFailoverError{StatusCode: 502, ConnectionResetBeforeOutput: true}, false},
		{"local cooldown", &UpstreamFailoverError{StatusCode: 503, Reason: AdaptiveAccountUnavailableReason}, false},
		{"client cancelled", context.Canceled, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isAdaptiveAccountFailure(tc.err); got != tc.want {
				t.Fatalf("attributed = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestAdaptiveFirstOutputBudgetSharesDeadlineAndReservesBackup(t *testing.T) {
	now := time.Unix(1000, 0)
	ctx := WithAdaptiveAccountRanking(context.Background(), 1, "model", "/v1/responses", true)
	a, err := BeginAdaptiveFirstOutputAttempt(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if got := adaptiveFirstOutputLimit(a, now, 60*time.Second); got != 40*time.Second {
		t.Fatalf("first upstream got %s, want 40s with 20s reserved", got)
	}
	if got := adaptiveFirstOutputLimit(a, now.Add(time.Second), 60*time.Second); got != 39*time.Second {
		t.Fatalf("header and stream guards reset the attempt timeout: %s", got)
	}

	b, err := BeginAdaptiveFirstOutputAttempt(ctx, now.Add(42*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if got := adaptiveFirstOutputLimit(b, now.Add(42*time.Second), 90*time.Second); got != 18*time.Second {
		t.Fatalf("backup changed the original total budget: %s", got)
	}
	if got := adaptiveFirstOutputLimit(b, now.Add(43*time.Second), 0); got != 17*time.Second {
		t.Fatalf("backup disabled the already active total budget: %s", got)
	}
	if _, err := BeginAdaptiveFirstOutputAttempt(ctx, now.Add(60*time.Second)); err == nil {
		t.Fatal("started another upstream after the shared deadline")
	}
}

func TestAdaptiveHeaderGuardCancelsSlowUpstreamButDoesNotCancelStreamingBody(t *testing.T) {
	timeout := errors.New("first output timeout")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://upstream.test", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = roundTripAdaptiveFirstOutput(req, time.Now(), 15*time.Millisecond, func() error { return timeout },
		func(req *http.Request) (*http.Response, error) {
			<-req.Context().Done()
			return nil, req.Context().Err()
		})
	if !errors.Is(err, timeout) {
		t.Fatalf("stalled headers returned %v", err)
	}

	var upstreamCtx context.Context
	resp, err := roundTripAdaptiveFirstOutput(req, time.Now(), 250*time.Millisecond, func() error { return timeout },
		func(req *http.Request) (*http.Response, error) {
			upstreamCtx = req.Context()
			return &http.Response{Body: io.NopCloser(strings.NewReader("stream"))}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	select {
	case <-upstreamCtx.Done():
		t.Fatalf("completed headers canceled the healthy upstream: %v", upstreamCtx.Err())
	case <-time.After(300 * time.Millisecond):
	}
	if got, err := io.ReadAll(resp.Body); err != nil || string(got) != "stream" {
		t.Fatalf("body could not continue after header budget: %q, %v", got, err)
	}
}
