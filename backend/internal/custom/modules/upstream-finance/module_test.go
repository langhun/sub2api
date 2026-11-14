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

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type financeAccounts struct{ base string }

func (s financeAccounts) GetByID(_ context.Context, id int64) (*service.Account, error) {
	return &service.Account{ID: id, Type: service.AccountTypeAPIKey, Platform: service.PlatformOpenAI,
		Credentials: map[string]any{"base_url": s.base, "api_key": "sk-test-only"}}, nil
}

func TestFinanceNewAPIRateSharedAcrossDuplicateKeys(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer sk-test-only" {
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
		case "/api/log/token":
			fmt.Fprintf(w, `{"success":true,"data":[{"type":2,"created_at":%d,"group":"vip","model_name":"gpt-5","other":"{\"group_ratio\":0.2,\"user_group_ratio\":-1}"}]}`, time.Now().Unix())
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := NewModule(financeAccounts{server.URL})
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
			if got.AccountID != id || got.Status != "unavailable" || got.NewAPIRate == nil || got.NewAPIRate.Status != "observed" || *got.NewAPIRate.Value != 0.2 {
				t.Errorf("bad response: %#v", got)
			}
			if got.Multiplier != nil || got.MultiplierStatus != "not_exposed" {
				t.Error("historical rate became current confirmed rate")
			}
		}(id)
	}
	wg.Wait()
	if calls.Load() != 3 {
		t.Fatalf("duplicate requests: %d", calls.Load())
	}
	if _, err := m.lookup(context.Background(), 1, true); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 6 {
		t.Fatalf("refresh did not fetch again: %d", calls.Load())
	}
}

func TestFinanceRateFailurePreservesWalletAndDoesNotLeakResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/usage/token/":
			fmt.Fprint(w, `{"code":true,"data":{"object":"token_usage","user_quota":{"total_available":1000000}}}`)
		case "/api/status":
			fmt.Fprint(w, `{"success":true,"data":{"quota_per_unit":500000}}`)
		case "/api/log/token":
			w.WriteHeader(403)
			fmt.Fprint(w, "secret sk-credential")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	got, err := NewModule(financeAccounts{server.URL}).lookup(context.Background(), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "ok" || got.Amount == nil || *got.Amount != 2 {
		t.Fatalf("balance broken: %#v", got)
	}
	if got.NewAPIRate == nil || got.NewAPIRate.Status != "unavailable" || got.NewAPIRate.Reason != "access_denied" {
		t.Fatalf("bad rate: %#v", got.NewAPIRate)
	}
	if strings.Contains(fmt.Sprintf("%+v", got.NewAPIRate), "secret") {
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
	m := NewModule(financeAccounts{server.URL})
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
	got := NewModule(nil).fetchNewAPIRate(context.Background(), server.URL, nil, nil)
	if got.Status != "observed" || got.Value == nil || *got.Value != 0.08 {
		t.Fatalf("normal log window rejected: %#v", got)
	}
}

func TestFinanceUnrecognizedHTTPFailureDoesNotClaimNewAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTooManyRequests) }))
	defer server.Close()
	got, _, _, err := NewModule(nil).fetchNewAPI(context.Background(), server.URL, nil, &service.Account{ID: 1})
	if err != nil || got.Upstream != "unknown" || got.Status != "failed" {
		t.Fatalf("unverified provider: %#v, %v", got, err)
	}
}

func TestFinanceLogResponseRemainsBounded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", maxLogBodyBytes+1)))
	}))
	defer server.Close()
	got := NewModule(nil).fetchNewAPIRate(context.Background(), server.URL, nil, nil)
	if got.Status != "unavailable" || got.Reason != "request_failed" || got.Value != nil {
		t.Fatalf("oversized logs must not be accepted: %#v", got)
	}
}
