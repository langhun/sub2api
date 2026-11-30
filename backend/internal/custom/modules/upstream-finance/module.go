package upstreamfinance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/httpclient"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
	"github.com/gin-gonic/gin"
	"golang.org/x/sync/singleflight"
)

const (
	cacheTTL               = 5 * time.Minute
	failureCacheTTL        = 15 * time.Second
	balanceRefreshThrottle = 30 * time.Second
	rateObservationTTL     = 5 * time.Minute
	rateUnavailableTTL     = 15 * time.Second
	rateRefreshThrottle    = 30 * time.Second
	maxBodyBytes           = 256 * 1024
	requestTimeout         = 12 * time.Second
	financeConcurrency     = 8
)

type AccountStore interface {
	GetByID(context.Context, int64) (*service.Account, error)
	GetByIDs(context.Context, []int64) ([]*service.Account, error)
}

type Module struct {
	accounts     AccountStore
	urlPolicy    config.URLAllowlistConfig
	mu           sync.Mutex
	cache        map[string]cachedBalance
	flight       singleflight.Group
	rateCache    map[string]cachedRate
	rateFlight   singleflight.Group
	rateRefresh  map[string]time.Time
	requestSlots chan struct{}
}

type cachedBalance struct {
	value       BalanceResponse
	expiresAt   time.Time
	refreshedAt time.Time
}

func (entry cachedBalance) reusable(now time.Time, force bool) bool {
	return now.Before(entry.expiresAt) && (!force || entry.value.Status == balanceStatusFailed || now.Sub(entry.refreshedAt) < balanceRefreshThrottle)
}

type cachedRate struct {
	value     RateObservation
	storedAt  time.Time
	expiresAt time.Time
}

type BalanceResponse struct {
	AccountID        int64     `json:"account_id"`
	Upstream         string    `json:"upstream"`
	Status           string    `json:"status"`
	Source           string    `json:"source,omitempty"`
	Amount           *float64  `json:"amount,omitempty"`
	RawQuota         *float64  `json:"raw_quota,omitempty"`
	QuotaPerUnit     *float64  `json:"quota_per_unit,omitempty"`
	DisplayType      string    `json:"display_type,omitempty"`
	CurrencySymbol   string    `json:"currency_symbol,omitempty"`
	KeyQuota         *float64  `json:"key_quota,omitempty"`
	KeyUnlimited     bool      `json:"key_unlimited,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
	MultiplierStatus string    `json:"multiplier_status"`
	Multiplier       *float64  `json:"multiplier,omitempty"`
	Message          string    `json:"message,omitempty"`
}

func NewModule(accounts AccountStore, policy config.URLAllowlistConfig) *Module {
	return &Module{accounts: accounts, urlPolicy: policy, cache: make(map[string]cachedBalance), rateCache: make(map[string]cachedRate), rateRefresh: make(map[string]time.Time), requestSlots: make(chan struct{}, financeConcurrency)}
}

func noFinanceRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

func financeCacheKey(base, apiKey string, account *service.Account) (string, bool) {
	if account.ProxyID != nil && (account.Proxy == nil || account.Proxy.ID != *account.ProxyID) {
		return "", false
	}
	key := normalizeUpstreamKey(base, apiKey)
	if account.Proxy != nil {
		digest := sha256.Sum256([]byte(account.Proxy.URL()))
		key += "#proxy=" + hex.EncodeToString(digest[:])
	}
	return key, true
}

func (m *Module) validateURL(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", fmt.Errorf("invalid upstream finance URL")
	}
	policy := m.urlPolicy
	options := urlvalidator.ValidationOptions{AllowPrivate: policy.AllowPrivateHosts}
	if policy.Enabled {
		options.RequireAllowlist = true
		options.AllowedHosts = policy.UpstreamHosts
	}
	return urlvalidator.ValidateHTTPURL(raw, !policy.Enabled && policy.AllowInsecureHTTP, options)
}

func (m *Module) RegisterRoutes(admin *gin.RouterGroup) {
	if m == nil || m.accounts == nil || admin == nil {
		return
	}
	group := admin.Group("/upstream-finance")
	group.GET("/accounts/:id/balance", m.getBalance)
	group.GET("/accounts/:id/rate", m.getRate)
	group.GET("/balances", m.getBalances)
}

func (m *Module) getBalances(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ids := make([]int64, 0)
	for _, raw := range strings.Split(c.Query("account_ids"), ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 || len(ids) > 200 {
		response.ErrorFrom(c, infraerrors.BadRequest("UPSTREAM_FINANCE_ACCOUNT_IDS_INVALID", "account_ids must contain 1 to 200 valid IDs"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	accounts, err := m.accounts.GetByIDs(ctx, ids)
	if err != nil {
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("UPSTREAM_FINANCE_LOOKUP_FAILED", "account lookup failed"))
		return
	}
	byID := make(map[int64]*service.Account, len(accounts))
	for _, account := range accounts {
		byID[account.ID] = account
	}
	items := make([]BalanceResponse, len(ids))
	jobs := make(chan int, len(ids))
	for i := range ids {
		jobs <- i
	}
	close(jobs)
	var workers sync.WaitGroup
	for range min(financeConcurrency, len(ids)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := range jobs {
				if account := byID[ids[i]]; account != nil {
					if item, err := m.lookupAccount(ctx, account, false); err == nil {
						items[i] = item
						continue
					}
				}
				items[i] = BalanceResponse{AccountID: ids[i], Status: "failed", MultiplierStatus: "not_exposed", Message: "upstream balance lookup failed", UpdatedAt: time.Now()}
			}
		}()
	}
	workers.Wait()
	response.Success(c, gin.H{"items": items})
}

func (m *Module) getRate(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, infraerrors.BadRequest("UPSTREAM_FINANCE_ACCOUNT_ID_INVALID", "invalid account id"))
		return
	}
	ctx := c.Request.Context()
	account, err := m.accounts.GetByID(ctx, id)
	if err != nil || account == nil {
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("UPSTREAM_FINANCE_LOOKUP_FAILED", "account lookup failed"))
		return
	}
	response.Success(c, m.lookupRate(ctx, account, c.Query("refresh") == "1"))
}

// lookupRate caches only historical observations. These values are not wallet
// balance data and must never be used to write account routing or rate settings.
func (m *Module) lookupRate(ctx context.Context, account *service.Account, force bool) RateObservation {
	unavailable := RateObservation{Status: "unavailable", Reason: "rate_not_exposed"}
	if m == nil || account == nil || account.Type != service.AccountTypeAPIKey || account.ParentAccountID != nil {
		return unavailable
	}
	apiKey := strings.TrimSpace(account.GetCredential("api_key"))
	rawRoot := strings.TrimSpace(account.GetCredential("base_url"))
	if apiKey == "" || rawRoot == "" {
		return unavailable
	}
	validatedRoot, err := m.validateURL(rawRoot)
	if err != nil {
		return unavailable
	}
	root := normalizeUpstreamBase(validatedRoot)
	key, ok := financeCacheKey(root, apiKey, account)
	if !ok {
		return RateObservation{Status: "unavailable", Reason: "request_failed"}
	}
	now := time.Now()
	m.mu.Lock()
	if !force {
		if entry, ok := m.rateCache[key]; ok && now.Before(entry.expiresAt) {
			m.mu.Unlock()
			return entry.value
		}
	}
	m.mu.Unlock()

	result, err, _ := m.rateFlight.Do(key, func() (any, error) {
		now := time.Now()
		m.mu.Lock()
		if entry, ok := m.rateCache[key]; ok && now.Before(entry.expiresAt) {
			// A manual refresh bypasses the success cache, but must not bypass
			// the short cooldown for an unavailable observation.
			if !force || entry.value.Status != "observed" || now.Sub(m.rateRefresh[key]) < rateRefreshThrottle {
				m.mu.Unlock()
				return entry.value, nil
			}
		}
		if force {
			if last, ok := m.rateRefresh[key]; ok && now.Sub(last) < rateRefreshThrottle {
				if entry, exists := m.rateCache[key]; exists {
					m.mu.Unlock()
					return entry.value, nil
				}
			}
			if len(m.rateRefresh) >= 512 {
				for refreshKey, refreshedAt := range m.rateRefresh {
					if now.Sub(refreshedAt) >= rateRefreshThrottle {
						delete(m.rateRefresh, refreshKey)
					}
				}
				if len(m.rateRefresh) >= 512 {
					var oldestKey string
					var oldest time.Time
					for refreshKey, refreshedAt := range m.rateRefresh {
						if oldest.IsZero() || refreshedAt.Before(oldest) {
							oldestKey, oldest = refreshKey, refreshedAt
						}
					}
					delete(m.rateRefresh, oldestKey)
				}
			}
			m.rateRefresh[key] = now
		}
		m.mu.Unlock()

		headers := map[string]string{"Authorization": "Bearer " + apiKey, "Accept": "application/json"}
		requestCtx, cancel := context.WithTimeout(ctx, requestTimeout)
		defer cancel()
		value := m.fetchNewAPIRate(requestCtx, root, headers, account)
		if err := ctx.Err(); err != nil {
			m.mu.Lock()
			if force && m.rateRefresh[key].Equal(now) {
				delete(m.rateRefresh, key)
			}
			m.mu.Unlock()
			return RateObservation{}, err
		}
		storedAt := time.Now()
		ttl := rateObservationTTL
		if value.Status != "observed" {
			ttl = rateUnavailableTTL
		}
		m.mu.Lock()
		if len(m.rateCache) >= 512 {
			for cacheKey, entry := range m.rateCache {
				if !storedAt.Before(entry.expiresAt) {
					delete(m.rateCache, cacheKey)
				}
			}
			if len(m.rateCache) >= 512 {
				var oldestKey string
				var oldest time.Time
				for cacheKey, entry := range m.rateCache {
					if oldest.IsZero() || entry.storedAt.Before(oldest) {
						oldestKey, oldest = cacheKey, entry.storedAt
					}
				}
				delete(m.rateCache, oldestKey)
				delete(m.rateRefresh, oldestKey)
			}
		}
		m.rateCache[key] = cachedRate{value: value, storedAt: storedAt, expiresAt: storedAt.Add(ttl)}
		m.mu.Unlock()
		return value, nil
	})
	if err != nil {
		return RateObservation{Status: "unavailable", Reason: "request_failed"}
	}
	if value, ok := result.(RateObservation); ok {
		return value
	}
	return unavailable
}

func (m *Module) getBalance(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, infraerrors.BadRequest("UPSTREAM_FINANCE_ACCOUNT_ID_INVALID", "invalid account id"))
		return
	}
	item, err := m.lookup(c.Request.Context(), id, c.Query("refresh") == "1")
	if err != nil {
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("UPSTREAM_FINANCE_LOOKUP_FAILED", "upstream balance lookup failed"))
		return
	}
	response.Success(c, item)
}

func (m *Module) lookup(ctx context.Context, accountID int64, force bool) (BalanceResponse, error) {
	if m == nil || m.accounts == nil {
		return BalanceResponse{}, fmt.Errorf("upstream finance is unavailable")
	}
	account, err := m.accounts.GetByID(ctx, accountID)
	if err != nil || account == nil {
		if err == nil {
			err = fmt.Errorf("account not found")
		}
		return BalanceResponse{}, err
	}
	return m.lookupAccount(ctx, account, force)
}

func (m *Module) lookupAccount(ctx context.Context, account *service.Account, force bool) (BalanceResponse, error) {
	if account.Type != service.AccountTypeAPIKey || account.ParentAccountID != nil {
		return BalanceResponse{AccountID: account.ID, Status: "unavailable", Upstream: "unsupported", MultiplierStatus: "not_exposed", Message: "only primary API key accounts are supported", UpdatedAt: time.Now()}, nil
	}
	apiKey := strings.TrimSpace(account.GetCredential("api_key"))
	rawBase := strings.TrimSpace(account.GetCredential("base_url"))
	if apiKey == "" || rawBase == "" {
		return BalanceResponse{AccountID: account.ID, Status: "unavailable", Upstream: "unsupported", MultiplierStatus: "not_exposed", Message: "account base URL or API key is missing", UpdatedAt: time.Now()}, nil
	}
	validated, err := m.validateURL(rawBase)
	if err != nil {
		return BalanceResponse{AccountID: account.ID, Status: "unavailable", Upstream: "unsupported", MultiplierStatus: "not_exposed", Message: "account base URL is not allowed by the outbound URL policy", UpdatedAt: time.Now()}, nil
	}
	base := normalizeUpstreamBase(validated)
	key, ok := financeCacheKey(base, apiKey, account)
	if !ok {
		return BalanceResponse{AccountID: account.ID, Status: balanceStatusFailed, Upstream: "unknown", MultiplierStatus: "not_exposed", Message: "account proxy is unavailable", UpdatedAt: time.Now()}, nil
	}
	m.mu.Lock()
	if cached, ok := m.cache[key]; ok && cached.reusable(time.Now(), force) {
		value := cached.value
		value.AccountID = account.ID
		m.mu.Unlock()
		return value, nil
	}
	m.mu.Unlock()

	result, err, _ := m.flight.Do(key, func() (any, error) {
		m.mu.Lock()
		if cached, ok := m.cache[key]; ok && cached.reusable(time.Now(), force) {
			m.mu.Unlock()
			return cached.value, nil
		}
		m.mu.Unlock()
		value, fetchErr := m.fetch(ctx, account, base, apiKey)
		if err := ctx.Err(); err != nil {
			return BalanceResponse{}, err
		}
		storedAt := time.Now()
		if fetchErr != nil {
			value = BalanceResponse{Status: balanceStatusFailed, Upstream: "unknown", MultiplierStatus: "not_exposed", Message: "upstream balance lookup failed", UpdatedAt: storedAt}
		}
		m.mu.Lock()
		// Bound retained credential fingerprints, including accounts removed or
		// rotated since their last lookup.
		if _, exists := m.cache[key]; !exists && len(m.cache) >= 512 {
			for k, entry := range m.cache {
				if !storedAt.Before(entry.expiresAt) {
					delete(m.cache, k)
				}
			}
			if len(m.cache) >= 512 {
				for k := range m.cache {
					delete(m.cache, k)
					break
				}
			}
		}
		ttl := cacheTTL
		if value.Status == balanceStatusFailed {
			ttl = failureCacheTTL
		}
		entry := cachedBalance{value: value, expiresAt: storedAt.Add(ttl)}
		if force {
			entry.refreshedAt = storedAt
		}
		m.cache[key] = entry
		m.mu.Unlock()
		return value, nil
	})
	if err != nil {
		return BalanceResponse{}, err
	}
	value, ok := result.(BalanceResponse)
	if !ok {
		return BalanceResponse{}, fmt.Errorf("invalid upstream finance result")
	}
	value.AccountID = account.ID
	return value, nil
}

func (m *Module) fetch(ctx context.Context, account *service.Account, base, apiKey string) (BalanceResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	root := strings.TrimRight(base, "/")
	headers := map[string]string{"Authorization": "Bearer " + apiKey, "Accept": "application/json"}
	result, recognized, newAPIErr := m.fetchNewAPI(ctx, root, headers, account)
	if recognized && result.Upstream == "newapi" {
		return result, newAPIErr
	}
	// A reverse proxy may block the NewAPI path even though Sub2API's
	// usage endpoint is available. Prefer a recognized response.
	sub2API, err := m.fetchSub2API(ctx, root, headers, account)
	if err == nil && (sub2API.Source != "" || !recognized) {
		return sub2API, nil
	}
	if recognized {
		return result, newAPIErr
	}
	return sub2API, err
}

func (m *Module) fetchSub2API(ctx context.Context, root string, headers map[string]string, account *service.Account) (BalanceResponse, error) {
	paths := []string{root + "/v1/usage", root + "/usage"}
	var lastErr error
	for _, endpoint := range paths {
		body, status, err := m.request(ctx, endpoint, headers, account)
		if err != nil {
			lastErr = err
			continue
		}
		if status == http.StatusNotFound || status == http.StatusMethodNotAllowed {
			continue
		}
		if status < 200 || status >= 300 {
			return BalanceResponse{AccountID: account.ID, Upstream: "sub2api", Status: "failed", MultiplierStatus: "not_exposed", Message: fmt.Sprintf("upstream returned HTTP %d", status), UpdatedAt: time.Now()}, nil
		}
		parsed, err := parseSub2APIBalance(body)
		if err != nil {
			return BalanceResponse{}, err
		}
		return balanceResponseFromResult(account.ID, "sub2api", parsed), nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("sub2api balance endpoint not found")
	}
	return BalanceResponse{}, lastErr
}

func (m *Module) fetchNewAPI(ctx context.Context, root string, headers map[string]string, account *service.Account) (BalanceResponse, bool, error) {
	endpoint := root + "/api/usage/token/"
	body, status, err := m.request(ctx, endpoint, headers, account)
	if err != nil {
		return BalanceResponse{}, false, err
	}
	if status == http.StatusNotFound || status == http.StatusMethodNotAllowed {
		return BalanceResponse{}, false, nil
	}
	if status < 200 || status >= 300 {
		return BalanceResponse{AccountID: account.ID, Upstream: "unknown", Status: "failed", MultiplierStatus: "not_exposed", Message: fmt.Sprintf("upstream returned HTTP %d", status), UpdatedAt: time.Now()}, true, nil
	}
	if !isNewAPITokenUsage(body) {
		return BalanceResponse{}, false, nil
	}
	var statusBody []byte
	statusCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	metadata, code, requestErr := m.request(statusCtx, root+"/api/status", nil, account)
	if requestErr == nil && code >= 200 && code < 300 {
		statusBody = metadata
	}
	parsed, err := parseNewAPIBalance(body, statusBody)
	if err != nil {
		parsed = balanceResult{Status: balanceStatusFailed, Message: "unable to read NewAPI wallet balance"}
	}
	return balanceResponseFromResult(account.ID, "newapi", parsed), true, nil
}

func (m *Module) request(ctx context.Context, endpoint string, headers map[string]string, account *service.Account) ([]byte, int, error) {
	return m.requestWithLimit(ctx, endpoint, headers, account, maxBodyBytes)
}

func (m *Module) requestWithLimit(ctx context.Context, endpoint string, headers map[string]string, account *service.Account, limit int64) ([]byte, int, error) {
	if _, err := m.validateURL(endpoint); err != nil {
		return nil, 0, fmt.Errorf("upstream finance endpoint is not allowed")
	}
	select {
	case m.requestSlots <- struct{}{}:
		defer func() { <-m.requestSlots }()
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, err
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	options := httpclient.Options{Timeout: requestTimeout, ValidateResolvedIP: !m.urlPolicy.AllowPrivateHosts}
	if account != nil && account.ProxyID != nil && (account.Proxy == nil || account.Proxy.ID != *account.ProxyID) {
		return nil, 0, fmt.Errorf("account proxy is unavailable")
	}
	if account != nil && account.Proxy != nil {
		options.ProxyURL = account.Proxy.URL()
	}
	shared, err := httpclient.GetClient(options)
	if err != nil {
		return nil, 0, fmt.Errorf("upstream finance HTTP client is unavailable")
	}
	client := *shared
	client.CheckRedirect = noFinanceRedirect
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("upstream request failed")
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if int64(len(body)) > limit {
		return nil, resp.StatusCode, fmt.Errorf("upstream response exceeds size limit")
	}
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

func balanceResponseFromResult(accountID int64, upstream string, result balanceResult) BalanceResponse {
	response := BalanceResponse{AccountID: accountID, Upstream: upstream, Status: result.Status, Source: result.Source, MultiplierStatus: "not_exposed", UpdatedAt: time.Now(), Message: result.Message}
	if result.Status == balanceStatusOK {
		value := result.Amount
		response.Amount = &value
	}
	if result.Source == "user_quota" {
		value := result.RawQuota
		response.RawQuota = &value
	}
	if result.QuotaPerUnit != 0 {
		value := result.QuotaPerUnit
		response.QuotaPerUnit = &value
	}
	response.DisplayType = result.DisplayType
	response.CurrencySymbol = result.CurrencySymbol
	response.KeyQuota = result.KeyQuota
	response.KeyUnlimited = result.KeyUnlimited
	return response
}
