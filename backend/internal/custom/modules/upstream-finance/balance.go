package upstreamfinance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	balanceSnapshotLimit = 1024
	balanceBackgroundMax = 4
	balanceQueueLimit    = 200
	balanceWalletRoutes  = 32
)

type balanceTarget struct {
	account *service.Account
	base    string
	apiKey  string
	key     string
	proxy   string
}

func (target balanceTarget) walletKey() string { return "wallet:" + target.base }

type cachedBalance struct {
	value  BalanceResponse
	manual bool
	routes map[string]struct{}
}

func (entry cachedBalance) hasRoute(proxy string) bool {
	_, ok := entry.routes[proxy]
	return ok
}

func (entry cachedBalance) reusable(now time.Time, force bool) bool {
	if !force {
		return true
	}
	if entry.value.RefreshFailed || entry.value.Status == balanceStatusFailed {
		return now.Sub(entry.value.CheckedAt) < failureCacheTTL
	}
	return entry.manual && now.Sub(entry.value.CheckedAt) < balanceRefreshThrottle
}

type balanceJob struct {
	key    string
	target balanceTarget
	done   chan struct{}
	queued bool            // guarded by Module.mu until launch
	value  BalanceResponse // written before closing done
}

func (m *Module) balanceJobKeyLocked(target balanceTarget) string {
	site := target.walletKey()
	if m.balanceJobs[target.key] != nil {
		return target.key
	}
	if m.cache[site].hasRoute(target.proxy) {
		return site
	}
	route := site + target.proxy
	if m.balanceJobs[route] == nil {
		if _, knownNewAPI := m.statusCache[target.base+target.proxy]; knownNewAPI {
			return target.key
		}
	}
	return route
}

func (value BalanceResponse) forAccount(id int64) BalanceResponse {
	value.AccountID = id
	return value
}

func localBalance(account *service.Account, status, upstream, message string) BalanceResponse {
	result := BalanceResponse{Status: status, Upstream: upstream, Message: message, MultiplierStatus: "not_exposed"}
	if account != nil {
		result.AccountID = account.ID
	}
	return result
}

func (m *Module) balanceTarget(account *service.Account) (balanceTarget, BalanceResponse) {
	if account.Type != service.AccountTypeAPIKey || account.ParentAccountID != nil {
		return balanceTarget{}, localBalance(account, balanceStatusUnavailable, "unsupported", "only primary API key accounts are supported")
	}
	apiKey := strings.TrimSpace(account.GetCredential("api_key"))
	rawBase := strings.TrimSpace(account.GetCredential("base_url"))
	if apiKey == "" || rawBase == "" {
		return balanceTarget{}, localBalance(account, balanceStatusUnavailable, "unsupported", "account base URL or API key is missing")
	}
	validated, err := m.validateURL(rawBase)
	if err != nil {
		return balanceTarget{}, localBalance(account, balanceStatusUnavailable, "unsupported", "account base URL is not allowed by the outbound URL policy")
	}
	base := normalizeUpstreamBase(validated)
	key, ok := financeCacheKey(validated, apiKey, account)
	if !ok {
		return balanceTarget{}, localBalance(account, balanceStatusFailed, "unknown", "account proxy is unavailable")
	}
	return balanceTarget{account: account, base: base, apiKey: apiKey, key: key, proxy: financeProxySuffix(account)}, BalanceResponse{}
}

// A recognized NewAPI result or a known key-specific quota never uses a URL wallet.
func (m *Module) cachedBalanceLocked(target balanceTarget) (string, cachedBalance, bool) {
	entry, exists := m.cache[target.key]
	if exists && (entry.value.Upstream == "newapi" || entry.value.Source != "") {
		return target.key, entry, true
	}
	if wallet := m.cache[target.walletKey()]; wallet.hasRoute(target.proxy) {
		return target.walletKey(), wallet, true
	}
	return target.key, entry, exists
}

// An unrecognized route starts one discovery job. A different proxy must
// establish its provider before it can read the shared URL wallet.
func (m *Module) listBalance(account *service.Account) BalanceResponse {
	target, rejected := m.balanceTarget(account)
	if target.key == "" {
		return rejected
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, cached, ok := m.cachedBalanceLocked(target); ok {
		return cached.value.forAccount(account.ID)
	}
	jobKey := m.balanceJobKeyLocked(target)
	if m.balanceJobs[jobKey] == nil && len(m.balanceQueue) < balanceQueueLimit {
		job := m.newBalanceJobLocked(jobKey, target)
		job.queued = true
		m.balanceQueue = append(m.balanceQueue, job)
		m.drainBalanceQueueLocked()
	}
	return localBalance(account, "pending", "unknown", "")
}

func (m *Module) lookupAccount(ctx context.Context, account *service.Account, force bool) (BalanceResponse, error) {
	target, rejected := m.balanceTarget(account)
	if target.key == "" {
		return rejected, nil
	}
	for {
		if err := ctx.Err(); err != nil {
			return BalanceResponse{}, err
		}
		m.mu.Lock()
		if _, entry, ok := m.cachedBalanceLocked(target); ok && entry.reusable(time.Now(), force) {
			m.mu.Unlock()
			return entry.value.forAccount(account.ID), nil
		}
		jobKey := m.balanceJobKeyLocked(target)
		job := m.balanceJobs[jobKey]
		if job == nil {
			job = m.newBalanceJobLocked(jobKey, target)
			go m.runBalanceJob(job, force, false)
		} else if force && job.queued {
			// Promote this URL instead of waiting behind the cold load
			// for the rest of the page.
			i := slices.Index(m.balanceQueue, job)
			m.balanceQueue = slices.Delete(m.balanceQueue, i, i+1)
			job.target = target
			job.queued = false
			go m.runBalanceJob(job, true, false)
		}
		m.mu.Unlock()
		select {
		case <-ctx.Done():
			return BalanceResponse{}, ctx.Err()
		case <-job.done:
			if job.target.key == target.key {
				return job.value.forAccount(account.ID), nil
			}
			if job.value.WalletID != "" {
				m.mu.Lock()
				key, entry, ok := m.cachedBalanceLocked(target)
				m.mu.Unlock()
				if ok && key == target.walletKey() {
					return entry.value.forAccount(account.ID), nil
				}
			}
		}
	}
}

func (m *Module) newBalanceJobLocked(key string, target balanceTarget) *balanceJob {
	job := &balanceJob{key: key, target: target, done: make(chan struct{})}
	m.balanceJobs[key] = job
	return job
}

func (m *Module) drainBalanceQueueLocked() {
	for len(m.balanceQueue) > 0 && m.backgroundJobs < balanceBackgroundMax {
		job := m.balanceQueue[0]
		m.balanceQueue[0] = nil
		m.balanceQueue = m.balanceQueue[1:]
		job.queued = false
		m.backgroundJobs++
		go m.runBalanceJob(job, false, true)
	}
}

func (m *Module) runBalanceJob(job *balanceJob, manual, background bool) {
	target := job.target
	// The bounded upstream lookup outlives a page reload or a canceled waiter.
	value, err := m.fetch(context.Background(), target.account, target.base, target.apiKey)
	now := time.Now()
	if err != nil {
		value = localBalance(nil, balanceStatusFailed, "unknown", "upstream balance lookup failed")
	}
	value.AccountID = 0
	value.UpdatedAt = now
	m.mu.Lock()
	defer m.mu.Unlock()
	key := target.key
	var routes map[string]struct{}
	if value.Status == balanceStatusOK && value.Upstream == "sub2api" && value.Source == "wallet" {
		key = target.walletKey()
		routes = m.cache[key].routes
		if routes == nil {
			routes = make(map[string]struct{})
		}
		if _, exists := routes[target.proxy]; !exists && len(routes) >= balanceWalletRoutes {
			for route := range routes {
				delete(routes, route)
				break
			}
		}
		routes[target.proxy] = struct{}{}
		digest := sha256.Sum256([]byte(key))
		value.WalletID = hex.EncodeToString(digest[:])
		delete(m.cache, target.key)
	} else {
		if existingKey, previous, ok := m.cachedBalanceLocked(target); ok && canKeepBalance(previous.value, value) {
			key = existingKey
			routes = previous.routes
			value = previous.value
			value.RefreshFailed = true
		}
		if value.Upstream == "newapi" {
			delete(m.cache[target.walletKey()].routes, target.proxy)
		}
	}
	value.CheckedAt = now
	if _, exists := m.cache[key]; !exists && len(m.cache) >= balanceSnapshotLimit {
		oldestKey := key
		oldest := now
		for cacheKey, entry := range m.cache {
			if !entry.value.CheckedAt.After(oldest) {
				oldestKey, oldest = cacheKey, entry.value.CheckedAt
			}
		}
		delete(m.cache, oldestKey)
	}
	m.cache[key] = cachedBalance{value: value, manual: manual, routes: routes}
	job.value = value
	delete(m.balanceJobs, job.key)
	if background {
		m.backgroundJobs--
		m.drainBalanceQueueLocked()
	}
	close(job.done)
}

func canKeepBalance(previous, latest BalanceResponse) bool {
	if previous.Status != balanceStatusOK {
		return false
	}
	if latest.Status == balanceStatusFailed {
		return latest.Upstream == "unknown" || latest.Upstream == previous.Upstream
	}
	// A positive key-quota or subscription classification from Sub2API
	// replaces the row's result. Missing NewAPI user quota is not a balance.
	return latest.Status == balanceStatusUnavailable && latest.Upstream == previous.Upstream &&
		(latest.Upstream == "newapi" || latest.Source == "")
}
