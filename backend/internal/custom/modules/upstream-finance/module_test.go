package upstreamfinance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type financeAccounts struct{ base string }

var localFinancePolicy = config.URLAllowlistConfig{AllowInsecureHTTP: true, AllowPrivateHosts: true}

func (s financeAccounts) GetByID(_ context.Context, id int64) (*service.Account, error) {
	return &service.Account{ID: id, Type: service.AccountTypeAPIKey, Platform: service.PlatformOpenAI,
		Credentials: map[string]any{"base_url": s.base, "api_key": "sk-test-only"}}, nil
}

func (s financeAccounts) GetByIDs(ctx context.Context, ids []int64) ([]*service.Account, error) {
	accounts := make([]*service.Account, 0, len(ids))
	for _, id := range ids {
		account, err := s.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, nil
}

func TestFinanceBalanceSharedAcrossDuplicateKeysWithoutFetchingLogs(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/api/status" && r.Header.Get("Authorization") != "Bearer sk-test-only" {
			t.Error("missing bearer key")
		}
		if r.URL.RawQuery != "" {
			t.Error("key must not be in query")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/usage/token/":
			fmt.Fprint(w, `{"code":true,"data":{"object":"token_usage","total_available":9}}`)
		case "/api/status":
			fmt.Fprint(w, `{"success":true,"data":{"quota_per_unit":500000}}`)
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := NewModule(financeAccounts{server.URL}, localFinancePolicy)
	var wg sync.WaitGroup
	for id := int64(1); id <= 8; id++ {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			got, err := m.lookup(context.Background(), id, false)
			if err != nil {
				t.Error(err)
				return
			}
			if got.AccountID != id || got.Status != "unavailable" || got.KeyQuota == nil || *got.KeyQuota != 9 || got.Amount != nil {
				t.Errorf("bad response: %#v", got)
			}
			if got.Multiplier != nil || got.MultiplierStatus != "not_exposed" {
				t.Error("historical rate became current confirmed rate")
			}
		}(id)
	}
	wg.Wait()
	if calls.Load() != 2 {
		t.Fatalf("duplicate requests: %d", calls.Load())
	}
	if _, err := m.lookup(context.Background(), 1, true); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 4 {
		t.Fatalf("refresh did not fetch again: %d", calls.Load())
	}
}

func TestFinanceRateFailurePreservesWalletAndDoesNotLeakResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/usage/token/":
			fmt.Fprint(w, `{"code":true,"data":{"object":"token_usage","user_quota":{"total_available":1000000}}}`)
		case "/api/status":
			fmt.Fprint(w, `{"success":true,"data":{"quota_per_unit":500000,"quota_display_type":"USD"}}`)
		case "/api/log/token":
			w.WriteHeader(403)
			fmt.Fprint(w, "secret sk-credential")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := NewModule(financeAccounts{server.URL}, localFinancePolicy)
	got, err := m.lookup(context.Background(), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "ok" || got.Amount == nil || *got.Amount != 2 {
		t.Fatalf("balance broken: %#v", got)
	}
	rate := m.fetchNewAPIRate(context.Background(), server.URL, nil, nil)
	if rate.Status != "unavailable" || rate.Reason != "access_denied" {
		t.Fatalf("bad rate: %#v", rate)
	}
	if strings.Contains(fmt.Sprintf("%+v", rate), "secret") {
		t.Fatal("leaked response")
	}
}

func TestFinanceRateRouteDoesNotDependOnWalletEndpoint(t *testing.T) {
	var walletCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/log/token" {
			walletCalls.Add(1)
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if r.Header.Get("Authorization") != "Bearer sk-test-only" {
			t.Error("missing configured bearer key")
		}
		_, _ = fmt.Fprintf(w, `{"success":true,"data":[{"type":2,"created_at":%d,"other":"{\"group_ratio\":0.08}"}]}`, time.Now().Unix()-1)
	}))
	defer server.Close()
	m := NewModule(financeAccounts{server.URL}, localFinancePolicy)
	router := gin.New()
	m.RegisterRoutes(router.Group("/admin"))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/upstream-finance/accounts/1/rate?refresh=1", nil))
	var result struct{ Data RateObservation }
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusOK || recorder.Header().Get("Cache-Control") != "no-store" || result.Data.Status != "observed" || result.Data.Value == nil || *result.Data.Value != 0.08 || walletCalls.Load() != 0 {
		t.Fatalf("rate should read only the independent log endpoint: got %#v, wallet calls %d", result.Data, walletCalls.Load())
	}
}

func TestFinanceBalanceRefreshRespectsCooldown(t *testing.T) {
	for _, tc := range []struct {
		name, expectedStatus string
		status               int
		body                 string
		wantCalls            int32
	}{
		{"success", "ok", http.StatusOK, `{"mode":"unrestricted","balance":4}`, 2},
		{"rate limit", "failed", http.StatusTooManyRequests, "", 1},
		{"decode failure", "failed", http.StatusOK, "invalid payload", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/usage" {
					http.NotFound(w, r)
					return
				}
				calls.Add(1)
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			m := NewModule(financeAccounts{server.URL}, localFinancePolicy)
			for _, force := range []bool{false, true, true, false} {
				got, err := m.lookup(context.Background(), 1, force)
				if err != nil || got.Status != tc.expectedStatus {
					t.Errorf("force=%t: got %#v, err=%v", force, got, err)
				}
			}
			if got := calls.Load(); got != tc.wantCalls {
				t.Errorf("upstream requests = %d, want %d", got, tc.wantCalls)
			}
		})
	}
}

func TestFinanceBalanceCacheSeparatesChangedProxyURL(t *testing.T) {
	newProxy := func(balance int) (*httptest.Server, *service.Proxy) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/usage" {
				http.NotFound(w, r)
				return
			}
			_, _ = fmt.Fprintf(w, `{"mode":"unrestricted","balance":%d}`, balance)
		}))
		t.Cleanup(server.Close)
		parsed, err := url.Parse(server.URL)
		if err != nil {
			t.Fatal(err)
		}
		port, err := strconv.Atoi(parsed.Port())
		if err != nil {
			t.Fatal(err)
		}
		return server, &service.Proxy{ID: 42, Protocol: parsed.Scheme, Host: parsed.Hostname(), Port: port}
	}
	_, firstProxy := newProxy(10)
	_, secondProxy := newProxy(20)
	account := &service.Account{ID: 1, Type: service.AccountTypeAPIKey, ProxyID: &firstProxy.ID, Proxy: firstProxy,
		Credentials: map[string]any{"base_url": "http://upstream.invalid", "api_key": "sk-test-only"}}
	m := NewModule(nil, localFinancePolicy)
	for i, proxy := range []*service.Proxy{firstProxy, secondProxy} {
		account.Proxy = proxy
		got, err := m.lookupAccount(context.Background(), account, false)
		if err != nil || got.Amount == nil || *got.Amount != float64(10*(i+1)) {
			t.Fatalf("proxy #%d returned stale wallet: %#v, %v", i, got, err)
		}
	}
}

func TestNewAPIRateCacheAvoidsDuplicateFetch(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/log/token" {
			http.NotFound(w, r)
			return
		}
		calls.Add(1)
		_, _ = fmt.Fprintf(w, `{"success":true,"data":[{"type":2,"created_at":%d,"other":"{\"group_ratio\":0.08}"}]}`, time.Now().Unix()-1)
	}))
	defer server.Close()
	m := NewModule(financeAccounts{base: server.URL}, localFinancePolicy)
	account, _ := m.accounts.GetByID(context.Background(), 1)
	first := m.lookupRate(context.Background(), account, false)
	second := m.lookupRate(context.Background(), account, false)
	if first.Status != "observed" || second.Status != "observed" || calls.Load() != 1 {
		t.Fatalf("same credential should reuse one rate observation: first=%#v second=%#v calls=%d", first, second, calls.Load())
	}
}

func TestNewAPIRateRefreshBypassesCacheAndThrottlesConcurrentRefreshes(t *testing.T) {
	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/log/token" {
			http.NotFound(w, r)
			return
		}
		call := calls.Add(1)
		if call == 2 {
			close(started)
			<-release
		}
		rate := 0.08
		if call == 2 {
			rate = 0.12
		}
		_, _ = fmt.Fprintf(w, `{"success":true,"data":[{"type":2,"created_at":%d,"other":"{\"group_ratio\":%g}"}]}`, time.Now().Unix()-1, rate)
	}))
	defer server.Close()
	m := NewModule(financeAccounts{base: server.URL}, localFinancePolicy)
	account, _ := m.accounts.GetByID(context.Background(), 1)
	m.lookupRate(context.Background(), account, false)
	var wg sync.WaitGroup
	results := make(chan RateObservation, 8)
	for range 8 {
		wg.Add(1)
		go func() { defer wg.Done(); results <- m.lookupRate(context.Background(), account, true) }()
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("forced refresh did not reach upstream")
	}
	close(release)
	wg.Wait()
	close(results)
	if calls.Load() != 2 {
		t.Fatalf("concurrent forced refresh should be shared: calls=%d", calls.Load())
	}
	for got := range results {
		if got.Status != "observed" || got.Value == nil || *got.Value != 0.12 {
			t.Fatalf("every concurrent refresh should receive the refreshed observation, got %#v", got)
		}
	}
	// A second refresh in the throttle window returns the latest observation.
	m.lookupRate(context.Background(), account, true)
	if calls.Load() != 2 {
		t.Fatalf("refresh throttle should suppress immediate upstream call: calls=%d", calls.Load())
	}
}

func TestNewAPIRateCacheSeparatesChangedProxyURLWithSameID(t *testing.T) {
	var firstCalls, secondCalls atomic.Int32
	newProxy := func(calls *atomic.Int32, rate float64) (*httptest.Server, *service.Proxy) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			_, _ = fmt.Fprintf(w, `{"success":true,"data":[{"type":2,"created_at":%d,"other":"{\"group_ratio\":%g}"}]}`, time.Now().Unix()-1, rate)
		}))
		parsed, err := url.Parse(server.URL)
		if err != nil {
			server.Close()
			t.Fatal(err)
		}
		port, err := strconv.Atoi(parsed.Port())
		if err != nil {
			server.Close()
			t.Fatal(err)
		}
		return server, &service.Proxy{ID: 42, Protocol: parsed.Scheme, Host: parsed.Hostname(), Port: port}
	}
	firstServer, firstProxy := newProxy(&firstCalls, 0.08)
	defer firstServer.Close()
	secondServer, secondProxy := newProxy(&secondCalls, 0.12)
	defer secondServer.Close()
	proxyID := int64(42)
	account := &service.Account{ID: 1, Type: service.AccountTypeAPIKey, ProxyID: &proxyID, Proxy: firstProxy,
		Credentials: map[string]any{"base_url": "http://upstream.invalid", "api_key": "sk-same"}}
	module := NewModule(nil, localFinancePolicy)
	first := module.lookupRate(context.Background(), account, false)
	changedProxy := *account
	changedProxy.Proxy = secondProxy
	second := module.lookupRate(context.Background(), &changedProxy, false)
	if first.Status != "observed" || first.Value == nil || *first.Value != 0.08 || second.Status != "observed" || second.Value == nil || *second.Value != 0.12 || firstCalls.Load() != 1 || secondCalls.Load() != 1 {
		t.Fatalf("proxy URL changes must produce isolated observations even when proxy ID is stable: first=%#v second=%#v proxy_calls=(%d,%d)", first, second, firstCalls.Load(), secondCalls.Load())
	}
	module.mu.Lock()
	for key := range module.rateCache {
		if strings.Contains(key, firstProxy.URL()) || strings.Contains(key, secondProxy.URL()) {
			module.mu.Unlock()
			t.Fatal("proxy URL must be fingerprinted, not retained in cache key")
		}
	}
	module.mu.Unlock()
}

func TestNewAPIRateCredentialIsolationAndFailureCooldown(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") == "Bearer sk-fail" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = fmt.Fprint(w, "sk-fail must never be returned")
			return
		}
		_, _ = fmt.Fprintf(w, `{"success":true,"data":[{"type":2,"created_at":%d,"other":"{\"group_ratio\":0.08}"}]}`, time.Now().Unix()-1)
	}))
	defer server.Close()
	m := NewModule(financeAccounts{base: server.URL}, localFinancePolicy)
	account, _ := m.accounts.GetByID(context.Background(), 1)
	other := *account
	other.Credentials = map[string]any{"base_url": server.URL, "api_key": "sk-other"}
	first := m.lookupRate(context.Background(), account, false)
	second := m.lookupRate(context.Background(), &other, false)
	if first.Status != "observed" || second.Status != "observed" || calls.Load() != 2 {
		t.Fatalf("different credentials must not share observations: first=%#v second=%#v calls=%d", first, second, calls.Load())
	}
	proxyID := int64(42)
	proxied := *account
	proxied.ProxyID = &proxyID
	proxyObservation := m.lookupRate(context.Background(), &proxied, false)
	if proxyObservation.Status != "unavailable" || calls.Load() != 2 {
		t.Fatalf("different proxy must not reuse an observation from the direct route: %#v calls=%d", proxyObservation, calls.Load())
	}
	failing := *account
	failing.Credentials = map[string]any{"base_url": server.URL, "api_key": "sk-fail"}
	failed1 := m.lookupRate(context.Background(), &failing, false)
	failed2 := m.lookupRate(context.Background(), &failing, false)
	if failed1.Status != "unavailable" || failed2.Status != "unavailable" || failed1.Reason != "access_denied" || calls.Load() != 3 {
		t.Fatalf("failure cooldown should avoid an immediate retry: first=%#v second=%#v calls=%d", failed1, failed2, calls.Load())
	}
	forcedFailure := m.lookupRate(context.Background(), &failing, true)
	if forcedFailure.Status != "unavailable" || forcedFailure.Reason != "access_denied" || calls.Load() != 3 {
		t.Fatalf("forced refresh must honor the active failure cooldown: result=%#v calls=%d", forcedFailure, calls.Load())
	}
	if strings.Contains(fmt.Sprintf("%#v", failed1), "sk-fail") {
		t.Fatal("credential leaked in rate observation")
	}
	m.mu.Lock()
	var failedCacheKey string
	for key, entry := range m.rateCache {
		if strings.Contains(key, "sk-fail") || strings.Contains(fmt.Sprintf("%#v", entry.value), "sk-fail") {
			m.mu.Unlock()
			t.Fatal("API key must not be retained in cache key or value")
		}
		if entry.value.Reason == "access_denied" {
			failedCacheKey = key
		}
	}
	entry := m.rateCache[failedCacheKey]
	entry.expiresAt = time.Now().Add(-time.Second)
	m.rateCache[failedCacheKey] = entry
	m.mu.Unlock()
	m.lookupRate(context.Background(), &failing, false)
	if calls.Load() != 4 {
		t.Fatalf("expired failure cooldown should allow another upstream attempt: calls=%d", calls.Load())
	}
}

func TestNewAPIRateCacheEvictsOldEntriesWhenBoundIsReached(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `{"success":true,"data":[{"type":2,"created_at":%d,"other":"{\"group_ratio\":0.08}"}]}`, time.Now().Unix()-1)
	}))
	defer server.Close()
	m := NewModule(financeAccounts{base: server.URL}, localFinancePolicy)
	m.mu.Lock()
	for i := range 512 {
		key := fmt.Sprintf("seed-%03d", i)
		m.rateCache[key] = cachedRate{value: RateObservation{Status: "observed"}, storedAt: time.Unix(int64(i), 0), expiresAt: time.Now().Add(time.Hour)}
	}
	m.mu.Unlock()
	account, _ := m.accounts.GetByID(context.Background(), 1)
	m.lookupRate(context.Background(), account, false)
	m.mu.Lock()
	_, oldestRetained := m.rateCache["seed-000"]
	count := len(m.rateCache)
	m.mu.Unlock()
	if oldestRetained || count != 512 {
		t.Fatalf("cache should evict the oldest entry and remain bounded: oldest=%t count=%d", oldestRetained, count)
	}
}

func TestFinanceDoesNotFollowCredentialRedirect(t *testing.T) {
	var targetCalls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { targetCalls.Add(1) }))
	defer target.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	m := NewModule(financeAccounts{server.URL}, localFinancePolicy)
	_, _, err := m.request(context.Background(), server.URL, map[string]string{"Authorization": "Bearer sk-test-only"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if targetCalls.Load() != 0 {
		t.Fatal("followed redirect carrying credentials")
	}
}

func TestFinanceNormalThousandLogWindow(t *testing.T) {
	rows := make([]map[string]any, 1000)
	for i := range rows {
		rows[i] = map[string]any{"type": 2, "created_at": time.Now().Unix() - int64(i), "group": "default", "model_name": "gpt-5", "other": `{"group_ratio":0.08,"user_group_ratio":-1}`, "content": strings.Repeat("x", 400)}
	}
	body, err := json.Marshal(map[string]any{"success": true, "data": rows})
	if err != nil {
		t.Fatal(err)
	}
	if len(body) <= maxBodyBytes {
		t.Fatal("fixture must exceed the balance response limit")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(body) }))
	defer server.Close()
	got := NewModule(nil, localFinancePolicy).fetchNewAPIRate(context.Background(), server.URL, nil, nil)
	if got.Status != "observed" || got.Value == nil || *got.Value != 0.08 {
		t.Fatalf("normal log window rejected: %#v", got)
	}
}

func TestFinanceUnrecognizedHTTPFailureDoesNotClaimNewAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTooManyRequests) }))
	defer server.Close()
	got, _, err := NewModule(nil, localFinancePolicy).fetchNewAPI(context.Background(), server.URL, nil, &service.Account{ID: 1})
	if err != nil || got.Upstream != "unknown" || got.Status != "failed" {
		t.Fatalf("unverified provider: %#v, %v", got, err)
	}
}

func TestFinanceLogResponseRemainsBounded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", maxLogBodyBytes+1)))
	}))
	defer server.Close()
	got := NewModule(nil, localFinancePolicy).fetchNewAPIRate(context.Background(), server.URL, nil, nil)
	if got.Status != "unavailable" || got.Reason != "request_failed" || got.Value != nil {
		t.Fatalf("oversized logs must not be accepted: %#v", got)
	}
}

func TestFinanceBatchFindsSub2APIBehindBlockedNewAPIPath(t *testing.T) {
	var usageCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/usage/token/":
			w.WriteHeader(http.StatusForbidden)
		case "/v1/usage":
			usageCalls.Add(1)
			fmt.Fprint(w, `{"mode":"unrestricted","balance":12.5,"remaining":12.5,"unit":"USD"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	m := NewModule(financeAccounts{server.URL + "/v1/"}, localFinancePolicy)
	router := gin.New()
	m.RegisterRoutes(router.Group("/admin"))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/upstream-finance/balances?account_ids=3,7", nil))
	if recorder.Code != http.StatusOK || recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected response: %d, %s", recorder.Code, recorder.Body)
	}
	var result struct {
		Data struct {
			Items []BalanceResponse `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Data.Items) != 2 || usageCalls.Load() != 1 {
		t.Fatalf("unexpected results: %#v, usage calls %d", result.Data.Items, usageCalls.Load())
	}
	for i, id := range []int64{3, 7} {
		item := result.Data.Items[i]
		if item.AccountID != id || item.Upstream != "sub2api" || item.Amount == nil || *item.Amount != 12.5 {
			t.Fatalf("unexpected balance result: %#v", item)
		}
	}
}

func TestFinanceWithoutExplicitBaseDoesNotSendKey(t *testing.T) {
	m := NewModule(financeAccounts{}, localFinancePolicy)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Prevent any real upstream connection if validation regresses.
	got, err := m.lookup(ctx, 1, false)
	if err != nil || got.Status != "unavailable" || got.Upstream != "unsupported" {
		t.Fatalf("account without configured address must not be probed: %#v, %v", got, err)
	}
}

func TestFinanceRejectedURLDoesNotSendKey(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	m := NewModule(financeAccounts{server.URL}, config.URLAllowlistConfig{AllowInsecureHTTP: true})
	got, err := m.lookup(context.Background(), 1, false)
	if err != nil || got.Status != "unavailable" || calls.Load() != 0 {
		t.Fatalf("unsafe URL must be refused before any request: status=%q calls=%d err=%v", got.Status, calls.Load(), err)
	}
}
