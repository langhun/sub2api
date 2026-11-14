package upstreamfinance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const (
	balanceStatusOK          = "ok"
	balanceStatusUnavailable = "unavailable"
	balanceStatusFailed      = "failed"
)

type balanceResult struct {
	Status               string  `json:"status"`
	Source               string  `json:"source"`
	Amount               float64 `json:"amount"`
	RawQuota             float64 `json:"raw_quota,omitempty"`
	QuotaPerUnit         float64 `json:"quota_per_unit,omitempty"`
	DisplayType          string  `json:"display_type,omitempty"`
	CurrencySymbol       string  `json:"currency_symbol,omitempty"`
	CurrencyExchangeRate float64 `json:"currency_exchange_rate,omitempty"`
	Message              string  `json:"message,omitempty"`
}

func parseSub2APIBalance(body []byte) (balanceResult, error) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return balanceResult{}, fmt.Errorf("decode sub2api usage: %w", err)
	}
	typ, _ := payload["type"].(string)
	remaining, ok := numberField(payload, "remaining")
	if !ok {
		remaining, ok = numberField(payload, "balance")
	}
	if !ok {
		return balanceResult{Status: balanceStatusUnavailable, Message: "upstream did not return a balance"}, nil
	}
	if strings.EqualFold(typ, "unrestricted") || strings.EqualFold(typ, "wallet") {
		return balanceResult{Status: balanceStatusOK, Source: "wallet", Amount: remaining}, nil
	}
	return balanceResult{Status: balanceStatusUnavailable, Source: "key_quota", Message: "the upstream returned API key quota, not the account wallet balance"}, nil
}

func parseNewAPIBalance(body, statusBody []byte) (balanceResult, error) {
	var payload struct {
		Data struct {
			TotalAvailable float64 `json:"total_available"`
			UserQuota      *struct {
				TotalAvailable float64 `json:"total_available"`
			} `json:"user_quota"`
			UnlimitedQuota bool `json:"unlimited_quota"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return balanceResult{}, fmt.Errorf("decode newapi token usage: %w", err)
	}
	result := balanceResult{Status: balanceStatusUnavailable, Source: "key_quota", Message: "NewAPI did not authorize user wallet balance access"}
	if payload.Data.UserQuota == nil {
		return result, nil
	}
	result.Source = "user_quota"
	result.RawQuota = payload.Data.UserQuota.TotalAvailable
	result.Amount = result.RawQuota
	if len(statusBody) == 0 {
		return result, nil
	}
	var status struct {
		Data struct {
			QuotaPerUnit         float64 `json:"quota_per_unit"`
			QuotaDisplayType     string  `json:"quota_display_type"`
			CurrencySymbol       string  `json:"custom_currency_symbol"`
			CurrencyExchangeRate float64 `json:"custom_currency_exchange_rate"`
		} `json:"data"`
	}
	if err := json.Unmarshal(statusBody, &status); err != nil {
		return result, fmt.Errorf("decode newapi status: %w", err)
	}
	result.QuotaPerUnit = status.Data.QuotaPerUnit
	result.DisplayType = status.Data.QuotaDisplayType
	result.CurrencySymbol = status.Data.CurrencySymbol
	result.CurrencyExchangeRate = status.Data.CurrencyExchangeRate
	if result.QuotaPerUnit > 0 {
		result.Amount = result.RawQuota / result.QuotaPerUnit
		if result.CurrencyExchangeRate > 0 {
			result.Amount *= result.CurrencyExchangeRate
		}
	}
	result.Status = balanceStatusOK
	return result, nil
}

func numberField(payload map[string]any, key string) (float64, bool) {
	value, ok := payload[key]
	if !ok || value == nil {
		return 0, false
	}
	switch typed := value.(type) {
	case float64:
		return typed, true
	case json.Number:
		parsed, err := typed.Float64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func normalizeUpstreamBase(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return strings.TrimRight(strings.ToLower(raw), "/")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.RawQuery = ""
	parsed.Fragment = ""
	path := strings.TrimRight(parsed.Path, "/")
	if strings.HasSuffix(strings.ToLower(path), "/v1") {
		path = path[:len(path)-3]
	}
	parsed.Path = strings.TrimRight(path, "/")
	return strings.TrimRight(parsed.String(), "/")
}

func normalizeUpstreamKey(base, apiKey string) string {
	digest := sha256.Sum256([]byte(strings.TrimSpace(apiKey)))
	return normalizeUpstreamBase(base) + "#" + hex.EncodeToString(digest[:])
}
