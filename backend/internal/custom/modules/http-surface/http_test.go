package httpsurface_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func surfaceHandler() http.Handler {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/v1/models", gin.HandlerFunc(middleware.NewAPIKeyAuthMiddleware(nil, nil, &config.Config{})))
	r.NoRoute(func(c *gin.Context) {
		c.Data(200, "text/html; charset=utf-8", []byte("<html>SPA</html>"))
	})
	return server.ProvideHTTPServer(&config.Config{}, r).Handler
}

func request(t *testing.T, h http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, target, nil))
	return w
}

func TestKnownPageAddressesRedirectWithoutChangingParameters(t *testing.T) {
	h := surfaceHandler()
	for _, tc := range []struct{ path, want string }{
		{"/Login/", "/login"},
		{"/login/", "/login"},
		{"/Dino", "/dino"},
		{"/Admin/Users/?q=A%2FB", "/admin/users?q=A%2FB"},
		{"/AUTH/OAUTH/CALLBACK/", "/auth/oauth/callback"},
		{"/DOCS/BATCH-IMAGE/", "/docs/batch-image"},
		{"/Legal/TermsV2/", "/legal/TermsV2"},
		{"/DOCS/OpenAI/", "/docs/OpenAI"},
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			t.Run(method+" "+tc.path, func(t *testing.T) {
				w := request(t, h, method, tc.path)
				require.Equal(t, 301, w.Code)
				require.Equal(t, tc.want, w.Header().Get("Location"))
			})
		}
	}
}

func TestCanonicalPagesAndSensitiveOrUnknownPathsAreNotRewritten(t *testing.T) {
	h := surfaceHandler()
	for _, path := range []string{
		"/login", "/dino", "/legal/TermsV2", "/v1/models/ModelABC",
		"/api/v1/Accounts/", "/custom/brand-identity/Logo.svg", "/UnknownPage/",
		"//external.example/login", "/%2Fexternal.example/login",
	} {
		w := request(t, h, http.MethodGet, path)
		require.Empty(t, w.Header().Get("Location"), path)
	}
	w := request(t, h, http.MethodPost, "/Login/")
	require.Empty(t, w.Header().Get("Location"))
}

func TestHeadHealthAndModelsUseGetStatusAndHeadersWithoutBody(t *testing.T) {
	h := surfaceHandler()
	for _, path := range []string{"/health", "/v1/models"} {
		get := request(t, h, http.MethodGet, path)
		head := request(t, h, http.MethodHead, path)
		require.Equal(t, get.Code, head.Code, path)
		require.Equal(t, get.Header().Get("Content-Type"), head.Header().Get("Content-Type"), path)
		require.Empty(t, head.Body.String(), path)
	}
}

func TestUnrelatedHeadHandlersKeepWriterCapabilitiesAndMethod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.HEAD("/sentinel", func(c *gin.Context) {
		require.Equal(t, http.MethodHead, c.Request.Method)
		c.Status(http.StatusAccepted)
		c.Writer.Flush()
	})
	h := server.ProvideHTTPServer(&config.Config{}, r).Handler
	require.Equal(t, http.StatusAccepted, request(t, h, http.MethodHead, "/sentinel").Code)
}

func TestModelsSlashRedirectPreservesAuthenticationErrorContract(t *testing.T) {
	h := surfaceHandler()
	slash := request(t, h, http.MethodGet, "/v1/models/")
	require.Equal(t, 301, slash.Code)
	require.Equal(t, "/v1/models", slash.Header().Get("Location"))
	direct := request(t, h, http.MethodGet, "/v1/models")
	followed := request(t, h, http.MethodGet, slash.Header().Get("Location"))
	require.Equal(t, 401, followed.Code)
	require.Equal(t, direct.Body.String(), followed.Body.String())
	var body map[string]any
	require.NoError(t, json.Unmarshal(followed.Body.Bytes(), &body))
	require.Equal(t, "API_KEY_REQUIRED", body["code"])
	require.NotEmpty(t, body["message"])
	require.NotContains(t, body, "error")
}

func TestDiscoveryResourcesNeverReturnSPAFallback(t *testing.T) {
	h := surfaceHandler()
	for _, path := range []string{"/logo.svg", "/favicon.ico"} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			w := request(t, h, method, path)
			require.Equal(t, http.StatusFound, w.Code, method+" "+path)
			require.Equal(t, "/custom/brand-identity/logo.svg", w.Header().Get("Location"), method+" "+path)
			require.Equal(t, "no-store", w.Header().Get("Cache-Control"), method+" "+path)
			if method == http.MethodHead {
				require.Empty(t, w.Body.String(), method+" "+path)
			}
		}
	}

	sitemap := request(t, h, http.MethodGet, "/sitemap.xml")
	require.Equal(t, 404, sitemap.Code)
	require.Equal(t, "application/xml; charset=utf-8", sitemap.Header().Get("Content-Type"))
	require.NotContains(t, sitemap.Body.String(), "<html")

	robots := request(t, h, http.MethodGet, "/robots.txt")
	require.Equal(t, "text/plain; charset=utf-8", robots.Header().Get("Content-Type"))
	require.Contains(t, robots.Body.String(), "Disallow: /api/")
	require.Contains(t, robots.Body.String(), "Disallow: /admin")
	require.NotContains(t, robots.Body.String(), "Allow: /")
	for _, path := range []string{"/favicon.ico", "/sitemap.xml", "/robots.txt"} {
		head := request(t, h, http.MethodHead, path)
		want := 200
		if path == "/favicon.ico" {
			want = http.StatusFound
		} else if path == "/sitemap.xml" {
			want = 404
		}
		require.Equal(t, want, head.Code)
		require.Empty(t, head.Body.String())
	}
}
