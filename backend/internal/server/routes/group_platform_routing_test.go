package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestEnabledConcreteGroupRoutesTextByModel(t *testing.T) {
	group := &service.Group{ID: 42, Platform: service.PlatformGemini}
	key := &service.APIKey{GroupID: &group.ID, Group: group}
	resolver := service.NewCompositeRouteResolver(nil)
	enabled := true
	resolver.SetGroupRoutingPolicy(func(_ context.Context, id int64) bool {
		return enabled && id == 42
	})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), key)
		c.Next()
	}, middleware.GroupModelAllowlist(), compositeTargetPlatformMiddleware(resolver))
	report := func(c *gin.Context) {
		authenticatedKey, ok := middleware.GetAPIKeyFromContext(c)
		require.True(t, ok)
		require.Same(t, key, authenticatedKey)
		require.Equal(t, service.PlatformGemini, authenticatedKey.Group.Platform)
		c.String(http.StatusOK, "%s/%s", getGroupPlatform(c),
			service.QuotaPlatform(c.Request.Context(), authenticatedKey))
	}
	router.POST("/v1/responses", report)
	router.POST("/chat/completions", report)
	router.POST("/v1/images/generations", report)
	router.POST("/v1beta/models/*modelAction", compositeGeminiTargetPlatformMiddleware(resolver), report)

	for _, tc := range []struct {
		name, endpoint, body, want string
		enabled                    bool
	}{
		{"GPT", "/v1/responses", `{"model":"gpt-5"}`, "openai/openai", true},
		{"alias endpoint", "/chat/completions", `{"model":"gpt-5"}`, "openai/openai", true},
		{"native Gemini", "/v1beta/models/gemini-2.5-pro:generateContent", `{}`, "gemini/gemini", true},
		{"native alias", "/v1/responses", `{"model":"native-alias"}`, "gemini/gemini", true},
		{"image entitlement stays native", "/v1/images/generations", `{"model":"gpt-image-1"}`, "gemini/gemini", true},
		{"disabled", "/v1/responses", `{"model":"gpt-5"}`, "gemini/gemini", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enabled = tc.enabled
			req := httptest.NewRequest(http.MethodPost, tc.endpoint, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			out := httptest.NewRecorder()
			router.ServeHTTP(out, req)
			require.Equal(t, http.StatusOK, out.Code)
			require.Equal(t, tc.want, out.Body.String())
		})
	}

	t.Run("explicit provider route remains authoritative", func(t *testing.T) {
		enabled = true
		req := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{"model":"gpt-5"}`))
		req = req.WithContext(context.WithValue(req.Context(), ctxkey.ForcePlatform, service.PlatformGemini))
		req.Header.Set("Content-Type", "application/json")
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		require.Equal(t, "gemini/gemini", out.Body.String())
	})

	t.Run("group model allowlist still denies GPT", func(t *testing.T) {
		enabled = true
		group.ModelAllowlist = service.GroupModelAllowlist{Enabled: true, Models: []string{"gemini-2.5-pro"}}
		req := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{"model":"gpt-5"}`))
		req.Header.Set("Content-Type", "application/json")
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		require.Equal(t, http.StatusNotFound, out.Code)
		require.Contains(t, out.Body.String(), "gpt-5")
	})
}
