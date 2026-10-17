//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type oauthCaptchaSettingRepo struct {
	values map[string]string
}

func (r *oauthCaptchaSettingRepo) Get(context.Context, string) (*service.Setting, error) {
	return nil, service.ErrSettingNotFound
}
func (r *oauthCaptchaSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	value, ok := r.values[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return value, nil
}
func (r *oauthCaptchaSettingRepo) Set(context.Context, string, string) error { return nil }
func (r *oauthCaptchaSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	values := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := r.values[key]; ok {
			values[key] = value
		}
	}
	return values, nil
}
func (r *oauthCaptchaSettingRepo) SetMultiple(context.Context, map[string]string) error {
	return nil
}
func (r *oauthCaptchaSettingRepo) GetAll(context.Context) (map[string]string, error) {
	return r.values, nil
}
func (r *oauthCaptchaSettingRepo) Delete(context.Context, string) error { return nil }

type oauthCaptchaVerifier struct {
	calls    int
	proof    service.TencentCaptchaProof
	remoteIP string
}

func (v *oauthCaptchaVerifier) VerifyTicket(_ context.Context, _ service.TencentCaptchaCredentials, proof service.TencentCaptchaProof, remoteIP string) (*service.TencentCaptchaVerifyResponse, error) {
	v.calls++
	v.proof = proof
	v.remoteIP = remoteIP
	return &service.TencentCaptchaVerifyResponse{CaptchaCode: 1}, nil
}

func newOAuthCaptchaTestHandler(enabled bool) (*AuthHandler, *oauthCaptchaVerifier) {
	values := map[string]string{}
	if enabled {
		values = map[string]string{
			service.SettingKeyTencentCaptchaEnabled:        "true",
			service.SettingKeyTencentCaptchaAppID:          "123456789",
			service.SettingKeyTencentCaptchaAppSecretKey:   "app-secret",
			service.SettingKeyTencentCaptchaCloudSecretID:  "cloud-secret-id",
			service.SettingKeyTencentCaptchaCloudSecretKey: "cloud-secret-key",
		}
	}
	cfg := &config.Config{}
	settings := service.NewSettingService(&oauthCaptchaSettingRepo{values: values}, cfg)
	verifier := &oauthCaptchaVerifier{}
	authService := service.NewAuthService(nil, nil, nil, nil, cfg, settings, nil, nil, nil, nil, nil, nil, nil)
	authService.SetTencentCaptchaService(service.NewTencentCaptchaService(settings, verifier))
	return &AuthHandler{authService: authService, settingSvc: settings, cfg: cfg}, verifier
}

func oauthStartHandlers() map[string]func(*AuthHandler, *gin.Context) {
	return map[string]func(*AuthHandler, *gin.Context){
		"github":   func(h *AuthHandler, c *gin.Context) { h.GitHubOAuthStart(c) },
		"google":   func(h *AuthHandler, c *gin.Context) { h.GoogleOAuthStart(c) },
		"linuxdo":  func(h *AuthHandler, c *gin.Context) { h.LinuxDoOAuthStart(c) },
		"dingtalk": func(h *AuthHandler, c *gin.Context) { h.DingTalkOAuthStart(c) },
		"wechat":   func(h *AuthHandler, c *gin.Context) { h.WeChatOAuthStart(c) },
		"oidc":     func(h *AuthHandler, c *gin.Context) { h.OIDCOAuthStart(c) },
	}
}

func TestOAuthStartGetRejectsAnonymousLoginWhenTencentEnabledWithoutSideEffects(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for provider, start := range oauthStartHandlers() {
		t.Run(provider, func(t *testing.T) {
			handler, verifier := newOAuthCaptchaTestHandler(true)
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/"+provider+"/start?intent=bind_current_user", nil)

			start(handler, c)

			require.Equal(t, http.StatusBadRequest, recorder.Code)
			require.Contains(t, recorder.Body.String(), "TENCENT_CAPTCHA_VERIFICATION_FAILED")
			require.Empty(t, recorder.Header().Get("Location"))
			require.Empty(t, recorder.Header().Values("Set-Cookie"))
			require.Zero(t, verifier.calls)
		})
	}
}

func TestOAuthStartPostReturnsAuthorizeURLAfterTencentVerification(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for provider := range oauthStartHandlers() {
		t.Run(provider, func(t *testing.T) {
			handler, verifier := newOAuthCaptchaTestHandler(true)
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(
				http.MethodPost,
				"/api/v1/auth/oauth/"+provider+"/start",
				strings.NewReader(`{"tencent_captcha_ticket":"ticket-value","tencent_captcha_randstr":"@rand-value"}`),
			)
			c.Request.Header.Set("Content-Type", "application/json")

			require.True(t, handler.requireActionCaptchaForOAuthLoginStart(c))
			respondOAuthStart(c, "https://provider.example/authorize")

			require.Equal(t, http.StatusOK, recorder.Code)
			require.Contains(t, recorder.Body.String(), `"authorize_url":"https://provider.example/authorize"`)
			require.Equal(t, 1, verifier.calls)
			require.Equal(t, service.TencentCaptchaProof{Ticket: "ticket-value", Randstr: "@rand-value"}, verifier.proof)
		})
	}
}

func TestOAuthStartPostRequiresTencentProofWhenEnabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for provider := range oauthStartHandlers() {
		t.Run(provider, func(t *testing.T) {
			handler, verifier := newOAuthCaptchaTestHandler(true)
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth/"+provider+"/start", strings.NewReader(`{}`))
			c.Request.Header.Set("Content-Type", "application/json")

			require.False(t, handler.requireActionCaptchaForOAuthLoginStart(c))
			require.Equal(t, http.StatusBadRequest, recorder.Code)
			require.Contains(t, recorder.Body.String(), "TENCENT_CAPTCHA_VERIFICATION_FAILED")
			require.Zero(t, verifier.calls)
		})
	}
}

func TestOAuthBindingPathRemainsOutsideTencentGate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := &AuthHandler{}
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/oidc/bind/start", nil)

	require.True(t, handler.requireActionCaptchaForOAuthLoginStart(c))
	require.Equal(t, http.StatusOK, recorder.Code)
}

func TestOAuthStartGetRemainsCompatibleWhenTencentDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, verifier := newOAuthCaptchaTestHandler(false)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/github/start", nil)

	require.True(t, handler.requireActionCaptchaForOAuthLoginStart(c))
	respondOAuthStart(c, "https://provider.example/authorize")

	require.Equal(t, http.StatusFound, recorder.Code)
	require.Equal(t, "https://provider.example/authorize", recorder.Header().Get("Location"))
	require.Zero(t, verifier.calls)
}

func TestAuthCaptchaEndpointsUseTrustedClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, route := range []struct {
		name    string
		handler func(*AuthHandler, *gin.Context)
		body    string
	}{
		{
			name: "register",
			handler: func(h *AuthHandler, c *gin.Context) {
				h.Register(c)
			},
			body: `{"email":"user@example.com","password":"secret-123","tencent_captcha_ticket":"ticket-value","tencent_captcha_randstr":"@rand-value"}`,
		},
		{
			name: "send verify code",
			handler: func(h *AuthHandler, c *gin.Context) {
				h.SendVerifyCode(c)
			},
			body: `{"email":"user@example.com","tencent_captcha_ticket":"ticket-value","tencent_captcha_randstr":"@rand-value"}`,
		},
		{
			name: "oauth start",
			handler: func(h *AuthHandler, c *gin.Context) {
				if h.requireActionCaptchaForOAuthLoginStart(c) {
					respondOAuthStart(c, "https://provider.example/authorize")
				}
			},
			body: `{"tencent_captcha_ticket":"ticket-value","tencent_captcha_randstr":"@rand-value"}`,
		},
		{
			name: "pending oauth send verify code",
			handler: func(h *AuthHandler, c *gin.Context) {
				h.SendPendingOAuthVerifyCode(c)
			},
			body: `{"email":"user@example.com","tencent_captcha_ticket":"ticket-value","tencent_captcha_randstr":"@rand-value"}`,
		},
	} {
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
			t.Run(route.name+"/"+tc.name, func(t *testing.T) {
				handler, verifier := newOAuthCaptchaTestHandler(true)
				handler.cfg.SetTrustForwardedIPForAPIKeyACL(tc.trustForwarded)

				router := gin.New()
				require.NoError(t, router.SetTrustedProxies(tc.trustedProxies))
				router.Use(servermiddleware.SessionBindingContext(handler.cfg))
				router.POST("/auth", func(c *gin.Context) {
					route.handler(handler, c)
					require.Equal(t, ip.GetTrustedClientIP(c), verifier.remoteIP)
				})

				request := httptest.NewRequest(http.MethodPost, "/auth", strings.NewReader(route.body))
				request.Header.Set("Content-Type", "application/json")
				for name, value := range tc.headers {
					request.Header.Set(name, value)
				}
				request.RemoteAddr = tc.remoteAddr
				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, request)

				require.Equal(t, tc.wantIP, verifier.remoteIP)
				require.Equal(t, 1, verifier.calls)
			})
		}
	}
}

func TestCreatePendingOAuthAccountCaptchaUsesSecurityClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	verifier := &oauthCaptchaVerifier{}
	handler, client := newOAuthPendingFlowTestHandlerWithDependencies(t, oauthPendingFlowTestHandlerOptions{
		emailVerifyEnabled: true,
		emailCache: &oauthPendingFlowEmailCacheStub{
			verificationCodes: map[string]*service.VerificationCodeData{
				"fresh@example.com": {
					Code:      "246810",
					CreatedAt: time.Now().UTC(),
					ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
				},
			},
		},
		settingValues: map[string]string{
			service.SettingKeyTencentCaptchaEnabled:        "true",
			service.SettingKeyTencentCaptchaAppID:          "123456789",
			service.SettingKeyTencentCaptchaAppSecretKey:   "app-secret",
			service.SettingKeyTencentCaptchaCloudSecretID:  "cloud-secret-id",
			service.SettingKeyTencentCaptchaCloudSecretKey: "cloud-secret-key",
		},
	})
	handler.authService.SetTencentCaptchaService(service.NewTencentCaptchaService(handler.settingSvc, verifier))

	ctx := context.Background()
	session, err := client.PendingAuthSession.Create().
		SetSessionToken("captcha-ip-session-token").
		SetIntent("login").
		SetProviderType("oidc").
		SetProviderKey("https://issuer.example").
		SetProviderSubject("oidc-captcha-ip-123").
		SetBrowserSessionKey("captcha-ip-browser-session-key").
		SetUpstreamIdentityClaims(map[string]any{"username": "oidc_user"}).
		SetExpiresAt(time.Now().UTC().Add(10 * time.Minute)).
		Save(ctx)
	require.NoError(t, err)

	cfg := &config.Config{}
	cfg.SetTrustForwardedIPForAPIKeyACL(true)
	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.Use(servermiddleware.SessionBindingContext(cfg))
	router.POST("/api/v1/auth/oauth/oidc/create-account", handler.CreateOIDCOAuthAccount)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/oauth/oidc/create-account",
		strings.NewReader(`{"email":"fresh@example.com","verify_code":"246810","password":"secret-123","tencent_captcha_ticket":"ticket-value","tencent_captcha_randstr":"@rand-value"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Real-IP", "1.2.3.4")
	req.RemoteAddr = "203.0.113.20:4321"
	req.AddCookie(&http.Cookie{Name: oauthPendingSessionCookieName, Value: encodeCookieValue(session.SessionToken)})
	req.AddCookie(&http.Cookie{Name: oauthPendingBrowserCookieName, Value: encodeCookieValue("captcha-ip-browser-session-key")})
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, 1, verifier.calls)
	require.Equal(t, "203.0.113.20", verifier.remoteIP)
}
