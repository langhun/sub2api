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
	accounts       AccountStore
	urlPolicy      config.URLAllowlistConfig
	mu             sync.Mutex
	cache          map[string]cachedBalance
	balanceJobs    map[string]*balanceJob
	balanceQueue   []*balanceJob
	backgroundJobs int
	statusCache    map[string]cachedNewAPIStatus
	statusFlight   singleflight.Group
	pricingCache   map[string]publicPrices
	pricingFlight  singleflight.Group
	rateCache      map[string]cachedRate
	rateFlight     singleflight.Group
	rateRefresh    map[string]time.Time
	requestSlots   chan struct{}
}

type cachedRate struct {
	value     RateObservation
	storedAt  time.Time
	expiresAt time.Time
}

type BalanceResponse struct {
	AccountID             int64  `json:"account_id"`
	WalletID              string `json:"wallet_id,omitempty"`
	Upstream              string `json:"upstream"`
	Status                string `json:"status"`
	Reason                string `json:"reason,omitempty"`
	retryAfter            time.Duration
	SubscriptionRemaining *float64  `json:"subscription_remaining,omitempty"`
	SubscriptionUnlimited bool      `json:"subscription_unlimited,omitempty"`
	RefreshFailed         bool      `json:"refresh_failed,omitempty"`
	Source                string    `json:"source,omitempty"`
	Amount                *float64  `json:"amount,omitempty"`
	RawQuota              *float64  `json:"raw_quota,omitempty"`
	QuotaPerUnit          *float64  `json:"quota_per_unit,omitempty"`
	DisplayType           string    `json:"display_type,omitempty"`
	CurrencySymbol        string    `json:"currency_symbol,omitempty"`
	KeyQuota              *float64  `json:"key_quota,omitempty"`
	KeyUnlimited          bool      `json:"key_unlimited,omitempty"`
	UpdatedAt             time.Time `json:"updated_at"`
	CheckedAt             time.Time `json:"checked_at"`
	MultiplierStatus      string    `json:"multiplier_status"`
	Multiplier            *float64  `json:"multiplier,omitempty"`
	Message               string    `json:"message,omitempty"`
}

func NewModule(accounts AccountStore, policy config.URLAllowlistConfig) *Module {
	return &Module{
		accounts: accounts, urlPolicy: policy,
		cache: make(map[string]cachedBalance), balanceJobs: make(map[string]*balanceJob),
		statusCache:  make(map[string]cachedNewAPIStatus),
		pricingCache: make(map[string]publicPrices),
		rateCache:    make(map[string]cachedRate), rateRefresh: make(map[string]time.Time),
		requestSlots: make(chan struct{}, financeConcurrency),
	}
}

func noFinanceRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

func financeCacheKey(base, apiKey string, account *service.Account) (string, bool) {
	if account.ProxyID != nil && (account.Proxy == nil || account.Proxy.ID != *account.ProxyID) {
		return "", false
	}
	return normalizeUpstreamKey(base, apiKey) + financeProxySuffix(account), true
}

func financeProxySuffix(account *service.Account) string {
	if account != nil && account.Proxy != nil {
		digest := sha256.Sum256([]byte(account.Proxy.URL()))
		return "#proxy=" + hex.EncodeToString(digest[:])
	}
	return ""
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
		if account != nil {
			byID[account.ID] = account
		}
	}
	items := make([]BalanceResponse, len(ids))
	for i, id := range ids {
		if account := byID[id]; account != nil {
			items[i] = m.listBalance(account)
		} else {
			items[i] = localBalance(account, balanceStatusFailed, "unknown", "account lookup failed").forAccount(id)
		}
	}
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

// lookupRate caches historical observations and optional public comparisons. These values are not wallet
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
	key, ok := financeCacheKey(validatedRoot, apiKey, account)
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
			ttl = max(rateUnavailableTTL, value.retryAfter)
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

func (m *Module) requestWithLimit(ctx context.Context, endpoint string, headers map[string]string, account *service.Account, limit int64) ([]byte, int, time.Duration, error) {
	if _, err := m.validateURL(endpoint); err != nil {
		return nil, 0, 0, fmt.Errorf("upstream finance endpoint is not allowed")
	}
	select {
	case m.requestSlots <- struct{}{}:
		defer func() { <-m.requestSlots }()
	case <-ctx.Done():
		return nil, 0, 0, ctx.Err()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, 0, err
	}
	if strings.HasSuffix(req.URL.Path, "/v1/usage") {
		// Avoid the default 30-day statistics aggregation on Sub2API.
		day := time.Now().UTC().Format(time.DateOnly)
		req.URL.RawQuery = url.Values{"days": {"1"}, "start_date": {day}, "end_date": {day}}.Encode()
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	options := httpclient.Options{Timeout: requestTimeout, ValidateResolvedIP: !m.urlPolicy.AllowPrivateHosts}
	if account != nil && account.ProxyID != nil && (account.Proxy == nil || account.Proxy.ID != *account.ProxyID) {
		return nil, 0, 0, fmt.Errorf("account proxy is unavailable")
	}
	if account != nil && account.Proxy != nil {
		options.ProxyURL = account.Proxy.URL()
	}
	shared, err := httpclient.GetClient(options)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("upstream finance HTTP client is unavailable")
	}
	client := *shared
	client.CheckRedirect = noFinanceRedirect
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("upstream request failed")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, retryDelay(resp), nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if int64(len(body)) > limit {
		return nil, resp.StatusCode, 0, fmt.Errorf("upstream response exceeds size limit")
	}
	if err != nil {
		return nil, resp.StatusCode, 0, err
	}
	return body, resp.StatusCode, 0, nil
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
	response.SubscriptionRemaining = result.SubscriptionRemaining
	response.SubscriptionUnlimited = result.SubscriptionUnlimited
	if upstream == "newapi" && result.Status == balanceStatusUnavailable {
		response.Reason = "wallet_not_exposed"
	}
	return response
}
