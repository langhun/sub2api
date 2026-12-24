package upstreamfinance

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	newAPIStatusTTL   = 5 * time.Minute
	newAPIStatusLimit = 256
)

type cachedNewAPIStatus struct {
	value     newAPIStatus
	expiresAt time.Time
}

func (m *Module) newAPIStatus(ctx context.Context, root string, account *service.Account) newAPIStatus {
	key := root + financeProxySuffix(account)
	if value, ok := m.readNewAPIStatus(key); ok {
		return value
	}
	result, _, _ := m.statusFlight.Do(key, func() (any, error) {
		if value, ok := m.readNewAPIStatus(key); ok {
			return value, nil
		}
		requestCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		body, code, retry, err := m.requestWithLimit(requestCtx, root+"/api/status", nil, account, maxBodyBytes)
		var value newAPIStatus
		if err == nil && code >= 200 && code < 300 {
			value = parseNewAPIStatus(body)
		}
		now := time.Now()
		ttl := newAPIStatusTTL
		if value.QuotaPerUnit <= 0 {
			ttl = max(failureCacheTTL, retry)
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		if _, exists := m.statusCache[key]; !exists && len(m.statusCache) >= newAPIStatusLimit {
			oldestKey := ""
			var oldest time.Time
			for cacheKey, entry := range m.statusCache {
				if oldestKey == "" || entry.expiresAt.Before(oldest) {
					oldestKey, oldest = cacheKey, entry.expiresAt
				}
			}
			delete(m.statusCache, oldestKey)
		}
		m.statusCache[key] = cachedNewAPIStatus{value: value, expiresAt: now.Add(ttl)}
		return value, nil
	})
	if value, ok := result.(newAPIStatus); ok {
		return value
	}
	return newAPIStatus{}
}

func (m *Module) readNewAPIStatus(key string) (newAPIStatus, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, exists := m.statusCache[key]
	return entry.value, exists && time.Now().Before(entry.expiresAt)
}
