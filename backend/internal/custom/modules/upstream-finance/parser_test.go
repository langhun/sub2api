package upstreamfinance

import "testing"

func TestParseSub2APIBalancePreservesWalletSource(t *testing.T) {
	result, err := parseSub2APIBalance([]byte(`{"mode":"unrestricted","balance":12.5,"remaining":12.5,"unit":"USD"}`))
	if err != nil {
		t.Fatalf("parse balance: %v", err)
	}
	if result.Status != balanceStatusOK || result.Source != "wallet" || result.Amount != 12.5 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestParseSub2APISubscriptionIsNotWallet(t *testing.T) {
	result, err := parseSub2APIBalance([]byte(`{"mode":"unrestricted","planName":"Pro","remaining":42,"subscription":{},"unit":"USD"}`))
	if err != nil || result.Status != balanceStatusUnavailable || result.Source != "subscription" {
		t.Fatalf("unexpected subscription result: %#v, %v", result, err)
	}
}

func TestParseNewAPIKeepsRawZeroWalletWhenStatusUnavailable(t *testing.T) {
	result, err := parseNewAPIBalance([]byte(`{"data":{"total_available":7,"user_quota":{"total_available":0}}}`), newAPIStatus{})
	if err != nil || result.Status != balanceStatusOK || result.Source != "user_quota" || result.Amount != 0 || result.DisplayType != "TOKENS" {
		t.Fatalf("unexpected wallet result: %#v, %v", result, err)
	}
}

func TestParseSub2APIQuotaLimitedIsNotWalletBalance(t *testing.T) {
	result, err := parseSub2APIBalance([]byte(`{"type":"quota_limited","remaining":42}`))
	if err != nil {
		t.Fatalf("parse balance: %v", err)
	}
	if result.Status != balanceStatusUnavailable || result.Source != "key_quota" || result.Amount != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestParseNewAPIRequiresUserQuota(t *testing.T) {
	result, err := parseNewAPIBalance([]byte(`{"data":{"total_available":99,"unlimited_quota":false}}`), newAPIStatus{})
	if err != nil {
		t.Fatalf("parse balance: %v", err)
	}
	if result.Status != balanceStatusUnavailable || result.Source != "key_quota" || result.Amount != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestParseNewAPIUserQuotaKeepsRawQuotaAndConversion(t *testing.T) {
	status := []byte(`{"data":{"quota_per_unit":500000,"quota_display_type":"USD","custom_currency_symbol":"$","custom_currency_exchange_rate":1,"data":{"unused":true}}}`)
	result, err := parseNewAPIBalance([]byte(`{"data":{"user_quota":{"total_available":1500000,"total_used":10}}}`), parseNewAPIStatus(status))
	if err != nil {
		t.Fatalf("parse balance: %v", err)
	}
	if result.Status != balanceStatusOK || result.Source != "user_quota" || result.RawQuota != 1500000 || result.Amount != 3 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestParseNewAPIDisplayUnits(t *testing.T) {
	body := []byte(`{"data":{"total_available":0,"user_quota":{"total_available":1000000}}}`)
	for _, tt := range []struct {
		mode, symbol string
		status       string
		want         float64
	}{
		{"USD", "$", `{"data":{"quota_display_type":"USD","quota_per_unit":500000,"custom_currency_exchange_rate":4.5}}`, 2},
		{"CNY", "¥", `{"data":{"quota_display_type":"CNY","quota_per_unit":500000,"usd_exchange_rate":7,"custom_currency_exchange_rate":4.5}}`, 14},
		{"CUSTOM", "¤", `{"data":{"quota_display_type":"CUSTOM","quota_per_unit":500000,"custom_currency_exchange_rate":4.5}}`, 9},
		{"TOKENS", "", `{"data":{"quota_display_type":"TOKENS","quota_per_unit":500000}}`, 1000000},
		{"TOKENS", "", `{"data":{"quota_display_type":"CNY","quota_per_unit":500000}}`, 1000000},
	} {
		got, err := parseNewAPIBalance(body, parseNewAPIStatus([]byte(tt.status)))
		if err != nil || got.Status != balanceStatusOK || got.DisplayType != tt.mode || got.CurrencySymbol != tt.symbol || got.Amount != tt.want || got.KeyQuota == nil || *got.KeyQuota != 0 {
			t.Errorf("mode %s: got %#v, err %v", tt.mode, got, err)
		}
	}
}

func TestParseSub2APIRejectsNonFiniteWallet(t *testing.T) {
	for _, value := range []string{"NaN", "+Inf", "-Inf"} {
		got, err := parseSub2APIBalance([]byte(`{"mode":"unrestricted","balance":"` + value + `"}`))
		if err != nil || got.Status == balanceStatusOK {
			t.Errorf("non-finite value %q surfaced as wallet: %#v, %v", value, got, err)
		}
	}
}

func TestParseNewAPIDropsOnlyKeyQuotaWhenItsConversionOverflows(t *testing.T) {
	body := []byte(`{"data":{"total_available":1e308,"user_quota":{"total_available":10}}}`)
	status := []byte(`{"data":{"quota_display_type":"CNY","quota_per_unit":1,"usd_exchange_rate":7}}`)
	got, err := parseNewAPIBalance(body, parseNewAPIStatus(status))
	if err != nil || got.Status != balanceStatusOK || got.DisplayType != "CNY" || got.Amount != 70 || got.KeyQuota != nil {
		t.Fatalf("invalid key quota conversion must not break wallet balance: %#v, %v", got, err)
	}
}

func TestNormalizeUpstreamKeyDedupesV1AndTrailingSlash(t *testing.T) {
	left := normalizeUpstreamKey("https://example.com/v1/", "k")
	right := normalizeUpstreamKey("https://example.com", "k")
	if left != right {
		t.Fatalf("keys differ: %q vs %q", left, right)
	}
}
