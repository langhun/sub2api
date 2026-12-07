package upstreamfinance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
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
	Status         string  `json:"status"`
	Source         string  `json:"source"`
	Amount         float64 `json:"amount"`
	RawQuota       float64 `json:"raw_quota,omitempty"`
	QuotaPerUnit   float64 `json:"quota_per_unit,omitempty"`
	DisplayType    string  `json:"display_type,omitempty"`
	CurrencySymbol string  `json:"currency_symbol,omitempty"`
	KeyQuota       *float64
	KeyUnlimited   bool
	Message        string `json:"message,omitempty"`
}

func parseSub2APIBalance(body []byte) (balanceResult, error) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return balanceResult{}, fmt.Errorf("decode sub2api usage: %w", err)
	}
	mode, _ := payload["mode"].(string)
	if mode == "" {
		mode, _ = payload["type"].(string)
	}
	if strings.EqualFold(mode, "quota_limited") {
		result := balanceResult{Status: balanceStatusUnavailable, Source: "key_quota", Message: "the upstream returned API key quota, not the account wallet balance"}
		if remaining, ok := numberField(payload, "remaining"); ok {
			result.KeyQuota = &remaining
			result.DisplayType = "USD"
			result.CurrencySymbol = "$"
		}
		return result, nil
	}
	if strings.EqualFold(mode, "unrestricted") || strings.EqualFold(mode, "wallet") {
		amount, ok := numberField(payload, "balance")
		if payload["subscription"] != nil || (!ok && strings.EqualFold(mode, "unrestricted")) {
			return balanceResult{Status: balanceStatusUnavailable, Source: "subscription", Message: "the upstream did not expose a wallet balance for this key"}, nil
		}
		if !ok {
			amount, ok = numberField(payload, "remaining")
		}
		if ok {
			return balanceResult{Status: balanceStatusOK, Source: "wallet", Amount: amount, DisplayType: "USD", CurrencySymbol: "$"}, nil
		}
	}
	return balanceResult{Status: balanceStatusUnavailable, Message: "upstream did not return a balance"}, nil
}

type newAPIStatus struct {
	QuotaPerUnit         float64 `json:"quota_per_unit"`
	QuotaDisplayType     string  `json:"quota_display_type"`
	CurrencySymbol       string  `json:"custom_currency_symbol"`
	CurrencyExchangeRate float64 `json:"custom_currency_exchange_rate"`
	USDExchangeRate      float64 `json:"usd_exchange_rate"`
}

func parseNewAPIStatus(body []byte) newAPIStatus {
	var payload struct {
		Success *bool        `json:"success"`
		Data    newAPIStatus `json:"data"`
	}
	if json.Unmarshal(body, &payload) != nil || (payload.Success != nil && !*payload.Success) || payload.Data.QuotaPerUnit <= 0 {
		return newAPIStatus{}
	}
	return payload.Data
}

func parseNewAPIBalance(body []byte, status newAPIStatus) (balanceResult, error) {
	var payload struct {
		Data struct {
			TotalAvailable *float64 `json:"total_available"`
			UserQuota      *struct {
				TotalAvailable *float64 `json:"total_available"`
			} `json:"user_quota"`
			UnlimitedQuota bool `json:"unlimited_quota"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return balanceResult{}, fmt.Errorf("decode newapi token usage: %w", err)
	}
	result := balanceResult{Status: balanceStatusUnavailable, Source: "key_quota", DisplayType: "TOKENS", Message: "NewAPI did not expose user wallet balance. Enable Allow querying user quota on the upstream key if supported."}
	result.KeyUnlimited = payload.Data.UnlimitedQuota
	if !result.KeyUnlimited {
		result.KeyQuota = payload.Data.TotalAvailable
	}
	if payload.Data.UserQuota != nil && payload.Data.UserQuota.TotalAvailable != nil {
		result.Status = balanceStatusOK
		result.Source = "user_quota"
		result.Message = ""
		result.RawQuota = *payload.Data.UserQuota.TotalAvailable
		result.Amount = result.RawQuota
	}
	if status.QuotaPerUnit <= 0 {
		return result, nil
	}
	var rate float64
	var symbol string
	displayType := strings.ToUpper(status.QuotaDisplayType)
	switch displayType {
	case "USD":
		rate, symbol = 1, "$"
	case "CNY":
		rate, symbol = status.USDExchangeRate, "¥"
	case "CUSTOM":
		rate, symbol = status.CurrencyExchangeRate, strings.TrimSpace(status.CurrencySymbol)
		if symbol == "" {
			symbol = "¤"
		}
	}
	if rate <= 0 {
		return result, nil
	}
	amount := result.RawQuota / status.QuotaPerUnit * rate
	if !finite(amount) {
		return result, nil
	}
	if result.KeyQuota != nil {
		converted := *result.KeyQuota / status.QuotaPerUnit * rate
		if finite(converted) {
			result.KeyQuota = &converted
		} else {
			result.KeyQuota = nil
		}
	}
	result.DisplayType = displayType
	result.CurrencySymbol = symbol
	result.QuotaPerUnit = status.QuotaPerUnit
	result.Amount = amount
	return result, nil
}

func numberField(payload map[string]any, key string) (float64, bool) {
	value, ok := payload[key]
	if !ok || value == nil {
		return 0, false
	}
	switch typed := value.(type) {
	case float64:
		return typed, finite(typed)
	case json.Number:
		parsed, err := typed.Float64()
		return parsed, err == nil && finite(parsed)
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return parsed, err == nil && finite(parsed)
	default:
		return 0, false
	}
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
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
