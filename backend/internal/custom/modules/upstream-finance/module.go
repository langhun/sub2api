package upstreamfinance

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/sync/singleflight"
)

const (
	cacheTTL       = 2 * time.Minute
	maxBodyBytes   = 256 * 1024
	requestTimeout = 12 * time.Second
)

type AccountStore interface {
	GetByID(context.Context, int64) (*service.Account, error)
}

type Module struct {
	accounts AccountStore
	client   *http.Client
	mu       sync.Mutex
	cache    map[string]cachedBalance
	flight   singleflight.Group
}

type cachedBalance struct {
	value     BalanceResponse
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
	UpdatedAt        time.Time `json:"updated_at"`
	MultiplierStatus string    `json:"multiplier_status"`
	Multiplier       *float64  `json:"multiplier,omitempty"`
	Message          string    `json:"message,omitempty"`
}

func NewModule(accounts AccountStore) *Module {
	return &Module{accounts: accounts, client: &http.Client{Timeout: requestTimeout}, cache: make(map[string]cachedBalance)}
}

func (m *Module) RegisterRoutes(admin *gin.RouterGroup) {
	if m == nil || admin == nil {
		return
	}
	group := admin.Group("/upstream-finance")
	group.GET("/accounts/:id/balance", m.getBalance)
	group.GET("/balances", m.getBalances)
}

func (m *Module) getBalances(c *gin.Context) {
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
	items := make([]BalanceResponse, 0, len(ids))
	for _, id := range ids {
		item, err := m.lookup(c.Request.Context(), id, false)
		if err != nil {
			item = BalanceResponse{AccountID: id, Status: "failed", MultiplierStatus: "not_exposed", Message: err.Error(), UpdatedAt: time.Now()}
		}
		items = append(items, item)
	}
	response.Success(c, gin.H{"items": items})
}

func (m *Module) getBalance(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, infraerrors.BadRequest("UPSTREAM_FINANCE_ACCOUNT_ID_INVALID", "invalid account id"))
		return
	}
	item, err := m.lookup(c.Request.Context(), id, c.Query("refresh") == "1")
	if err != nil {
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("UPSTREAM_FINANCE_LOOKUP_FAILED", err.Error()))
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
	if account.Type != service.AccountTypeAPIKey || account.ParentAccountID != nil {
		return BalanceResponse{AccountID: account.ID, Status: "unavailable", Upstream: "unsupported", MultiplierStatus: "not_exposed", Message: "only primary API key accounts are supported", UpdatedAt: time.Now()}, nil
	}
	apiKey := strings.TrimSpace(account.GetCredential("api_key"))
	base := normalizeUpstreamBase(account.GetBaseURL())
	if apiKey == "" || base == "" {
		return BalanceResponse{AccountID: account.ID, Status: "unavailable", Upstream: "unsupported", MultiplierStatus: "not_exposed", Message: "account base URL or API key is missing", UpdatedAt: time.Now()}, nil
	}
	key := normalizeUpstreamKey(base, apiKey)
	m.mu.Lock()
	if !force {
		if cached, ok := m.cache[key]; ok && time.Now().Before(cached.expiresAt) {
			value := cached.value
			value.AccountID = account.ID
			m.mu.Unlock()
			return value, nil
		}
	}
	m.mu.Unlock()

	result, err, _ := m.flight.Do(key, func() (any, error) {
		m.mu.Lock()
		if !force {
			if cached, ok := m.cache[key]; ok && time.Now().Before(cached.expiresAt) {
				m.mu.Unlock()
				return cached.value, nil
			}
		}
		m.mu.Unlock()
		value, fetchErr := m.fetch(ctx, account, base, apiKey)
		if fetchErr != nil {
			return BalanceResponse{}, fetchErr
		}
		m.mu.Lock()
		m.cache[key] = cachedBalance{value: value, expiresAt: time.Now().Add(cacheTTL)}
		m.mu.Unlock()
		return value, nil
	})
	if err != nil {
		return BalanceResponse{}, err
	}
	value := result.(BalanceResponse)
	value.AccountID = account.ID
	return value, nil
}

func (m *Module) fetch(ctx context.Context, account *service.Account, base, apiKey string) (BalanceResponse, error) {
	root := strings.TrimRight(base, "/")
	headers := map[string]string{"Authorization": "Bearer " + apiKey, "Accept": "application/json"}
	if result, statusBody, ok, err := m.fetchNewAPI(ctx, root, headers, account); ok {
		if err != nil {
			return BalanceResponse{}, err
		}
		_ = statusBody
		return result, nil
	}
	return m.fetchSub2API(ctx, root, headers, account)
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

func (m *Module) fetchNewAPI(ctx context.Context, root string, headers map[string]string, account *service.Account) (BalanceResponse, []byte, bool, error) {
	endpoint := root + "/api/usage/token/"
	body, status, err := m.request(ctx, endpoint, headers, account)
	if err != nil {
		return BalanceResponse{}, nil, false, err
	}
	if status == http.StatusNotFound || status == http.StatusMethodNotAllowed {
		return BalanceResponse{}, nil, false, nil
	}
	if status < 200 || status >= 300 {
		return BalanceResponse{AccountID: account.ID, Upstream: "newapi", Status: "failed", MultiplierStatus: "not_exposed", Message: fmt.Sprintf("upstream returned HTTP %d", status), UpdatedAt: time.Now()}, nil, true, nil
	}
	statusBody, _, _ := m.request(ctx, root+"/api/status", headers, account)
	parsed, err := parseNewAPIBalance(body, statusBody)
	if err != nil {
		return BalanceResponse{}, nil, true, err
	}
	return balanceResponseFromResult(account.ID, "newapi", parsed), statusBody, true, nil
}

func (m *Module) request(ctx context.Context, endpoint string, headers map[string]string, account *service.Account) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, err
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	client := m.client
	if account != nil && account.Proxy != nil {
		proxyURL, parseErr := url.Parse(account.Proxy.URL())
		if parseErr == nil {
			transport := http.DefaultTransport.(*http.Transport).Clone()
			transport.Proxy = http.ProxyURL(proxyURL)
			client = &http.Client{Transport: transport, Timeout: requestTimeout}
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

func balanceResponseFromResult(accountID int64, upstream string, result balanceResult) BalanceResponse {
	response := BalanceResponse{AccountID: accountID, Upstream: upstream, Status: result.Status, Source: result.Source, MultiplierStatus: "not_exposed", UpdatedAt: time.Now(), Message: result.Message}
	if result.Status == balanceStatusOK || result.Source == "key_quota" {
		value := result.Amount
		response.Amount = &value
	}
	if result.RawQuota != 0 {
		value := result.RawQuota
		response.RawQuota = &value
	}
	if result.QuotaPerUnit != 0 {
		value := result.QuotaPerUnit
		response.QuotaPerUnit = &value
	}
	response.DisplayType = result.DisplayType
	response.CurrencySymbol = result.CurrencySymbol
	return response
}
