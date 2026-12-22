package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

func (h *UserHandler) giftBalanceService(c *gin.Context) (service.AdminGiftBalanceService, bool) {
	svc, ok := h.adminService.(service.AdminGiftBalanceService)
	if !ok {
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("GIFT_STATS_UNAVAILABLE", "gift statistics are unavailable"))
	}
	return svc, ok
}

func giftRequestKey(c *gin.Context) (string, bool) {
	key, err := service.NormalizeIdempotencyKey(c.GetHeader("Idempotency-Key"))
	if err == nil && key == "" {
		err = service.ErrIdempotencyKeyRequired
	}
	if err != nil {
		response.ErrorFrom(c, err)
		return "", false
	}
	return key, true
}

func giftActor(c *gin.Context) string {
	if principal := adminaccess.FromContext(c.Request.Context()); principal != nil {
		return "admin-key:" + principal.KeyID
	}
	return adminActorScope(c)
}

func decimalGiftAmount(value json.Number) (decimal.Decimal, error) {
	if len(value) == 0 || len(value) > 64 {
		return decimal.Zero, fmt.Errorf("invalid amount")
	}
	return decimal.NewFromString(value.String())
}

var giftReportZone = time.FixedZone("UTC+08:00", 8*60*60)

func giftStatisticsFilter(c *gin.Context) (service.GiftStatisticsFilter, bool) {
	page, limit := response.ParsePagination(c)
	if page > 100000 || len(c.Query("search")) > 200 {
		response.BadRequest(c, "Invalid statistics pagination or search")
		return service.GiftStatisticsFilter{}, false
	}
	filter := service.GiftStatisticsFilter{Source: c.Query("source"), Search: c.Query("search"), Offset: (page - 1) * limit, Limit: limit}
	switch filter.Source {
	case "", "normal", "luck", "online", "admin", "blindbox":
	default:
		response.BadRequest(c, "Invalid gift source")
		return filter, false
	}
	for _, bound := range []struct {
		name string
		days int
		dest **time.Time
	}{{"from", 0, &filter.From}, {"to", 1, &filter.Before}} {
		if value := c.Query(bound.name); value != "" {
			date, err := time.ParseInLocation(time.DateOnly, value, giftReportZone)
			if err != nil || date.Year() < 1 {
				response.BadRequest(c, "Use YYYY-MM-DD for the report date range")
				return filter, false
			}
			date = date.AddDate(0, 0, bound.days)
			*bound.dest = &date
		}
	}
	if filter.From != nil && filter.Before != nil && !filter.From.Before(*filter.Before) {
		response.BadRequest(c, "Invalid report date range")
		return filter, false
	}
	return filter, true
}

func (h *UserHandler) GetGiftStatistics(c *gin.Context) {
	filter, ok := giftStatisticsFilter(c)
	if !ok {
		return
	}
	svc, ok := h.giftBalanceService(c)
	if !ok {
		return
	}
	stats, err := svc.GetGiftStatistics(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, json.RawMessage(stats))
}

func (h *UserHandler) GetUserGiftStatistics(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || userID <= 0 {
		response.BadRequest(c, "Invalid user ID")
		return
	}
	filter, ok := giftStatisticsFilter(c)
	if !ok {
		return
	}
	svc, ok := h.giftBalanceService(c)
	if !ok {
		return
	}
	stats, err := svc.GetUserGiftStatistics(c.Request.Context(), userID, filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, json.RawMessage(stats))
}

func (h *UserHandler) ReverseRechargeGift(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid gift ID")
		return
	}
	var req struct {
		Amount json.Number `json:"amount" binding:"required"`
		Notes  string      `json:"notes" binding:"required,max=200"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid gift reversal")
		return
	}
	amount, err := decimalGiftAmount(req.Amount)
	if err != nil {
		response.BadRequest(c, "Invalid reversal amount")
		return
	}
	key, ok := giftRequestKey(c)
	if !ok {
		return
	}
	svc, ok := h.giftBalanceService(c)
	if !ok {
		return
	}
	payload := struct {
		ID     int64       `json:"id"`
		Amount json.Number `json:"amount"`
		Notes  string      `json:"notes"`
	}{id, req.Amount, req.Notes}
	executeAdminIdempotentJSON(c, "admin.gift_statistics.reverse", payload, service.DefaultWriteIdempotencyTTL(), func(ctx context.Context) (any, error) {
		if err := svc.ReverseRechargeGift(ctx, id, giftActor(c), key, amount, req.Notes); err != nil {
			return nil, err
		}
		return gin.H{"id": id}, nil
	})
}
