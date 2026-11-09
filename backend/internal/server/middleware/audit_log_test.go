package middleware

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDeriveAuditAction(t *testing.T) {
	cases := []struct {
		method string
		path   string
		want   string
	}{
		{"PUT", "/api/v1/admin/accounts/:id", "admin.accounts.update"},
		{"POST", "/api/v1/admin/accounts", "admin.accounts.create"},
		{"DELETE", "/api/v1/admin/backups/:id", "admin.backups.delete"},
		{"GET", "/api/v1/admin/users/:id/api-keys", "admin.users.api_keys.read"},
		{"POST", "/api/v1/admin/redeem-codes/batch", "admin.redeem_codes.batch.create"},
	}
	for _, tc := range cases {
		if got := deriveAuditAction(tc.method, tc.path); got != tc.want {
			t.Fatalf("deriveAuditAction(%q, %q) = %q, want %q", tc.method, tc.path, got, tc.want)
		}
	}
}

func TestSmartRoutingProfileReadIsAuditedAsSensitiveRead(t *testing.T) {
	route := "GET /api/v1/keys/:id/routing"
	require.Equal(t, "keys.routing.read", auditSensitiveReads[route])
}

func TestRegistrationRiskReadsAreAuditedAsSensitiveReads(t *testing.T) {
	require.Equal(t, "admin.registration_risk.list", auditSensitiveReads["GET /api/v1/custom/admin/registration-risk"])
	require.Equal(t, "admin.registration_risk.search", auditSensitiveReads["GET /api/v1/custom/admin/registration-risk/search"])
}

type auditCaptureRepository struct {
	mu   sync.Mutex
	logs []*service.AuditLog
}

func (r *auditCaptureRepository) BatchInsert(_ context.Context, logs []*service.AuditLog) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs = append(r.logs, logs...)
	return int64(len(logs)), nil
}
func (r *auditCaptureRepository) Insert(_ context.Context, log *service.AuditLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs = append(r.logs, log)
	return nil
}
func (r *auditCaptureRepository) List(context.Context, *service.AuditLogFilter) (*service.AuditLogList, error) {
	return &service.AuditLogList{}, nil
}
func (r *auditCaptureRepository) GetByID(context.Context, int64) (*service.AuditLog, error) {
	return nil, service.ErrAuditLogNotFound
}
func (r *auditCaptureRepository) Count(context.Context) (int64, error) { return 0, nil }
func (r *auditCaptureRepository) TruncateAll(context.Context) error    { return nil }
func (r *auditCaptureRepository) DeleteBefore(context.Context, time.Time, int) (int64, error) {
	return 0, nil
}

func TestPromptAuditAdminOperationsUseOmittedBodiesAndAllowlistedDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &auditCaptureRepository{}
	auditService := service.NewAuditLogService(repository, nil)
	auditService.Start()

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(ContextKeyUser), AuthSubject{UserID: 77})
		c.Set(string(ContextKeyUserRole), "admin")
		c.Next()
	})
	router.Use(gin.HandlerFunc(NewAuditLogMiddleware(auditService)))
	router.PUT("/api/v1/admin/prompt-audit/config", func(c *gin.Context) {
		SetAuditExtra(c, map[string]any{
			"result": "failed", "error_code": "prompt_audit_config_conflict", "config_version": int64(9),
			"token": "audit-canary-secret", "raw_prompt": "audit-canary-prompt", "nested": map[string]any{"unsafe": true},
		})
		c.JSON(http.StatusConflict, gin.H{"ok": false})
	})
	router.POST("/api/v1/admin/prompt-audit/endpoints/probe", func(c *gin.Context) {
		SetAuditExtra(c, map[string]any{
			"result": "success", "guard_endpoint_id": "guard-1", "http_status": 200,
			"latency_ms": 12, "token_applied": true,
		})
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	for _, request := range []*http.Request{
		httptest.NewRequest(http.MethodPut, "/api/v1/admin/prompt-audit/config", bytes.NewBufferString(`{"expected_config_version":8,"token":"audit-canary-secret"}`)),
		httptest.NewRequest(http.MethodPost, "/api/v1/admin/prompt-audit/endpoints/probe", bytes.NewBufferString(`{"endpoint":{"token":"audit-canary-secret"}}`)),
	} {
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
	}
	auditService.Stop()

	repository.mu.Lock()
	logs := append([]*service.AuditLog(nil), repository.logs...)
	repository.mu.Unlock()
	require.Len(t, logs, 2)

	byAction := make(map[string]*service.AuditLog, len(logs))
	for _, entry := range logs {
		byAction[entry.Action] = entry
		require.Equal(t, "<credential-bearing body omitted>", entry.RequestBody)
		require.NotContains(t, entry.RequestBody, "audit-canary")
		require.NotContains(t, entry.Extra, "token")
		require.NotContains(t, entry.Extra, "raw_prompt")
		require.NotContains(t, entry.Extra, "nested")
	}

	config := byAction["admin.prompt_audit.config.update"]
	require.NotNil(t, config)
	require.Equal(t, http.StatusConflict, config.StatusCode)
	require.Equal(t, "failed", config.Extra["result"])
	require.Equal(t, "prompt_audit_config_conflict", config.Extra["error_code"])
	require.EqualValues(t, 9, config.Extra["config_version"])

	probe := byAction["admin.prompt_audit.endpoint.probe"]
	require.NotNil(t, probe)
	require.Equal(t, http.StatusOK, probe.StatusCode)
	require.Equal(t, "success", probe.Extra["result"])
	require.Equal(t, "guard-1", probe.Extra["guard_endpoint_id"])
	require.Equal(t, true, probe.Extra["token_applied"])
}

func TestPromptAuditMutationAuditRoutesHaveStableActionsAndOmitBodies(t *testing.T) {
	expected := map[string]string{
		"PUT /api/v1/admin/prompt-audit/config":                   "admin.prompt_audit.config.update",
		"POST /api/v1/admin/prompt-audit/endpoints/probe":         "admin.prompt_audit.endpoint.probe",
		"DELETE /api/v1/admin/prompt-audit/events/:id":            "admin.prompt_audit.event.delete",
		"POST /api/v1/admin/prompt-audit/events/batch-delete":     "admin.prompt_audit.events.batch_delete",
		"POST /api/v1/admin/prompt-audit/events/delete-preview":   "admin.prompt_audit.events.delete_preview",
		"POST /api/v1/admin/prompt-audit/events/delete-by-filter": "admin.prompt_audit.events.filter_delete",
	}
	for route, action := range expected {
		require.Equal(t, action, auditActionOverrides[route])
		_, omitted := auditBodyOmittedRoutes[route]
		require.Truef(t, omitted, "%s must not persist its credential or confirmation-bearing body", route)
	}
}

func TestPasskeyLoginAuditUsesCanonicalLoginActionAndOmitsCredentialBody(t *testing.T) {
	route := "POST /api/v1/auth/passkey/login/finish"
	require.Equal(t, service.AuditActionLogin, auditActionOverrides[route])
	require.Contains(t, auditBodyOmittedRoutes, route)
}

func TestAuthAuditOmitsCredentialBearingRequestBodies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &auditCaptureRepository{}
	auditService := service.NewAuditLogService(repository, nil)
	auditService.Start()

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.Use(RequestLogger())
	router.Use(gin.HandlerFunc(NewAuditLogMiddleware(auditService)))
	var authBodyReadable bool
	for _, path := range []string{
		"/api/v1/auth/login",
		"/api/v1/auth/login/2fa",
		"/api/v1/auth/register",
		"/api/v1/auth/oauth/google/start",
		"/api/v1/auth/oauth/google/callback",
		"/api/v1/auth/oauth/pending/create-account",
		"/api/v1/auth/oauth/google/complete-registration",
		"/api/v1/auth/send-verify-code",
		"/api/v1/auth/oauth/pending/send-verify-code",
	} {
		path := path
		router.POST(path, func(c *gin.Context) {
			if c.Request.URL.Path == "/api/v1/auth/login" {
				var body struct {
					Password string `json:"password"`
				}
				require.NoError(t, c.ShouldBindJSON(&body))
				authBodyReadable = body.Password == "audit-password-canary"
			}
			c.Status(http.StatusBadRequest)
		})
	}

	requests := []struct {
		path   string
		body   string
		action string
	}{
		{"/api/v1/auth/login", `{"email":"audit-user@example.com","password":"audit-password-canary","turnstile_token":"audit-captcha-canary"}`, service.AuditActionLogin},
		{"/api/v1/auth/login/2fa", `{"temp_token":"audit-temp-token-canary","totp_code":"123456"}`, service.AuditActionLogin2FA},
		{"/api/v1/auth/register", `{"email":"audit-user@example.com","password":"audit-password-canary","verify_code":"audit-verify-code-canary","tencent_captcha_ticket":"audit-ticket-canary","tencent_captcha_randstr":"audit-randstr-canary"}`, service.AuditActionRegister},
		{"/api/v1/auth/oauth/google/start", `{"code":"audit-oauth-code-canary","state":"audit-oauth-state-canary"}`, "auth.oauth.google.start.create"},
		{"/api/v1/auth/oauth/google/callback", `{"code":"audit-oauth-code-canary","state":"audit-oauth-state-canary"}`, "auth.oauth.google.callback.create"},
		{"/api/v1/auth/oauth/pending/create-account", `{"code":"audit-oauth-code-canary","state":"audit-oauth-state-canary","turnstile_token":"audit-captcha-canary"}`, "auth.oauth.pending.create_account.create"},
		{"/api/v1/auth/oauth/google/complete-registration", `{"verify_code":"audit-verify-code-canary","password":"audit-password-canary"}`, "auth.oauth.google.complete_registration.create"},
		{"/api/v1/auth/send-verify-code", `{"email":"audit-user@example.com","verify_code":"audit-verify-code-canary","tencent_captcha_ticket":"audit-ticket-canary"}`, "auth.send_verify_code.create"},
		{"/api/v1/auth/oauth/pending/send-verify-code", `{"email":"audit-user@example.com","verify_code":"audit-verify-code-canary","tencent_captcha_ticket":"audit-ticket-canary"}`, "auth.oauth.pending.send_verify_code.create"},
	}
	for _, item := range requests {
		request := httptest.NewRequest(http.MethodPost, item.path, bytes.NewBufferString(item.body))
		request.RemoteAddr = "192.0.2.42:1234"
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("CF-Ray", "audit-ray-123")
		request.Header.Set("User-Agent", "audit-test-agent")
		request.Header.Set("X-Request-ID", "audit-request-123")
		request.Header.Set("CF-Connecting-IP", "1.1.1.1")
		request.Header.Set("X-Forwarded-For", "8.8.8.8")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		require.Equal(t, http.StatusBadRequest, recorder.Code)
	}
	auditService.Stop()

	require.True(t, authBodyReadable, "audit body omission must preserve the request body for the auth handler")
	repository.mu.Lock()
	logs := append([]*service.AuditLog(nil), repository.logs...)
	repository.mu.Unlock()
	require.Len(t, logs, len(requests))
	for index, entry := range logs {
		require.Equal(t, "<credential-bearing body omitted>", entry.RequestBody)
		require.NotContains(t, entry.RequestBody, "audit-")
		require.Equal(t, http.StatusBadRequest, entry.StatusCode)
		require.Equal(t, "audit-request-123", entry.RequestID)
		require.Equal(t, "audit-test-agent", entry.UserAgent)
		require.Equal(t, "192.0.2.42", entry.ClientIP)
		require.Equal(t, requests[index].action, entry.Action)
	}
}

func TestSupportTicketMutationsOmitCustomerText(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &auditCaptureRepository{}
	auditService := service.NewAuditLogService(repository, nil)
	auditService.Start()

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(ContextKeyUser), AuthSubject{UserID: 77})
		c.Next()
	})
	router.Use(gin.HandlerFunc(NewAuditLogMiddleware(auditService)))
	router.POST("/api/v1/support/tickets", func(c *gin.Context) { c.Status(http.StatusCreated) })
	router.POST("/api/v1/support/tickets/:public_id/messages", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.POST("/api/v1/admin/support/tickets/:public_id/messages", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, path := range []string{
		"/api/v1/support/tickets",
		"/api/v1/support/tickets/SUP-0123456789ABCDEF/messages",
		"/api/v1/admin/support/tickets/SUP-0123456789ABCDEF/messages",
	} {
		request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(`{"subject":"audit-canary","body":"sk-audit-canary"}`))
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
	}
	auditService.Stop()

	repository.mu.Lock()
	logs := append([]*service.AuditLog(nil), repository.logs...)
	repository.mu.Unlock()
	require.Len(t, logs, 3)
	for _, entry := range logs {
		require.Equal(t, "<credential-bearing body omitted>", entry.RequestBody)
		require.NotContains(t, entry.RequestBody, "audit-canary")
		require.Equal(t, int64(77), *entry.ActorUserID)
	}
}

// Ollama 会话保存的请求体整体就是浏览器 Cookie 明文，键级脱敏清单曾漏掉裸键
// "session"，必须走整体不入库路径，防止会话凭证长期留存在 audit_logs。
func TestOllamaCloudUsageSessionRouteOmitsAuditBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	require.Contains(t, auditBodyOmittedRoutes, "PUT /api/v1/admin/accounts/:id/ollama-cloud-usage/session")

	repository := &auditCaptureRepository{}
	auditService := service.NewAuditLogService(repository, nil)
	auditService.Start()

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(ContextKeyUser), AuthSubject{UserID: 77})
		c.Set(string(ContextKeyUserRole), "admin")
		c.Next()
	})
	router.Use(gin.HandlerFunc(NewAuditLogMiddleware(auditService)))
	router.PUT("/api/v1/admin/accounts/:id/ollama-cloud-usage/session", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/accounts/7/ollama-cloud-usage/session",
		bytes.NewBufferString(`{"session":"wos-session=audit-canary-cookie; __Secure-authjs.session-token.0=audit-canary-shard"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusOK, recorder.Code)
	auditService.Stop()

	repository.mu.Lock()
	logs := append([]*service.AuditLog(nil), repository.logs...)
	repository.mu.Unlock()
	require.Len(t, logs, 1)
	require.Equal(t, "<credential-bearing body omitted>", logs[0].RequestBody)
	require.NotContains(t, logs[0].RequestBody, "audit-canary")
}

// MCP OAuth 是机器凭证：只读工具同样可以批量读取邮箱等数据，必须全部入审计并带上 grant。
func TestAuditRecordsEveryMCPOAuthReadWithGrant(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &auditCaptureRepository{}
	auditService := service.NewAuditLogService(repository, nil)
	auditService.Start()

	for _, authMethod := range []string{service.AuditAuthMethodMCPOAuth, ""} {
		router := gin.New()
		router.Use(func(c *gin.Context) {
			c.Set(string(ContextKeyUser), AuthSubject{UserID: 77})
			c.Set(string(ContextKeyUserRole), service.RoleAdmin)
			if authMethod != "" {
				c.Set("auth_method", authMethod)
				SetAuditExtra(c, map[string]any{"mcp_grant_id": "grant-1", "mcp_tool": "admin_list_users"})
			}
			c.Next()
		})
		router.Use(gin.HandlerFunc(NewAuditLogMiddleware(auditService)))
		router.GET("/api/v1/admin/users", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"items": []any{}}) })
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/admin/users?search=a", nil))
		require.Equal(t, http.StatusOK, recorder.Code)
	}
	auditService.Stop()

	repository.mu.Lock()
	logs := append([]*service.AuditLog(nil), repository.logs...)
	repository.mu.Unlock()
	require.Len(t, logs, 1, "browser reads stay outside the audit log")
	require.Equal(t, service.AuditAuthMethodMCPOAuth, logs[0].AuthMethod)
	require.Equal(t, "admin.users.read", logs[0].Action)
	require.Equal(t, "grant-1", logs[0].Extra["mcp_grant_id"])
	require.Equal(t, "admin_list_users", logs[0].Extra["mcp_tool"])
}
