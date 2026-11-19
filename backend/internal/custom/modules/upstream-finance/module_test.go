package upstreamfinance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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
