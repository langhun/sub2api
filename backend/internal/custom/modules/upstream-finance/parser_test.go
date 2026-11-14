package upstreamfinance

import "testing"

func TestParseSub2APIBalancePreservesWalletSource(t *testing.T) {
	result, err := parseSub2APIBalance([]byte(`{"type":"unrestricted","balance":12.5,"remaining":12.5}`))
	if err != nil {
		t.Fatalf("parse balance: %v", err)
	}
	if result.Status != balanceStatusOK || result.Source != "wallet" || result.Amount != 12.5 {
		t.Fatalf("unexpected result: %#v", result)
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
	result, err := parseNewAPIBalance([]byte(`{"data":{"total_available":99,"unlimited_quota":false}}`), nil)
	if err != nil {
		t.Fatalf("parse balance: %v", err)
	}
	if result.Status != balanceStatusUnavailable || result.Source != "key_quota" || result.Amount != 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestParseNewAPIUserQuotaKeepsRawQuotaAndConversion(t *testing.T) {
	status := []byte(`{"data":{"quota_per_unit":500000,"quota_display_type":"USD","custom_currency_symbol":"$","custom_currency_exchange_rate":1,"data":{"unused":true}}}`)
	result, err := parseNewAPIBalance([]byte(`{"data":{"user_quota":{"total_available":1500000,"total_used":10}}}`), status)
	if err != nil {
		t.Fatalf("parse balance: %v", err)
	}
	if result.Status != balanceStatusOK || result.Source != "user_quota" || result.RawQuota != 1500000 || result.Amount != 3 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestNormalizeUpstreamKeyDedupesV1AndTrailingSlash(t *testing.T) {
	left := normalizeUpstreamKey("https://example.com/v1/", "k")
	right := normalizeUpstreamKey("https://example.com", "k")
	if left != right {
		t.Fatalf("keys differ: %q vs %q", left, right)
	}
}
