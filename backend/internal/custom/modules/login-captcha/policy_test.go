//go:build unit

package logincaptcha_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	logincaptcha "github.com/Wei-Shaw/sub2api/internal/custom/modules/login-captcha"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type settingsRepo struct {
	service.SettingRepository
	values map[string]string
}

func (r settingsRepo) GetValue(_ context.Context, key string) (string, error) {
	if value, ok := r.values[key]; ok {
		return value, nil
	}
	return "", service.ErrSettingNotFound
}

func (r settingsRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	values := make(map[string]string)
	for _, key := range keys {
		if value, ok := r.values[key]; ok {
			values[key] = value
		}
	}
	return values, nil
}

type usersRepo struct{ service.UserRepository }

func (usersRepo) GetByEmail(context.Context, string) (*service.User, error) {
	return nil, service.ErrUserNotFound
}

func authHandler(values map[string]string, configure bool) *handler.AuthHandler {
	cfg := &config.Config{}
	cfg.Server.Mode = "release"
	cfg.Turnstile.Required = true
	settings := service.NewSettingService(settingsRepo{values: values}, cfg)
	turnstile := service.NewTurnstileService(settings, nil)
	auth := service.NewAuthService(nil, usersRepo{}, nil, nil, cfg, settings, nil, turnstile, nil, nil, nil, nil, nil)
	if configure {
		logincaptcha.Configure(auth)
	}
	return handler.NewAuthHandler(cfg, auth, nil, settings, nil, nil, nil, nil)
}

func invoke(t *testing.T, h *handler.AuthHandler, register bool) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if register {
		r.POST("/auth", h.Register)
	} else {
		r.POST("/auth", h.Login)
	}
	req := httptest.NewRequest(http.MethodPost, "/auth", strings.NewReader(`{"email":"missing@example.com","password":"incorrect-password"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestLoginSkipsCloudflareButStillChecksCredentials(t *testing.T) {
	h := authHandler(map[string]string{
		service.SettingKeyTurnstileEnabled:   "true",
		service.SettingKeyTurnstileSecretKey: "test-secret",
	}, true)
	w := invoke(t, h, false)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Contains(t, w.Body.String(), "INVALID_CREDENTIALS")
	require.NotContains(t, w.Body.String(), "TURNSTILE")
}

func TestRegistrationAndUnmountedLoginStillRequireCloudflare(t *testing.T) {
	values := map[string]string{
		service.SettingKeyTurnstileEnabled:   "true",
		service.SettingKeyTurnstileSecretKey: "test-secret",
	}
	for _, tc := range []struct{ configure, register bool }{{true, true}, {false, false}} {
		w := invoke(t, authHandler(values, tc.configure), tc.register)
		require.Equal(t, http.StatusBadRequest, w.Code)
		require.Contains(t, w.Body.String(), "TURNSTILE_VERIFICATION_FAILED")
	}
}

func TestLoginRetainsOtherConfiguredCaptchaProviders(t *testing.T) {
	for _, key := range []string{service.SettingKeyTencentCaptchaEnabled, service.SettingKeyAliyunCaptchaEnabled} {
		w := invoke(t, authHandler(map[string]string{key: "true"}, true), false)
		require.NotEqual(t, http.StatusUnauthorized, w.Code)
		require.Contains(t, w.Body.String(), "CAPTCHA")
	}
}
