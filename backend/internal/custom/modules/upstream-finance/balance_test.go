package upstreamfinance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type distinctFinanceAccounts struct{ financeAccounts }

func (s distinctFinanceAccounts) GetByID(ctx context.Context, id int64) (*service.Account, error) {
	account, err := s.financeAccounts.GetByID(ctx, id)
	account.Credentials["api_key"] = fmt.Sprintf("test-key-%d", id)
	if id%2 == 0 {
		account.Credentials["base_url"] = s.base + "/v1/"
	}
	return account, err
}

func (s distinctFinanceAccounts) GetByIDs(ctx context.Context, ids []int64) ([]*service.Account, error) {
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

func readTestBalanceBatch(t *testing.T, router http.Handler, ids string) []BalanceResponse {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/upstream-finance/balances?account_ids="+ids, nil))
	if recorder.Code != http.StatusOK || recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected balance batch: %d %s", recorder.Code, recorder.Body)
	}
	var result struct {
		Data struct{ Items []BalanceResponse }
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result.Data.Items
}

func waitForTestBalanceBatch(t *testing.T, router http.Handler, ids string) []BalanceResponse {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		items := readTestBalanceBatch(t, router, ids)
		pending := false
		for _, item := range items {
			pending = pending || item.Status == "pending"
		}
		if !pending {
			return items
		}
	}
	t.Fatal("background balance query did not settle")
	return nil
}

func TestFinanceBatchReturnsBeforeUpstreamAndIsolatesWalletsByKey(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	var once sync.Once
	finish := func() { once.Do(func() { close(release) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/usage" {
			http.NotFound(w, r)
			return
		}
		calls.Add(1)
		select {
		case <-release:
			fmt.Fprint(w, `{"mode":"unrestricted","balance":42}`)
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	defer finish()
	m := NewModule(distinctFinanceAccounts{financeAccounts{server.URL}}, localFinancePolicy)
	router := gin.New()
	m.RegisterRoutes(router.Group("/admin"))

	batchDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/upstream-finance/balances?account_ids=1,2,3", nil))
		batchDone <- recorder
	}()
	select {
	case recorder := <-batchDone:
		if recorder.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d", recorder.Code)
		}
	case <-time.After(time.Second):
		t.Fatal("list waited for the upstream")
	}
	// Each distinct credential must prove its own balance.
	finish()
	for range 3 {
		items := waitForTestBalanceBatch(t, router, "1,2,3")
		for i, item := range items {
			if item.AccountID != int64(i+1) || item.Amount == nil || *item.Amount != 42 {
				t.Fatalf("row %d did not get its wallet: %#v", i, item)
			}
		}
	}
	if got := calls.Load(); got != 3 {
		t.Fatalf("upstream wallet calls = %d, want 3", got)
	}
}

func TestFinanceNewAPIBalancesStaySeparateAndReusePublicStatus(t *testing.T) {
	var statusCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/usage/token/":
			amount := 2
			if r.Header.Get("Authorization") == "Bearer test-key-2" {
				amount = 7
			}
			fmt.Fprintf(w, `{"code":true,"data":{"object":"token_usage","user_quota":{"total_available":%d}}}`, amount)
		case "/api/status":
			statusCalls.Add(1)
			if r.Header.Get("Authorization") != "" {
				t.Error("public status should never carry a credential")
			}
			fmt.Fprint(w, `{"success":true,"data":{"quota_per_unit":1,"quota_display_type":"USD"}}`)
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := NewModule(distinctFinanceAccounts{financeAccounts{server.URL}}, localFinancePolicy)
	for i, want := range []float64{2, 7} {
		got, err := m.lookup(context.Background(), int64(i+1), false)
		if err != nil || got.Amount == nil || *got.Amount != want {
			t.Fatalf("NewAPI key %d balance = %#v, %v", i+1, got, err)
		}
	}
	if got := statusCalls.Load(); got != 1 {
		t.Fatalf("public status calls = %d, want 1", got)
	}
}

func TestFinanceOldWalletStaysReadableAndManualRefreshUpdatesOnlyThatWallet(t *testing.T) {
	var calls atomic.Int32
	var upstreamFailure atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/usage" {
			http.NotFound(w, r)
			return
		}
		call := calls.Add(1)
		if upstreamFailure.Load() {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprintf(w, `{"mode":"unrestricted","balance":%d}`, call)
	}))
	defer server.Close()
	m := NewModule(financeAccounts{server.URL}, localFinancePolicy)
	router := gin.New()
	m.RegisterRoutes(router.Group("/admin"))
	first := waitForTestBalanceBatch(t, router, "1,2")
	key := normalizeUpstreamKey(server.URL, "sk-test-only")
	ageSnapshot := func() {
		m.mu.Lock()
		entry := m.cache[key]
		entry.value.CheckedAt = time.Now().Add(-time.Hour)
		entry.value.UpdatedAt = entry.value.CheckedAt
		m.cache[key] = entry
		m.mu.Unlock()
	}
	ageSnapshot()
	stale := readTestBalanceBatch(t, router, "2,1")
	if stale[0].Amount == nil || *stale[0].Amount != 1 || !stale[0].UpdatedAt.Before(first[0].UpdatedAt) || calls.Load() != 1 {
		t.Fatalf("an old list snapshot must not go upstream: %#v, %d calls", stale, calls.Load())
	}
	refreshed, err := m.lookup(context.Background(), 2, true)
	if err != nil || refreshed.Amount == nil || *refreshed.Amount != 2 || refreshed.WalletID != stale[0].WalletID || refreshed.WalletID == "" {
		t.Fatalf("manual refresh did not update shared wallet: %#v, %v", refreshed, err)
	}
	throttled, err := m.lookup(context.Background(), 1, true)
	if err != nil || throttled.AccountID != 1 || calls.Load() != 2 {
		t.Fatalf("another row with the same key escaped cooldown: %#v, %v, %d calls", throttled, err, calls.Load())
	}
	ageSnapshot()
	upstreamFailure.Store(true)
	failed, err := m.lookup(context.Background(), 1, true)
	if err != nil || !failed.RefreshFailed || failed.Amount == nil || *failed.Amount != 2 || !failed.UpdatedAt.Before(refreshed.UpdatedAt) {
		t.Fatalf("refresh failure must preserve the last wallet: %#v, %v", failed, err)
	}
	if got := readTestBalanceBatch(t, router, "2")[0]; got.AccountID != 2 || !got.RefreshFailed || !got.UpdatedAt.Equal(failed.UpdatedAt) || calls.Load() != 3 {
		t.Fatalf("another row lost the last wallet snapshot: %#v, %d calls", got, calls.Load())
	}
}

func TestFinanceNewAPIWithoutWalletOnRefreshPreservesLastAmount(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/usage/token/":
			if requests.Add(1) == 1 {
				fmt.Fprint(w, `{"code":true,"data":{"object":"token_usage","user_quota":{"total_available":9}}}`)
			} else {
				fmt.Fprint(w, `{"code":true,"data":{"object":"token_usage","total_available":8}}`)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := NewModule(financeAccounts{server.URL}, localFinancePolicy)
	first, err := m.lookup(context.Background(), 1, false)
	if err != nil || first.Status != balanceStatusOK {
		t.Fatalf("first wallet = %#v, %v", first, err)
	}
	got, err := m.lookup(context.Background(), 1, true)
	if err != nil || !got.RefreshFailed || got.Amount == nil || *got.Amount != 9 || !got.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("missing wallet must preserve last read: %#v, %v", got, err)
	}
}

func TestFinanceNewAPIThroughDifferentProxyDoesNotInheritURLWallet(t *testing.T) {
	wallet := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/usage" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"mode":"unrestricted","balance":17}`)
	}))
	defer wallet.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/usage/token/":
			fmt.Fprint(w, `{"code":true,"data":{"object":"token_usage","user_quota":{"total_available":8}}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer proxy.Close()
	proxyURL, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(proxyURL.Port())
	if err != nil {
		t.Fatal(err)
	}
	accounts := distinctFinanceAccounts{financeAccounts{wallet.URL}}
	m := NewModule(accounts, localFinancePolicy)
	first, err := m.lookup(context.Background(), 1, false)
	if err != nil || first.WalletID == "" {
		t.Fatalf("direct URL did not yield wallet: %#v, %v", first, err)
	}
	alternate, err := accounts.GetByID(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	alternate.Proxy = &service.Proxy{ID: 1, Protocol: proxyURL.Scheme, Host: proxyURL.Hostname(), Port: port}
	alternate.ProxyID = &alternate.Proxy.ID
	got, err := m.lookupAccount(context.Background(), alternate, false)
	if err != nil || got.Upstream != "newapi" || got.WalletID != "" || got.Amount == nil || *got.Amount != 8 {
		t.Fatalf("the proxy route must identify its own upstream type: %#v, %v", got, err)
	}
}

func TestFinanceSameSiteNeverInheritsAnotherKeysWallet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/usage" {
			http.NotFound(w, r)
			return
		}
		switch r.Header.Get("Authorization") {
		case "Bearer test-key-1":
			fmt.Fprint(w, `{"mode":"unrestricted","balance":42}`)
		case "Bearer test-key-2":
			fmt.Fprint(w, `{"mode":"unrestricted","balance":7}`)
		case "Bearer test-key-3":
			fmt.Fprint(w, `{"mode":"quota_limited","remaining":0}`)
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer server.Close()
	m := NewModule(distinctFinanceAccounts{financeAccounts{server.URL}}, localFinancePolicy)
	router := gin.New()
	m.RegisterRoutes(router.Group("/admin"))
	first := waitForTestBalanceBatch(t, router, "1")[0]
	items := waitForTestBalanceBatch(t, router, "2,3,4")
	if first.Amount == nil || *first.Amount != 42 || items[0].Amount == nil || *items[0].Amount != 7 ||
		first.WalletID == items[0].WalletID || items[1].Amount != nil || items[1].KeyQuota == nil || *items[1].KeyQuota != 0 ||
		items[2].Status != balanceStatusFailed || items[2].Amount != nil {
		t.Fatalf("mixed wallet and credential scopes: %#v, %#v", first, items)
	}
}
