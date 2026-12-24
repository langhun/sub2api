package upstreamfinance

import (
	"context"
	"crypto/rand"
	"slices"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	balanceSnapshotLimit = 1024
	balanceBackgroundMax = 4
	balanceQueueLimit    = 200
)

type balanceTarget struct {
	account *service.Account
	base    string
	apiKey  string
	key     string
}

type cachedBalance struct {
	value  BalanceResponse
	manual bool
}

func (entry cachedBalance) reusable(now time.Time, force bool) bool {
	if !force {
		return true
	}
	if entry.value.RefreshFailed || entry.value.Status == balanceStatusFailed {
		return now.Sub(entry.value.CheckedAt) < max(failureCacheTTL, entry.value.retryAfter)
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
	return balanceTarget{account: account, base: base, apiKey: apiKey, key: key}, BalanceResponse{}
}

// A URL alone cannot identify a wallet. Both pending work and snapshots
// are scoped to the same normalized base, credential and actual proxy.
func (m *Module) listBalance(account *service.Account) BalanceResponse {
	target, rejected := m.balanceTarget(account)
	if target.key == "" {
		return rejected
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if cached, ok := m.cache[target.key]; ok {
		return cached.value.forAccount(account.ID)
	}
	jobKey := target.key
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
	if err := ctx.Err(); err != nil {
		return BalanceResponse{}, err
	}
	m.mu.Lock()
	if entry, ok := m.cache[target.key]; ok && entry.reusable(time.Now(), force) {
		m.mu.Unlock()
		return entry.value.forAccount(account.ID), nil
	}
	job := m.balanceJobs[target.key]
	if job == nil {
		job = m.newBalanceJobLocked(target.key, target)
		go m.runBalanceJob(job, force, false)
	} else if force && job.queued {
		i := slices.Index(m.balanceQueue, job)
		m.balanceQueue = slices.Delete(m.balanceQueue, i, i+1)
		job.queued = false
		go m.runBalanceJob(job, true, false)
	}
	m.mu.Unlock()
	select {
	case <-ctx.Done():
		return BalanceResponse{}, ctx.Err()
	case <-job.done:
		return job.value.forAccount(account.ID), nil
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
	m.mu.Lock()
	previous := m.cache[target.key].value
	m.mu.Unlock()
	value := m.fetch(context.Background(), target, previous)
	now := time.Now()
	value.AccountID = 0
	value.UpdatedAt = now
	m.mu.Lock()
	defer m.mu.Unlock()
	key := target.key
	if canKeepBalance(previous, value) {
		previous.Reason, previous.retryAfter = value.Reason, value.retryAfter
		value = previous
		value.RefreshFailed = true
	} else if value.Status == balanceStatusOK && value.Source == "wallet" {
		// Only identical credentials can share updates. Expose no key digest.
		value.WalletID = previous.WalletID
		if value.WalletID == "" {
			value.WalletID = rand.Text()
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
	m.cache[key] = cachedBalance{value: value, manual: manual}
	job.value = value
	delete(m.balanceJobs, job.key)
	if background {
		m.backgroundJobs--
		m.drainBalanceQueueLocked()
	}
	close(job.done)
}

func canKeepBalance(previous, latest BalanceResponse) bool {
	if previous.Status != balanceStatusOK && previous.KeyQuota == nil && previous.SubscriptionRemaining == nil {
		return false
	}
	if latest.Status == balanceStatusFailed {
		return latest.Upstream == "unknown" || latest.Upstream == previous.Upstream
	}
	// A positive key-quota or subscription classification from Sub2API
	// replaces the row's result. Missing NewAPI user quota is not a balance.
	return latest.Reason == "endpoint_unavailable" || (previous.Status == balanceStatusOK &&
		latest.Status == balanceStatusUnavailable && latest.Upstream == "newapi" && previous.Upstream == "newapi")
}
