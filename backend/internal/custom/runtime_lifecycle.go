package custom

import (
	"context"
	"database/sql"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	codeformat "github.com/Wei-Shaw/sub2api/internal/custom/modules/code-format"
	"github.com/Wei-Shaw/sub2api/internal/custom/platform"
	customsettings "github.com/Wei-Shaw/sub2api/internal/custom/settings"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

// ProvideRuntime starts module-owned background workers after composition.
func ProvideRuntime(
	client *dbent.Client,
	db *sql.DB,
	activityWalletCapabilities *platform.ActivityWalletCapabilities,
	redeemService *service.RedeemService,
	adminService service.AdminService,
	openaiOAuthService *service.OpenAIOAuthService,
	tokenCacheInvalidator service.TokenCacheInvalidator,
	customSettingsRegistry *customsettings.Registry,
	codeGenerator *codeformat.Generator,
	paymentService *service.PaymentService,
	authService *service.AuthService,
	apiKeyService *service.APIKeyService,
	groupRepo service.GroupRepository,
	accountRepo service.AccountRepository,
	gatewayService *service.GatewayService,
	openAIGatewayService *service.OpenAIGatewayService,
	channelMonitorService *service.ChannelMonitorService,
	channelMonitorV2Service *service.ChannelMonitorV2Service,
	channelMonitorRunner *service.ChannelMonitorRunner,
	settingService *service.SettingService,
	accountTestService *service.AccountTestService,
	redisClient *redis.Client,
	cfg *config.Config,
) (*Runtime, error) {
	runtime, err := NewRuntime(
		client,
		db,
		activityWalletCapabilities,
		redeemService,
		adminService,
		openaiOAuthService,
		tokenCacheInvalidator,
		customSettingsRegistry,
		codeGenerator,
		paymentService,
		authService,
		apiKeyService,
		groupRepo,
		accountRepo,
		gatewayService,
		openAIGatewayService,
		channelMonitorService,
		channelMonitorV2Service,
		channelMonitorRunner,
		settingService,
		accountTestService,
		redisClient,
		cfg,
	)
	if err != nil {
		return nil, err
	}
	runtime.Start()
	return runtime, nil
}

// Start launches the module-owned background workers once dependencies exist.
func (r *Runtime) Start() {
	if r == nil {
		return
	}
	if r.ChannelMonitorV2ActiveProbes != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		r.ChannelMonitorV2ActiveProbes.Start(ctx)
		cancel()
	}
	if r.ActivityRedPacket != nil {
		r.ActivityRedPacket.Start()
	}
	if r.ActivityRewards != nil {
		r.ActivityRewards.Start(context.Background())
	}
	if r.UpstreamBillingProbe != nil {
		r.UpstreamBillingProbe.Start()
	}
}

// Stop waits for every module-owned background worker to finish.
func (r *Runtime) Stop() {
	if r == nil {
		return
	}
	if r.ActivityRewards != nil {
		r.ActivityRewards.Stop()
	}
	if r.UpstreamBillingProbe != nil {
		r.UpstreamBillingProbe.Stop()
	}
	if r.ActivityRedPacket != nil {
		r.ActivityRedPacket.Stop()
	}
	if r.restoreRateObservation != nil {
		r.restoreRateObservation()
		r.restoreRateObservation = nil
	}
	if r.restoreAccountSort != nil {
		r.restoreAccountSort()
		r.restoreAccountSort = nil
	}
	if r.restoreAccountConfiguration != nil {
		r.restoreAccountConfiguration()
		r.restoreAccountConfiguration = nil
	}
}
