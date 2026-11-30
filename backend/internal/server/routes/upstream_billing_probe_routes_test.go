//go:build unit

package routes

import (
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUpstreamBillingAccountRoutesAreRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	account := adminhandler.NewAccountHandler(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	stepUp := servermiddleware.StepUpAuthMiddleware(func(c *gin.Context) { c.Next() })
	registerAccountRoutes(router.Group("/api/v1/admin"), &handler.Handlers{Admin: &handler.AdminHandlers{Account: account}}, stepUp)
	routes := make(map[string]bool)
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = true
	}

	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/upstream-billing-rates"},
		{http.MethodGet, "/upstream-billing-probe/settings"},
		{http.MethodPut, "/upstream-billing-probe/settings"},
		{http.MethodPost, "/upstream-billing-probe/batch"},
		{http.MethodPost, "/upstream-billing-probe/group-preview"},
		{http.MethodPut, "/:id/upstream-billing-probe"},
		{http.MethodPost, "/:id/upstream-billing-probe"},
	} {
		t.Run(route.method+route.path, func(t *testing.T) {
			require.True(t, routes[route.method+" /api/v1/admin/accounts"+route.path])
		})
	}
}
