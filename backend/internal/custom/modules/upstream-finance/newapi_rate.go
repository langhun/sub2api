package upstreamfinance

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// RateObservation is historical billing evidence, never a declaration of the
// current price. It must not be used for account rate synchronization or routing.
type RateObservation struct {
	retryAfter   time.Duration
	PublicRate   *float64   `json:"public_group_rate,omitempty"`
	PublicRateAt *time.Time `json:"public_rate_at,omitempty"`
	PublicReason string     `json:"public_rate_reason,omitempty"`
	Status       string     `json:"status"`
	Value        *float64   `json:"value,omitempty"`
	Source       string     `json:"source,omitempty"`
	Group        string     `json:"group,omitempty"`
	Model        string     `json:"model,omitempty"`
	ObservedAt   *time.Time `json:"observed_at,omitempty"`
	Reason       string     `json:"reason,omitempty"`
}

func parseNewAPIRate(body []byte, now time.Time) RateObservation {
	result := RateObservation{Status: "unavailable", Source: "/api/log/token", Reason: "invalid_response"}
	var payload struct {
		Success bool `json:"success"`
		Error   any  `json:"error"`
		Data    []struct {
			Type      int             `json:"type"`
			CreatedAt int64           `json:"created_at"`
			Group     string          `json:"group"`
			Model     string          `json:"model_name"`
			Other     json.RawMessage `json:"other"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &payload) != nil || !payload.Success || payload.Error != nil || payload.Data == nil {
		return result
	}
	latest := -1
	for i, row := range payload.Data {
		if row.Type != 2 {
			continue
		}
		if latest < 0 || row.CreatedAt > payload.Data[latest].CreatedAt {
			latest = i
		}
	}
	if latest < 0 {
		result.Reason = "no_consumption"
		return result
	}
	row := payload.Data[latest]
	if row.CreatedAt <= 0 || row.CreatedAt > now.Add(5*time.Minute).Unix() {
		return result
	}
	var other struct {
		GroupRatio     *float64 `json:"group_ratio"`
		UserGroupRatio *float64 `json:"user_group_ratio"`
	}
	details := row.Other
	if len(details) > 0 && details[0] == '"' {
		var encoded string
		if json.Unmarshal(details, &encoded) != nil {
			return result
		}
		details = []byte(encoded)
	}
	if json.Unmarshal(details, &other) != nil {
		return result
	}
	value := other.GroupRatio
	// NewAPI uses -1 for no user-specific override; zero is a valid free rate.
	if other.UserGroupRatio != nil && *other.UserGroupRatio != -1 {
		value = other.UserGroupRatio
	}
	if value == nil {
		result.Reason = "rate_not_exposed"
		return result
	}
	if *value < 0 || !finite(*value) {
		return result
	}
	observedAt := time.Unix(row.CreatedAt, 0).UTC()
	result.Status = "observed"
	result.Reason = ""
	result.Value = value
	result.Group = strings.TrimSpace(row.Group)
	result.Model = strings.TrimSpace(row.Model)
	result.ObservedAt = &observedAt
	return result
}

// Official NewAPI returns up to 1000 log entries without pagination. Keep a
// separate bounded budget: ordinary windows exceed the 256 KiB balance limit.
const maxLogBodyBytes = 4 * 1024 * 1024

func (m *Module) fetchNewAPIRate(ctx context.Context, root string, headers map[string]string, account *service.Account) RateObservation {
	body, status, delay, err := m.requestWithLimit(ctx, root+"/api/log/token", headers, account, maxLogBodyBytes)
	if reason := requestFailure(status, err); reason != "" {
		return RateObservation{Status: "unavailable", Source: "/api/log/token", Reason: reason, retryAfter: delay}
	}
	result := parseNewAPIRate(body, time.Now())
	if result.Status == "observed" && result.Group != "" && !strings.EqualFold(result.Group, "auto") {
		// Only compare the exact billed group. A public price cannot prove
		// which group the key will use next or any user-specific discount.
		price := m.publicPricing(ctx, root, account)
		if ratio, ok := price.ratios[result.Group]; ok {
			result.PublicRate, result.PublicRateAt = &ratio, &price.readAt
		} else {
			result.PublicReason = price.reason
			if result.PublicReason == "" {
				result.PublicReason = "group_not_listed"
			}
		}
	}
	return result
}

// A frontend HTML fallback or unrelated JSON must not classify a Sub2API site
// as NewAPI. Only the token-usage envelope from that API is recognized.
func isNewAPITokenUsage(body []byte) bool {
	var payload struct {
		Error   any   `json:"error"`
		Code    *bool `json:"code"`
		Success *bool `json:"success"`
		Data    struct {
			Object string `json:"object"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return false
	}
	if payload.Error != nil || (payload.Code != nil && !*payload.Code) || (payload.Success != nil && !*payload.Success) {
		return false
	}
	return payload.Data.Object == "token_usage"
}
