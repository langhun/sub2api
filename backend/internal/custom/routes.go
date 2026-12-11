package custom

import (
	"context"
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	usageQueryPath            = "/v1/usage"
	antigravityUsageQueryPath = "/antigravity/v1/usage"
)

// UsageQuerySettings is the only activity configuration consumed by the
// custom usage-query route gate.
type UsageQuerySettings interface {
	UsageQueryEnabled(context.Context) (bool, error)
}

// RegisterRoutes is the single route registration entry point for custom modules.
func RegisterRoutes(
	r *gin.Engine,
	runtime *Runtime,
	jwtAuth middleware.JWTAuthMiddleware,
	adminAuth middleware.AdminAuthMiddleware,
	auditLog middleware.AuditLogMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if runtime == nil {
		return
	}
	if runtime.UsageQuerySettings != nil {
		r.Use(activityUsageQueryGate(runtime.UsageQuerySettings))
	}
	if runtime.GameHall != nil {
		runtime.GameHall.RegisterRoutes(r, jwtAuth, adminAuth, auditLog, settingService)
	}
	if runtime.SupportTickets != nil {
		runtime.SupportTickets.RegisterRoutes(r, jwtAuth, adminAuth, auditLog, settingService, panelRateLimiter)
	}
	if runtime.Docs != nil {
		runtime.Docs.RegisterRoutes(r, jwtAuth, adminAuth, auditLog, settingService, panelRateLimiter)
	}
	if runtime.OpenAIRT != nil {
		v1 := r.Group("/api/v1")
		admin := v1.Group("/custom/admin")
		admin.Use(gin.HandlerFunc(adminAuth))
		admin.Use(gin.HandlerFunc(auditLog))
		admin.Use(middleware.AdminComplianceGuard(settingService))
		runtime.OpenAIRT.RegisterRoutes(admin)
	}
	if runtime.UpstreamFinance != nil {
		v1 := r.Group("/api/v1/custom/admin")
		v1.Use(gin.HandlerFunc(adminAuth))
		v1.Use(gin.HandlerFunc(auditLog))
		v1.Use(middleware.AdminComplianceGuard(settingService))
		runtime.UpstreamFinance.RegisterRoutes(v1)
	}
	if runtime.GroupPlatformRouting != nil {
		admin := r.Group("/api/v1/custom/admin")
		admin.Use(gin.HandlerFunc(adminAuth), gin.HandlerFunc(auditLog), middleware.AdminComplianceGuard(settingService))
		if panelRateLimiter != nil {
			admin.Use(panelRateLimiter.Global())
		}
		runtime.GroupPlatformRouting.RegisterRoutes(admin)
	}
	if runtime.RegistrationRisk != nil {
		v1 := r.Group("/api/v1/custom/admin")
		v1.Use(gin.HandlerFunc(adminAuth))
		v1.Use(gin.HandlerFunc(auditLog))
		v1.Use(middleware.AdminComplianceGuard(settingService))
		runtime.RegistrationRisk.RegisterRoutes(v1)
	}
	if runtime.CheckinUserAccess != nil {
		v1 := r.Group("/api/v1/custom/admin")
		v1.Use(gin.HandlerFunc(adminAuth))
		v1.Use(gin.HandlerFunc(auditLog))
		v1.Use(middleware.AdminComplianceGuard(settingService))
		runtime.CheckinUserAccess.RegisterRoutes(v1)
	}
	if runtime.ChannelMonitorV2ActiveProbes != nil {
		v1 := r.Group("/api/v1/custom/admin")
		v1.Use(gin.HandlerFunc(adminAuth))
		v1.Use(gin.HandlerFunc(auditLog))
		v1.Use(middleware.AdminComplianceGuard(settingService))
		runtime.ChannelMonitorV2ActiveProbes.RegisterRoutes(v1)
	}
	if runtime.SupportContacts != nil {
		v1 := r.Group("/api/v1")
		public := v1.Group("")
		admin := v1.Group("/custom/admin")
		admin.Use(gin.HandlerFunc(adminAuth))
		admin.Use(gin.HandlerFunc(auditLog))
		admin.Use(middleware.AdminComplianceGuard(settingService))
		runtime.SupportContacts.RegisterRoutes(admin, public)
	}
	if runtime.SmartRouting != nil {
		v1 := r.Group("/api/v1")
		authenticated := v1.Group("")
		authenticated.Use(gin.HandlerFunc(jwtAuth))
		authenticated.Use(middleware.BackendModeUserGuard(settingService))
		// Routing preview performs percentile/statistics and account-pool queries
		// per candidate group. Keep the whole key-routing surface behind the
		// authenticated panel limiter so GET/PUT/preview share one user budget.
		if panelRateLimiter != nil {
			authenticated.Use(panelRateLimiter.Global())
		}
		// PUT and POST are audited by default; the GET profile read is added to
		// the sensitive-read allowlist in server/middleware/audit_log.go.
		authenticated.Use(gin.HandlerFunc(auditLog))
		runtime.SmartRouting.RegisterRoutes(authenticated)
	}
	if runtime.XZNOAuthInvoice != nil {
		v1 := r.Group("/api/v1")
		authenticated := v1.Group("")
		authenticated.Use(gin.HandlerFunc(jwtAuth))
		authenticated.Use(middleware.BackendModeUserGuard(settingService))
		if panelRateLimiter != nil {
			authenticated.Use(panelRateLimiter.Global())
		}
		authenticated.Use(gin.HandlerFunc(auditLog))
		runtime.XZNOAuthInvoice.RegisterRoutes(authenticated)
	}
	if runtime.ActivityCheckin != nil {
		v1 := r.Group("/api/v1")
		authenticated := v1.Group("")
		authenticated.Use(gin.HandlerFunc(jwtAuth))
		authenticated.Use(middleware.BackendModeUserGuard(settingService))
		if panelRateLimiter != nil {
			authenticated.Use(panelRateLimiter.Global())
		}
		authenticated.Use(gin.HandlerFunc(auditLog))
		runtime.ActivityCheckin.RegisterRoutes(authenticated)
	}
	if runtime.ActivityLeaderboard != nil {
		runtime.ActivityLeaderboard.RegisterRoutes(r)
	}
	if runtime.ActivityRedPacket != nil {
		runtime.ActivityRedPacket.RegisterRoutes(r, jwtAuth, adminAuth, auditLog, settingService)
	}
	if runtime.ActivityRewardsHTTP != nil {
		v1 := r.Group("/api/v1")
		admin := v1.Group("/admin")
		admin.Use(gin.HandlerFunc(adminAuth))
		admin.Use(gin.HandlerFunc(auditLog))
		admin.Use(middleware.AdminComplianceGuard(settingService))
		runtime.ActivityRewardsHTTP.RegisterRoutes(admin)
	}
}

func activityUsageQueryGate(settings UsageQuerySettings) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodGet || !isActivityUsageQueryPath(c.Request.URL.Path) {
			c.Next()
			return
		}

		enabled, err := settings.UsageQueryEnabled(c.Request.Context())
		if err != nil {
			activityUsageQueryError(c, http.StatusServiceUnavailable, "api_error", "Usage query settings are unavailable")
			return
		}
		if !enabled {
			activityUsageQueryError(c, http.StatusForbidden, "permission_error", "Usage query is disabled")
			return
		}
		c.Next()
	}
}

func isActivityUsageQueryPath(path string) bool {
	return path == usageQueryPath || path == antigravityUsageQueryPath
}

func activityUsageQueryError(c *gin.Context, status int, errorType, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"type": "error",
		"error": gin.H{
			"type":    errorType,
			"message": message,
		},
	})
}
