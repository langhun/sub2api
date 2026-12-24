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
	Status                string  `json:"status"`
	Source                string  `json:"source"`
	Amount                float64 `json:"amount"`
	RawQuota              float64 `json:"raw_quota,omitempty"`
	QuotaPerUnit          float64 `json:"quota_per_unit,omitempty"`
	DisplayType           string  `json:"display_type,omitempty"`
	CurrencySymbol        string  `json:"currency_symbol,omitempty"`
	KeyQuota              *float64
	KeyUnlimited          bool
	SubscriptionRemaining *float64
	SubscriptionUnlimited bool
	Message               string `json:"message,omitempty"`
}

func parseSub2APIBalance(body []byte) (balanceResult, error) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return balanceResult{}, fmt.Errorf("decode sub2api usage: %w", err)
	}
	invalid := balanceResult{Status: balanceStatusFailed, Message: "invalid usage response"}
	if payload["error"] != nil || payload["success"] == false || payload["isValid"] == false || payload["code"] == false {
		return invalid, nil
	}
	mode, _ := payload["mode"].(string)
	if mode == "" {
		mode, _ = payload["type"].(string)
	}
	result := balanceResult{Status: balanceStatusUnavailable}
	quota, _ := payload["quota"].(map[string]any)
	unit := payload["unit"]
	if unit == nil {
		unit = quota["unit"]
	}
	switch unit {
	case nil, "", "USD":
		result.DisplayType, result.CurrencySymbol = "USD", "$"
	case "CNY":
		result.DisplayType, result.CurrencySymbol = "CNY", "¥"
	case "TOKENS":
		result.DisplayType = "TOKENS"
	default:
		return invalid, nil
	}
	remaining, hasRemaining := numberField(payload, "remaining")
	switch strings.ToLower(mode) {
	case "quota_limited":
		result.Source = "key_quota"
		if !hasRemaining {
			remaining, hasRemaining = numberField(quota, "remaining")
		}
		if hasRemaining && remaining >= 0 {
			result.KeyQuota = &remaining
		}
		return result, nil
	case "unrestricted", "wallet":
		if payload["subscription"] != nil {
			if _, ok := payload["subscription"].(map[string]any); !ok {
				return invalid, nil
			}
			result.Source = "subscription"
			if hasRemaining && remaining >= 0 {
				result.SubscriptionRemaining = &remaining
			}
			result.SubscriptionUnlimited = hasRemaining && remaining == -1
			return result, nil
		}
		amount, ok := numberField(payload, "balance")
		if !ok && strings.EqualFold(mode, "wallet") && payload["balance"] == nil {
			amount, ok = remaining, hasRemaining
		}
		if ok {
			result.Status, result.Source, result.Amount = balanceStatusOK, "wallet", amount
			return result, nil
		}
	}
	return invalid, nil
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
		Error   any          `json:"error"`
		Data    newAPIStatus `json:"data"`
	}
	if json.Unmarshal(body, &payload) != nil || (payload.Success != nil && !*payload.Success) || payload.Error != nil || payload.Data.QuotaPerUnit <= 0 {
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
	if result.KeyQuota == nil && !result.KeyUnlimited && result.Status != balanceStatusOK {
		return balanceResult{}, fmt.Errorf("missing NewAPI token quota")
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
