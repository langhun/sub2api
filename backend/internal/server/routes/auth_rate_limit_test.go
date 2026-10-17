package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func newAuthRoutesTestRouter(redisClient *redis.Client) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")

	RegisterAuthRoutes(
		v1,
		&handler.Handlers{
			Auth:    &handler.AuthHandler{},
			Setting: &handler.SettingHandler{},
		},
		servermiddleware.JWTAuthMiddleware(func(c *gin.Context) {
			c.Next()
		}),
		servermiddleware.AuditLogMiddleware(func(c *gin.Context) {
			c.Next()
		}),
		redisClient,
		nil,
		nil,
	)

	return router
}

func TestAuthRoutesRateLimitFailCloseWhenRedisUnavailable(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:1",
		DialTimeout:  50 * time.Millisecond,
		ReadTimeout:  50 * time.Millisecond,
		WriteTimeout: 50 * time.Millisecond,
	})
	t.Cleanup(func() {
		_ = rdb.Close()
	})

	router := newAuthRoutesTestRouter(rdb)
	paths := []string{
		"/api/v1/auth/register",
		"/api/v1/auth/login",
		"/api/v1/auth/login/2fa",
		"/api/v1/auth/send-verify-code",
		"/api/v1/auth/oauth/pending/send-verify-code",
	}

	for _, path := range paths {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "203.0.113.10:12345"

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusTooManyRequests, w.Code, "path=%s", path)
		require.Contains(t, w.Body.String(), "rate limit exceeded", "path=%s", path)
	}
}

func TestAuthRegistrationMetadataUsesTrustedClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		name           string
		trustForwarded bool
		trustedProxies []string
		remoteAddr     string
		headers        map[string]string
		wantIP         string
	}{
		{
			name:       "ignores spoofed forwarding headers without compatibility mode",
			remoteAddr: "203.0.113.20:4321",
			headers: map[string]string{
				"CF-Connecting-IP": "1.1.1.1",
				"X-Real-IP":        "1.2.3.4",
				"X-Forwarded-For":  "8.8.8.8",
			},
			wantIP: "203.0.113.20",
		},
		{
			name:           "uses configured trusted proxy chain",
			trustedProxies: []string{"127.0.0.1"},
			remoteAddr:     "127.0.0.1:4321",
			headers: map[string]string{
				"X-Forwarded-For": "8.8.8.8",
			},
			wantIP: "8.8.8.8",
		},
		{
			name:           "ignores forwarded headers even when compatibility mode is enabled",
			trustForwarded: true,
			remoteAddr:     "203.0.113.20:4321",
			headers: map[string]string{
				"X-Real-IP": "1.2.3.4",
			},
			wantIP: "203.0.113.20",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.SetTrustForwardedIPForAPIKeyACL(tc.trustForwarded)
			router := gin.New()
			require.NoError(t, router.SetTrustedProxies(tc.trustedProxies))
			router.Use(servermiddleware.SessionBindingContext(cfg))

			var metadata service.RegistrationClientMetadata
			var auditIP string
			auditLog := servermiddleware.AuditLogMiddleware(func(c *gin.Context) {
				c.Next()
				metadata = service.RegistrationClientMetadataFromContext(c.Request.Context())
				auditIP = ip.GetTrustedClientIP(c)
			})

			RegisterAuthRoutes(
				router.Group("/api/v1"),
				&handler.Handlers{Auth: &handler.AuthHandler{}},
				servermiddleware.JWTAuthMiddleware(func(c *gin.Context) { c.Next() }),
				auditLog,
				nil,
				nil,
				nil,
			)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", strings.NewReader(`{}`))
			req.Header.Set("Content-Type", "application/json")
			for name, value := range tc.headers {
				req.Header.Set(name, value)
			}
			req.RemoteAddr = tc.remoteAddr
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			require.Equal(t, http.StatusOK, recorder.Code)
			require.Equal(t, tc.wantIP, auditIP)
			require.Equal(t, auditIP, metadata.ClientIP)
		})
	}
}
