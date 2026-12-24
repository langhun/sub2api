package upstreamfinance

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestFinancePriceIsAnonymousAndIndependentOfHistoricalOverride(t *testing.T) {
	var prices, logs atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/pricing":
			prices.Add(1)
			if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || r.URL.RawQuery != "" {
				t.Error("public comparison sent private information")
			}
			fmt.Fprint(w, `{"success":true,"group_ratio":{"vip":0.7,"free":0,"default":1},"data":[{"model_ratio":8}]}`)
		case "/api/log/token":
			logs.Add(1)
			group := "vip"
			if r.Header.Get("Authorization") == "Bearer test-key-2" {
				group = "free"
			}
			fmt.Fprintf(w, `{"success":true,"data":[{"type":2,"created_at":%d,"group":%q,"other":{"model_ratio":5,"group_ratio":0.5,"user_group_ratio":0.1}}]}`, time.Now().Unix(), group)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()
	m := NewModule(distinctFinanceAccounts{financeAccounts{server.URL}}, localFinancePolicy)
	for i, want := range []float64{0.7, 0} {
		account, _ := m.accounts.GetByID(context.Background(), int64(i+1))
		got := m.lookupRate(context.Background(), account, true)
		if got.Status != "observed" || got.Value == nil || *got.Value != 0.1 || got.PublicRate == nil || *got.PublicRate != want || got.PublicRateAt == nil || got.PublicReason != "" {
			t.Fatalf("incorrect comparison for key %d: %#v", i, got)
		}
	}
	if logs.Load() != 2 || prices.Load() != 1 {
		t.Fatalf("private reads %d, public reads %d", logs.Load(), prices.Load())
	}
}

func TestFinancePricingFailureCannotChangeObservedRate(t *testing.T) {
	for _, tc := range []struct {
		group, body, reason string
		code                int
	}{
		{"auto", "", "", 0},
		{"vip", `{"success":true,"group_ratio":{"default":0.8,"VIP":4}}`, "group_not_listed", 200},
		{"vip", `{"success":false,"group_ratio":{"vip":0.8}}`, "invalid_response", 200},
		{"vip", `{"success":true,"group_ratio":{"vip":null}}`, "group_not_listed", 200},
		{"vip", "", "access_denied", 403},
		{"vip", "", "rate_limited", 429},
	} {
		t.Run(tc.group+tc.reason, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/log/token" {
					fmt.Fprintf(w, `{"success":true,"data":[{"type":2,"created_at":%d,"group":%q,"other":"{\"group_ratio\":0}"}]}`, time.Now().Unix(), tc.group)
					return
				}
				if tc.code == 0 {
					t.Error("ambiguous group was priced")
					return
				}
				w.WriteHeader(tc.code)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			got := NewModule(nil, localFinancePolicy).fetchNewAPIRate(context.Background(), server.URL, nil, nil)
			if got.Value == nil || *got.Value != 0 || got.PublicRate != nil || got.PublicReason != tc.reason {
				t.Fatalf("public pricing changed the historical rate: %#v", got)
			}
		})
	}
}
