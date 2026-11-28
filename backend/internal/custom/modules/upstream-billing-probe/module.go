package upstreambillingprobe

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// Module owns the administrator API and lifecycle for upstream billing probes.
type Module struct {
	Probe *UpstreamBillingProbeService
	rates RatePageReader
}

type RatePageReader interface {
	ListAccounts(ctx context.Context, page, pageSize int, platform, accountType, status, search string, groupID int64, privacyMode, sortBy, sortOrder string) ([]Account, int64, error)
}

func NewModule(probe *UpstreamBillingProbeService, rates RatePageReader) *Module {
	return &Module{Probe: probe, rates: rates}
}

func (m *Module) Start() {
	if m != nil && m.Probe != nil {
		m.Probe.Start()
	}
}
func (m *Module) Stop() {
	if m != nil && m.Probe != nil {
		m.Probe.Stop()
	}
}

// RegisterRoutes installs the historical account billing probe paths on the
// existing authenticated/audited admin group without changing their contract.
func (m *Module) RegisterRoutes(admin *gin.RouterGroup) {
	if m == nil || m.Probe == nil || admin == nil {
		return
	}
	accounts := admin.Group("/accounts")
	accounts.GET("/upstream-billing-rates", m.getRates)
	accounts.GET("/upstream-billing-probe/settings", m.getSettings)
	accounts.PUT("/upstream-billing-probe/settings", m.updateSettings)
	accounts.POST("/upstream-billing-probe/batch", m.probeBatch)
	accounts.PUT("/:id/upstream-billing-probe", m.setEnabled)
	accounts.POST("/:id/upstream-billing-probe", m.probeOne)
}

type probeEnabledRequest struct {
	Enabled *bool `json:"enabled" binding:"required"`
}
type probeBatchRequest struct {
	AccountIDs []int64 `json:"account_ids" binding:"required"`
}
type ratesResponse struct {
	Items    []UpstreamBillingRateSnapshotItem `json:"items"`
	Total    int64                             `json:"total"`
	Page     int                               `json:"page"`
	PageSize int                               `json:"page_size"`
}

func (m *Module) getSettings(c *gin.Context) {
	settings, err := m.Probe.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

func (m *Module) updateSettings(c *gin.Context) {
	var req Settings
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := m.Probe.UpdateSettings(c.Request.Context(), &req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	settings, err := m.Probe.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

func (m *Module) setEnabled(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	var req probeEnabledRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := m.Probe.SetAccountEnabled(c.Request.Context(), id, *req.Enabled); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"account_id": id, "enabled": *req.Enabled})
}

func (m *Module) probeOne(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	snapshot, err := m.Probe.ProbeAccount(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, UpstreamBillingProbeResult{AccountID: id, Snapshot: snapshot})
}

func (m *Module) probeBatch(c *gin.Context) {
	var req probeBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if len(req.AccountIDs) == 0 || len(req.AccountIDs) > UpstreamBillingProbeMaxBatchSize {
		response.BadRequest(c, "account_ids must contain between 1 and 20 items")
		return
	}
	seen := make(map[int64]struct{}, len(req.AccountIDs))
	accountIDs := make([]int64, 0, len(req.AccountIDs))
	for _, accountID := range req.AccountIDs {
		if accountID <= 0 {
			response.BadRequest(c, "account_ids must contain positive IDs")
			return
		}
		if _, exists := seen[accountID]; exists {
			continue
		}
		seen[accountID] = struct{}{}
		accountIDs = append(accountIDs, accountID)
	}
	response.Success(c, gin.H{"results": m.Probe.ProbeAccounts(c.Request.Context(), accountIDs)})
}

func (m *Module) getRates(c *gin.Context) {
	if m.rates == nil {
		response.Error(c, http.StatusServiceUnavailable, "account service unavailable")
		return
	}
	page, pageSize := response.ParsePagination(c)
	platform, accountType, status := c.Query("platform"), c.Query("type"), c.Query("status")
	search := strings.TrimSpace(c.Query("search"))
	if len(search) > 100 {
		search = search[:100]
	}
	privacyMode := strings.TrimSpace(c.Query("privacy_mode"))
	sortBy, sortOrder := c.DefaultQuery("sort_by", "name"), c.DefaultQuery("sort_order", "asc")
	var groupID int64
	if q := c.Query("group"); q != "" {
		if q == "ungrouped" || q == "-1" {
			groupID = service.AccountListGroupUngrouped
		} else {
			parsed, err := strconv.ParseInt(q, 10, 64)
			if err != nil || parsed < 0 {
				response.BadRequest(c, "invalid group filter")
				return
			}
			groupID = parsed
		}
		if groupID < 0 && groupID != service.AccountListGroupUngrouped {
			response.BadRequest(c, "invalid group filter")
			return
		}
	}
	accounts, total, err := m.rates.ListAccounts(c.Request.Context(), page, pageSize, platform, accountType, status, search, groupID, privacyMode, sortBy, sortOrder)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	payload := ratesResponse{Items: BuildUpstreamBillingRateSnapshotItems(accounts), Total: total, Page: page, PageSize: pageSize}
	c.Header("Cache-Control", "private, no-cache")
	if raw, marshalErr := json.Marshal(payload); marshalErr == nil {
		sum := sha256.Sum256(raw)
		etag := "\"" + hex.EncodeToString(sum[:]) + "\""
		c.Header("ETag", etag)
		if ifNoneMatchMatched(c.GetHeader("If-None-Match"), etag) {
			c.Status(http.StatusNotModified)
			return
		}
	}
	response.Success(c, payload)
}

func ifNoneMatchMatched(header, etag string) bool {
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" || candidate == etag || strings.TrimPrefix(candidate, "W/") == etag {
			return true
		}
	}
	return false
}
