package upstreamfinance

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func retryDelay(resp *http.Response) time.Duration {
	if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable {
		return 0
	}
	raw := strings.TrimSpace(resp.Header.Get("Retry-After"))
	if seconds, err := strconv.ParseUint(raw, 10, 64); err == nil {
		return time.Duration(min(seconds, 3600)) * time.Second
	}
	if until, err := http.ParseTime(raw); err == nil {
		return min(time.Until(until), time.Hour)
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return time.Minute
	}
	return 0
}

func requestFailure(status int, err error) string {
	switch {
	case err != nil:
		return "request_failed"
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return "access_denied"
	case status == http.StatusTooManyRequests:
		return "rate_limited"
	case status == http.StatusNotFound || status == http.StatusMethodNotAllowed:
		return "endpoint_unavailable"
	case status < 200 || status >= 300:
		return "http_error"
	}
	return ""
}

func balanceFailure(reason string, delay time.Duration) BalanceResponse {
	status := balanceStatusFailed
	if reason == "endpoint_unavailable" {
		status = balanceStatusUnavailable
	}
	result := localBalance(nil, status, "unknown", "upstream balance lookup failed")
	result.Reason, result.retryAfter = reason, delay
	return result
}

func (m *Module) fetch(ctx context.Context, target balanceTarget, previous BalanceResponse) BalanceResponse {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	root, account := target.base, target.account
	headers := map[string]string{"Authorization": "Bearer " + target.apiKey, "Accept": "application/json"}
	// Use the proven protocol on refresh. Re-discover after a schema change.
	if previous.Source != "" && previous.Reason != "invalid_response" && previous.Reason != "endpoint_unavailable" {
		switch previous.Upstream {
		case "sub2api":
			return m.fetchSub2API(ctx, root, headers, account)
		case "newapi":
			return m.fetchNewAPI(ctx, root, headers, account)
		}
	}
	first := m.fetchNewAPI(ctx, root, headers, account)
	if first.Upstream == "newapi" || first.Reason == "rate_limited" || first.retryAfter > 0 {
		return first
	}
	// A reverse proxy may deny the New API route even for a valid Sub2API key.
	second := m.fetchSub2API(ctx, root, headers, account)
	if second.Source != "" || second.Reason == "rate_limited" || second.Reason == "access_denied" || second.retryAfter > 0 {
		return second
	}
	if first.Reason == "access_denied" || second.Reason == "endpoint_unavailable" {
		return first
	}
	return second
}

func (m *Module) fetchSub2API(ctx context.Context, root string, headers map[string]string, account *service.Account) BalanceResponse {
	for _, path := range []string{"/v1/usage", "/usage"} {
		body, status, delay, err := m.requestWithLimit(ctx, root+path, headers, account, maxBodyBytes)
		if reason := requestFailure(status, err); reason != "" {
			if reason == "endpoint_unavailable" {
				continue
			}
			return balanceFailure(reason, delay)
		}
		parsed, err := parseSub2APIBalance(body)
		if err != nil || parsed.Status == balanceStatusFailed {
			return balanceFailure("invalid_response", 0)
		}
		return balanceResponseFromResult(account.ID, "sub2api", parsed)
	}
	return balanceFailure("endpoint_unavailable", 0)
}

func (m *Module) fetchNewAPI(ctx context.Context, root string, headers map[string]string, account *service.Account) BalanceResponse {
	body, status, delay, err := m.requestWithLimit(ctx, root+"/api/usage/token/", headers, account, maxBodyBytes)
	if reason := requestFailure(status, err); reason != "" {
		return balanceFailure(reason, delay)
	}
	if !isNewAPITokenUsage(body) {
		return balanceFailure("invalid_response", 0)
	}
	parsed, err := parseNewAPIBalance(body, m.newAPIStatus(ctx, root, account))
	if err != nil {
		return balanceFailure("invalid_response", 0)
	}
	return balanceResponseFromResult(account.ID, "newapi", parsed)
}
