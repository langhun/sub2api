package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

type giftBalanceHandlerStub struct {
	service.AdminService
	service.AdminGiftBalanceService
	recharge func(int64, string, string, decimal.Decimal, decimal.Decimal) (*service.User, error)
}

func (s giftBalanceHandlerStub) RechargeWithGift(_ context.Context, id int64, actor, key string, amount, gift decimal.Decimal, _ string) (*service.User, error) {
	return s.recharge(id, actor, key, amount, gift)
}

func TestUpdateBalanceGiftKeepsExactAmountAndScopedResponse(t *testing.T) {
	previous := service.DefaultIdempotencyCoordinator()
	service.SetDefaultIdempotencyCoordinator(nil)
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(previous) })
	called := 0
	h := &UserHandler{adminService: giftBalanceHandlerStub{recharge: func(id int64, actor, key string, amount, gift decimal.Decimal) (*service.User, error) {
		called++
		require.Equal(t, int64(12), id)
		require.Equal(t, "admin-key:scoped-test", actor)
		require.Equal(t, "gift-recharge", key)
		require.Equal(t, "100.000000000000000001", amount.String())
		require.Equal(t, "20", gift.String())
		return &service.User{ID: id, Email: "private@example.test", Balance: 120}, nil
	}}}
	router := gin.New()
	router.POST("/admin/users/:id/balance", func(c *gin.Context) {
		c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{KeyID: "scoped-test"}))
		h.UpdateBalance(c)
	})
	request := func(body, key string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/admin/users/12/balance", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	const body = `{"balance":"100.000000000000000001","bonus_amount":"20","operation":"add"}`
	require.Equal(t, http.StatusBadRequest, request(body, "").Code)
	require.Equal(t, http.StatusBadRequest, request(strings.Replace(body, `"add"`, `"subtract"`, 1), "gift-recharge").Code)
	result := request(body, "gift-recharge")
	require.Equal(t, http.StatusOK, result.Code)
	require.Contains(t, result.Body.String(), `"data":{"id":12}`)
	require.NotContains(t, result.Body.String(), "private@example.test")
	require.Equal(t, 1, called)
}
