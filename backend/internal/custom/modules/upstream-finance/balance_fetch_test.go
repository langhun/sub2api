package upstreamfinance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFinanceBalanceSourcesAndUnits(t *testing.T) {
	for _, tc := range []struct {
		body, field, unit string
		want              any
	}{
		{`{"mode":"quota_limited","quota":{"remaining":0,"unit":"USD"}}`, "key_quota", "USD", float64(0)},
		{`{"mode":"unrestricted","remaining":-1,"subscription":{}}`, "subscription_unlimited", "USD", true},
		{`{"mode":"unrestricted","remaining":7,"subscription":{},"unit":"CNY"}`, "subscription_remaining", "CNY", float64(7)},
		{`{"type":"wallet","remaining":"0","unit":"CNY"}`, "amount", "CNY", float64(0)},
	} {
		got, err := parseSub2APIBalance([]byte(tc.body))
		data, _ := json.Marshal(balanceResponseFromResult(1, "sub2api", got))
		var fields map[string]any
		if err != nil || json.Unmarshal(data, &fields) != nil || fields[tc.field] != tc.want || fields["display_type"] != tc.unit || (tc.field != "amount" && fields["amount"] != nil) {
			t.Errorf("unexpected scope for %s: %s", tc.body, data)
		}
	}
	for _, body := range []string{
		`{"mode":"unrestricted","remaining":42}`,
		`{"mode":"wallet","balance":9,"error":{"message":"secret"}}`,
		`{"mode":"wallet","balance":9,"isValid":false}`,
		`{"mode":"wallet","balance":9,"unit":"OTHER"}`,
		`{"mode":"wallet","balance":9,"success":false}`,
	} {
		if got, _ := parseSub2APIBalance([]byte(body)); got.Status != balanceStatusFailed {
			t.Errorf("accepted %s", body)
		}
	}
}

func TestFinanceDiscoveryFailures(t *testing.T) {
	for _, tc := range []struct {
		code           int
		status, reason string
	}{
		{401, "failed", "access_denied"}, {403, "failed", "access_denied"},
		{429, "failed", "rate_limited"}, {404, "unavailable", "endpoint_unavailable"},
		{500, "failed", "http_error"}, {200, "failed", "invalid_response"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set("Retry-After", "120")
				w.WriteHeader(tc.code)
				fmt.Fprint(w, `{"error":"secret","code":true,"data":{"object":"token_usage","total_available":9}}`)
			}))
			defer server.Close()
			m := NewModule(financeAccounts{server.URL}, localFinancePolicy)
			got, err := m.lookup(context.Background(), 1, false)
			body, _ := json.Marshal(got)
			if err != nil || got.Status != tc.status || got.Reason != tc.reason || got.Amount != nil || strings.Contains(string(body), "secret") {
				t.Fatalf("failure was misreported: %s, %v", body, err)
			}
			if tc.code == 429 && (calls.Load() != 1 || got.retryAfter != 120*time.Second) {
				t.Fatalf("continued probing after 429: %d calls, %v", calls.Load(), got.retryAfter)
			}
		})
	}
}

func TestFinanceKnownProtocolPreservesReadTimeAndRetryAfter(t *testing.T) {
	var discovery, usage atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/usage" {
			discovery.Add(1)
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		if q.Get("days") != "1" || q.Get("start_date") == "" || q.Get("start_date") != q.Get("end_date") {
			t.Errorf("unexpected statistics window %v", q)
		}
		if usage.Add(1) == 1 {
			fmt.Fprint(w, `{"mode":"unrestricted","balance":0}`)
			return
		}
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	m := NewModule(financeAccounts{server.URL}, localFinancePolicy)
	first, _ := m.lookup(context.Background(), 1, false)
	got, _ := m.lookup(context.Background(), 1, true)
	if !got.RefreshFailed || got.Reason != "rate_limited" || got.Amount == nil || *got.Amount != 0 || !got.UpdatedAt.Equal(first.UpdatedAt) || discovery.Load() != 1 {
		t.Fatalf("refresh lost last good snapshot: %#v, discovery calls %d", got, discovery.Load())
	}
	entry := cachedBalance{value: got, manual: true}
	if !entry.reusable(got.CheckedAt.Add(time.Minute), true) || entry.reusable(got.CheckedAt.Add(121*time.Second), true) {
		t.Fatal("unexpected retry window")
	}
}
