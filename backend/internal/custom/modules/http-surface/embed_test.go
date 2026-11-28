//go:build embed

package httpsurface_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/web"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type injectionSettings struct{}

func (injectionSettings) GetPublicSettingsForInjection(context.Context) (any, error) {
	return map[string]any{"site_name": "DaiGua", "registration_enabled": true}, nil
}

func TestHTTPSurfaceRunsBeforeEmbeddedSPAFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)
	frontend, err := web.NewFrontendServer(injectionSettings{})
	require.NoError(t, err)
	r := gin.New()
	r.Use(frontend.Middleware())
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/v1/models", gin.HandlerFunc(middleware.NewAPIKeyAuthMiddleware(nil, nil, &config.Config{})))
	h := server.ProvideHTTPServer(&config.Config{}, r).Handler

	redirect := request(t, h, http.MethodGet, "/Login/")
	require.Equal(t, 301, redirect.Code)
	require.Equal(t, "/login", redirect.Header().Get("Location"))
	page := request(t, h, http.MethodGet, "/login")
	require.Equal(t, 200, page.Code)
	require.Contains(t, page.Header().Get("Content-Type"), "text/html")
	require.Contains(t, page.Body.String(), "DaiGua")
	icon := request(t, h, http.MethodGet, "/favicon.ico")
	require.Equal(t, http.StatusFound, icon.Code)
	require.Equal(t, "/custom/brand-identity/logo.svg", icon.Header().Get("Location"))
	require.Equal(t, 404, request(t, h, http.MethodGet, "/sitemap.xml").Code)
	require.Equal(t, 401, request(t, h, http.MethodHead, "/v1/models").Code)
	require.Equal(t, 200, request(t, h, http.MethodHead, "/health").Code)
}
