package upstreamfinance

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type publicPrices struct {
	ratios    map[string]float64
	reason    string
	readAt    time.Time
	expiresAt time.Time
}

func parsePublicPrices(body []byte) publicPrices {
	var payload struct {
		Success    bool                `json:"success"`
		Error      any                 `json:"error"`
		GroupRatio map[string]*float64 `json:"group_ratio"`
	}
	if json.Unmarshal(body, &payload) != nil || !payload.Success || payload.Error != nil || payload.GroupRatio == nil || len(payload.GroupRatio) > 512 {
		return publicPrices{reason: "invalid_response"}
	}
	ratios := make(map[string]float64)
	for group, value := range payload.GroupRatio {
		if group != "" && len(group) <= 128 && group == strings.TrimSpace(group) && value != nil && *value >= 0 && finite(*value) {
			ratios[group] = *value
		}
	}
	return publicPrices{ratios: ratios}
}

// Only anonymous group prices are shared across keys, never consumption logs.
// Keep the optional lookup short and cache failures separately from log reads.
func (m *Module) publicPricing(ctx context.Context, root string, account *service.Account) publicPrices {
	key := root + financeProxySuffix(account)
	result, _, _ := m.pricingFlight.Do(key, func() (any, error) {
		m.mu.Lock()
		cached := m.pricingCache[key]
		m.mu.Unlock()
		if time.Now().Before(cached.expiresAt) {
			return cached, nil
		}
		requestCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		body, status, delay, err := m.requestWithLimit(requestCtx, root+"/api/pricing", nil, account, 4*1024*1024)
		price := publicPrices{reason: requestFailure(status, err)}
		if price.reason == "" {
			price = parsePublicPrices(body)
		}
		if ctx.Err() != nil {
			return price, nil
		}
		price.readAt = time.Now()
		ttl := rateObservationTTL
		if price.reason != "" {
			ttl = max(failureCacheTTL, delay)
		}
		price.expiresAt = price.readAt.Add(ttl)
		m.mu.Lock()
		defer m.mu.Unlock()
		if _, exists := m.pricingCache[key]; !exists && len(m.pricingCache) >= newAPIStatusLimit {
			var oldest string
			for k, entry := range m.pricingCache {
				if oldest == "" || entry.expiresAt.Before(m.pricingCache[oldest].expiresAt) {
					oldest = k
				}
			}
			delete(m.pricingCache, oldest)
		}
		m.pricingCache[key] = price
		return price, nil
	})
	price, ok := result.(publicPrices)
	if !ok {
		return publicPrices{reason: "request_failed"}
	}
	return price
}
