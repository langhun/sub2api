package smartrouting

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func TestRoutingMetricsRouteRequiresAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name       string
		role       string
		statusCode int
	}{
		{name: "user forbidden", role: service.RoleUser, statusCode: http.StatusForbidden},
		{name: "admin allowed", role: service.RoleAdmin, statusCode: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			authenticated := router.Group("/api/v1", func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyUserRole), tc.role)
				c.Next()
			})
			(&Module{metrics: &routingMetrics{}}).RegisterRoutes(authenticated)

			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/routing/metrics", nil)
			router.ServeHTTP(response, request)

			if response.Code != tc.statusCode {
				t.Fatalf("GET /routing/metrics status = %d, want %d; body=%s", response.Code, tc.statusCode, response.Body.String())
			}
		})
	}
}
