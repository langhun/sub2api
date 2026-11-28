package upstreambillingprobe

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type probeRatesReaderStub struct{ accounts []service.Account }

func (s probeRatesReaderStub) ListAccounts(_ context.Context, _, _ int, _, _, _, _ string, _ int64, _, _, _ string) ([]service.Account, int64, error) {
	return s.accounts, int64(len(s.accounts)), nil
}

func setupProbeModuleRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	module := NewModule(NewUpstreamBillingProbeService(nil, nil, nil), nil)
	router := gin.New()
	module.RegisterRoutes(router.Group("/admin"))
	return router
}

func TestProbeModuleGetSettingsReturnsDefaultsAtLegacyPath(t *testing.T) {
	router := setupProbeModuleRouter()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/accounts/upstream-billing-probe/settings", nil))

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Data Settings `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Data.Enabled)
	require.Equal(t, 30, response.Data.IntervalMinutes)
}

func TestProbeModuleBatchValidatesIDsAtLegacyPath(t *testing.T) {
	router := setupProbeModuleRouter()
	for _, body := range []string{`{"account_ids":[]}`, `{"account_ids":[0]}`} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/admin/accounts/upstream-billing-probe/batch", bytes.NewBufferString(body))
		request.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(recorder, request)
		require.Equal(t, http.StatusBadRequest, recorder.Code)
	}
}

func TestProbeModuleSetEnabledValidatesIDAndValueAtLegacyPath(t *testing.T) {
	router := setupProbeModuleRouter()
	for _, tc := range []struct{ path, body string }{
		{"/admin/accounts/not-an-id/upstream-billing-probe", `{"enabled":true}`},
		{"/admin/accounts/1/upstream-billing-probe", `{}`},
	} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPut, tc.path, bytes.NewBufferString(tc.body))
		request.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(recorder, request)
		require.Equal(t, http.StatusBadRequest, recorder.Code)
	}
}

func TestProbeModuleRatesPreservesETagNotModifiedAtLegacyPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	module := NewModule(NewUpstreamBillingProbeService(nil, nil, nil), probeRatesReaderStub{})
	router := gin.New()
	module.RegisterRoutes(router.Group("/admin"))
	first := httptest.NewRecorder()
	router.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/admin/accounts/upstream-billing-rates", nil))
	require.Equal(t, http.StatusOK, first.Code)
	etag := first.Header().Get("ETag")
	require.NotEmpty(t, etag)
	require.Equal(t, "private, no-cache", first.Header().Get("Cache-Control"))

	second := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/admin/accounts/upstream-billing-rates", nil)
	request.Header.Set("If-None-Match", etag)
	router.ServeHTTP(second, request)
	require.Equal(t, http.StatusNotModified, second.Code)
}
