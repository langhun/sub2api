//go:build unit

package routes

// RED 回归测试（feature/composite-cross-platform-scheduling）。
//
// 已知故障：composite 分组中同一公开模型被多个不同平台的 group-bound 账号
// 同时声明（各有账号级 model_mapping），且未配置显式 composite route 时，
// CompositeRouteResolver.Resolve 命中 ownership.Ambiguous 后直接返回
// Matched=false（不再回落 DetectModelPlatform）。中间件因此不写入
// ResolvedTargetPlatform，routes 层的 isOpenAIResponsesCompatibleGatewayPlatform
// 判定失败，把 POST /v1/chat/completions 误分发给通用 Anthropic 网关
// handler（h.Gateway.ChatCompletions）。该 handler 走 CC→Responses→Anthropic
// 桥接，出站请求被拼成 {base_url}/v1/messages?beta=true——当账号 base_url
// 以 /v1 结尾时即为 /v1/v1/messages。
//
// 期望行为（待实现修绿）：该场景应统一进入 OpenAI 兼容网关 handler，由其
// 现有 selector 在跨平台候选池中选号；无论选中哪个账号，出站都必须是
// OpenAI Chat Completions 转发（{base_url}/chat/completions，base 以 /v1
// 结尾时不得重复拼版本段），且 body.model 为选中账号 model_mapping 映射后
// 的上游模型。
//
// 链路真实性：本测试经 RegisterGatewayRoutes 挂载真实中间件链
// （bodyLimit→apiKeyAuth→groupModelAllowlist→compositeTarget→…→handler 分发），
// composite 中间件持有与 GatewayService 真实 resolveCompositeModelOwnership
// 绑定的 CompositeRouteResolver；两条 handler 分支都是真实 handler
// （GatewayHandler + OpenAIGatewayHandler），账号与分组通过
// RegisterGatewayRoutes 生产同款注入方式放置。出站经 HTTPUpstream 桩捕获，
// 不发起任何真实网络请求。

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/config"
	smartrouting "github.com/Wei-Shaw/sub2api/internal/custom/modules/smart-routing"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const (
	compositeDispatchGroupID    = int64(4101)
	compositeDispatchDeepseekID = int64(4111)
	compositeDispatchOpenCodeID = int64(4112)

	compositeDispatchDeepseekBase = "https://deepseek-composite-fake.test/v1"
	compositeDispatchOpenCodeBase = "https://opencode-composite-fake.test/v1"

	// compositeDispatchPublicModel 是两个平台账号同时声明（各自 model_mapping
	// 的 key）的公开模型名，命中内置 detector 的 deepseek- 前缀，因此歧义
	// 只能由账号归属判断暴露。
	compositeDispatchPublicModel = "deepseek-flash"
)

// compositeDispatchUpstream 捕获两条网关服务（通用 + OpenAI 兼容）的全部出站。
type compositeDispatchUpstream struct {
	service.HTTPUpstream

	mu       sync.Mutex
	captured []compositeDispatchCapturedRequest
}

type compositeDispatchCapturedRequest struct {
	accountID int64
	url       string
	path      string
	host      string
	model     string
	body      []byte
}

func (u *compositeDispatchUpstream) record(req *http.Request, accountID int64) []byte {
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
	}
	captured := compositeDispatchCapturedRequest{
		accountID: accountID,
		url:       req.URL.String(),
		path:      req.URL.Path,
		host:      req.URL.Hostname(),
		model:     gjson.GetBytes(body, "model").String(),
		body:      body,
	}
	u.mu.Lock()
	u.captured = append(u.captured, captured)
	u.mu.Unlock()
	return body
}

func (u *compositeDispatchUpstream) Do(req *http.Request, _ string, accountID int64, _ int) (*http.Response, error) {
	return u.respond(req, u.record(req, accountID)), nil
}

func (u *compositeDispatchUpstream) DoWithTLS(req *http.Request, _ string, accountID int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.respond(req, u.record(req, accountID)), nil
}

func (u *compositeDispatchUpstream) respond(req *http.Request, body []byte) *http.Response {
	if strings.HasSuffix(req.URL.Path, "/chat/completions") {
		return compositeDispatchResponse("application/json", `{"id":"chatcmpl-red","object":"chat.completion","model":"deepseek-flash","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`)
	}
	if !gjson.GetBytes(body, "stream").Bool() {
		return compositeDispatchResponse("application/json", `{"id":"msg-test","type":"message","role":"assistant","model":"claude-sonnet-4-5","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`)
	}
	sse := "event: message_start\n" +
		`data: {"type":"message_start","message":{"id":"msg-red","type":"message","role":"assistant","model":"deepseek-flash","content":[],"stop_reason":null,"usage":{"input_tokens":1,"output_tokens":1}}}` + "\n\n" +
		"event: content_block_start\n" +
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}` + "\n\n" +
		"event: content_block_delta\n" +
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"ok"}}` + "\n\n" +
		"event: content_block_stop\n" +
		`data: {"type":"content_block_stop","index":0}` + "\n\n" +
		"event: message_delta\n" +
		`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":1}}` + "\n\n" +
		"event: message_stop\n" +
		`data: {"type":"message_stop"}` + "\n\n"
	return compositeDispatchResponse("text/event-stream", sse)
}

func compositeDispatchResponse(contentType, body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{contentType}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func (u *compositeDispatchUpstream) snapshot() []compositeDispatchCapturedRequest {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]compositeDispatchCapturedRequest(nil), u.captured...)
}

// compositeDispatchAccountRepo 提供 deepseek + opencode_go 两个可调度账号。
type compositeDispatchAccountRepo struct {
	service.AccountRepository
	accounts []service.Account
}

func cloneCompositeDispatchAccounts(accounts []service.Account) []service.Account {
	out := make([]service.Account, 0, len(accounts))
	for _, account := range accounts {
		copy := account
		credentials := make(map[string]any, len(account.Credentials))
		for key, value := range account.Credentials {
			credentials[key] = value
		}
		copy.Credentials = credentials
		out = append(out, copy)
	}
	return out
}

func (r *compositeDispatchAccountRepo) schedulable() []service.Account {
	out := make([]service.Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		if account.IsSchedulable() {
			out = append(out, account)
		}
	}
	return out
}

func (r *compositeDispatchAccountRepo) GetByID(_ context.Context, id int64) (*service.Account, error) {
	for _, account := range r.accounts {
		if account.ID == id {
			copy := account
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *compositeDispatchAccountRepo) GetByIDs(_ context.Context, ids []int64) ([]*service.Account, error) {
	out := make([]*service.Account, 0, len(ids))
	for _, id := range ids {
		if account, err := r.GetByID(context.Background(), id); err == nil && account != nil {
			out = append(out, account)
		}
	}
	return out, nil
}

func (r *compositeDispatchAccountRepo) ListSchedulable(context.Context) ([]service.Account, error) {
	return cloneCompositeDispatchAccounts(r.schedulable()), nil
}

func (r *compositeDispatchAccountRepo) ListSchedulableByGroupID(_ context.Context, groupID int64) ([]service.Account, error) {
	out := make([]service.Account, 0)
	for _, account := range r.schedulable() {
		for _, id := range account.GroupIDs {
			if id == groupID {
				out = append(out, account)
				break
			}
		}
	}
	return cloneCompositeDispatchAccounts(out), nil
}

func (r *compositeDispatchAccountRepo) ListSchedulableByPlatform(_ context.Context, platform string) ([]service.Account, error) {
	out := make([]service.Account, 0)
	for _, account := range r.schedulable() {
		if account.Platform == platform {
			out = append(out, account)
		}
	}
	return cloneCompositeDispatchAccounts(out), nil
}

func (r *compositeDispatchAccountRepo) ListSchedulableByGroupIDAndPlatform(_ context.Context, groupID int64, platform string) ([]service.Account, error) {
	out := make([]service.Account, 0)
	for _, account := range r.schedulable() {
		if account.Platform != platform {
			continue
		}
		for _, id := range account.GroupIDs {
			if id == groupID {
				out = append(out, account)
				break
			}
		}
	}
	return cloneCompositeDispatchAccounts(out), nil
}

func (r *compositeDispatchAccountRepo) ListSchedulableUngroupedByPlatform(_ context.Context, platform string) ([]service.Account, error) {
	return r.ListSchedulableByPlatform(context.Background(), platform)
}

func (r *compositeDispatchAccountRepo) ListSchedulableByPlatforms(_ context.Context, platforms []string) ([]service.Account, error) {
	out := make([]service.Account, 0)
	for _, account := range r.schedulable() {
		for _, platform := range platforms {
			if account.Platform == platform {
				out = append(out, account)
				break
			}
		}
	}
	return cloneCompositeDispatchAccounts(out), nil
}

func (r *compositeDispatchAccountRepo) ListSchedulableByGroupIDAndPlatforms(_ context.Context, groupID int64, platforms []string) ([]service.Account, error) {
	out := make([]service.Account, 0)
	for _, account := range r.schedulable() {
		matchedPlatform := false
		for _, platform := range platforms {
			if account.Platform == platform {
				matchedPlatform = true
				break
			}
		}
		if !matchedPlatform {
			continue
		}
		for _, id := range account.GroupIDs {
			if id == groupID {
				out = append(out, account)
				break
			}
		}
	}
	return cloneCompositeDispatchAccounts(out), nil
}

func (r *compositeDispatchAccountRepo) ListSchedulableUngroupedByPlatforms(_ context.Context, platforms []string) ([]service.Account, error) {
	return r.ListSchedulableByPlatforms(context.Background(), platforms)
}

// ListModelAvailabilityCandidates 对齐接口语义：仅按持久化配置（active +
// schedulable）返回候选，不做瞬态运行时过滤；groupID 为 nil 时 includeGrouped
// 决定扫全量还是仅未分组账号。WIP 的 resolveCompositeModelOwnership 经此查询
// composite 账号归属。
func (r *compositeDispatchAccountRepo) ListModelAvailabilityCandidates(_ context.Context, groupID *int64, platforms []string, includeGrouped bool) ([]service.Account, error) {
	out := make([]service.Account, 0)
	for _, account := range r.schedulable() {
		if len(platforms) > 0 {
			matchedPlatform := false
			for _, platform := range platforms {
				if account.Platform == platform {
					matchedPlatform = true
					break
				}
			}
			if !matchedPlatform {
				continue
			}
		}
		if groupID == nil && !includeGrouped && len(account.GroupIDs) > 0 {
			continue
		}
		if groupID != nil {
			inGroup := false
			for _, id := range account.GroupIDs {
				if id == *groupID {
					inGroup = true
					break
				}
			}
			if !inGroup {
				continue
			}
		}
		out = append(out, account)
	}
	return cloneCompositeDispatchAccounts(out), nil
}

// compositeDispatchGroupRepo 满足通用调度器 resolveGatewayGroup 的分组读取。
type compositeDispatchGroupRepo struct {
	service.GroupRepository
	group   *service.Group
	primary *service.Group
	revoked bool
}

func (r *compositeDispatchGroupRepo) GetByID(ctx context.Context, id int64) (*service.Group, error) {
	return r.GetByIDLite(ctx, id)
}

func (r *compositeDispatchGroupRepo) GetByIDLite(_ context.Context, id int64) (*service.Group, error) {
	if r.primary != nil && id == r.primary.ID {
		return r.primary, nil
	}
	return r.group, nil
}

func (r *compositeDispatchGroupRepo) ListActive(context.Context) ([]service.Group, error) {
	if r.revoked {
		return []service.Group{*r.primary}, nil
	}
	return []service.Group{*r.primary, *r.group}, nil
}

type compositeDispatchUserRepo struct {
	service.UserRepository
	user *service.User
}

func (r compositeDispatchUserRepo) GetByID(context.Context, int64) (*service.User, error) {
	return r.user, nil
}

type compositeDispatchSubscriptions struct {
	service.UserSubscriptionRepository
}

func (compositeDispatchSubscriptions) ListActiveByUserID(context.Context, int64) ([]service.UserSubscription, error) {
	return nil, nil
}

type compositeDispatchChannelRepo struct{ service.ChannelRepository }

func (compositeDispatchChannelRepo) ListAll(context.Context) ([]service.Channel, error) {
	return nil, nil
}

// compositeDispatchConcurrencyCache 放行用户/账号槽位并安全释放。
type compositeDispatchConcurrencyCache struct {
	service.ConcurrencyCache
}

func (m *compositeDispatchConcurrencyCache) AcquireUserSlot(context.Context, int64, int, string) (bool, error) {
	return true, nil
}

func (m *compositeDispatchConcurrencyCache) ReleaseUserSlot(context.Context, int64, string) error {
	return nil
}

func (m *compositeDispatchConcurrencyCache) AcquireAccountSlot(context.Context, int64, int, string) (bool, error) {
	return true, nil
}

func (m *compositeDispatchConcurrencyCache) ReleaseAccountSlot(context.Context, int64, string) error {
	return nil
}

func (m *compositeDispatchConcurrencyCache) GetAccountConcurrency(context.Context, int64) (int, error) {
	return 0, nil
}

func (m *compositeDispatchConcurrencyCache) GetAccountConcurrencyBatch(_ context.Context, accountIDs []int64) (map[int64]int, error) {
	result := make(map[int64]int, len(accountIDs))
	for _, accountID := range accountIDs {
		result[accountID] = 0
	}
	return result, nil
}

func (m *compositeDispatchConcurrencyCache) IncrementAccountWaitCount(context.Context, int64, int) (bool, error) {
	return true, nil
}

func (m *compositeDispatchConcurrencyCache) DecrementAccountWaitCount(context.Context, int64) error {
	return nil
}

func (m *compositeDispatchConcurrencyCache) GetAccountWaitingCount(context.Context, int64) (int, error) {
	return 0, nil
}

func (m *compositeDispatchConcurrencyCache) IncrementWaitCount(context.Context, int64, int) (bool, error) {
	return true, nil
}

func (m *compositeDispatchConcurrencyCache) DecrementWaitCount(context.Context, int64) error {
	return nil
}

func (m *compositeDispatchConcurrencyCache) GetUserConcurrency(context.Context, int64) (int, error) {
	return 0, nil
}

func TestCompositeAmbiguousModelChatCompletionsForwardedViaOpenAIGatewayUpstream(t *testing.T) {
	testCompositeChatCompletionsDispatch(t, false, false, false)
}

func TestGatewayGroupSelectionRunsBeforeNativeCompositeDispatch(t *testing.T) {
	testCompositeChatCompletionsDispatch(t, true, false, false)
}

func TestGatewayGroupSelectionDoesNotUseRevokedCompositeCandidate(t *testing.T) {
	testCompositeChatCompletionsDispatch(t, true, true, false)
}

func TestGatewayGroupSelectionUsesNativeAnthropicBridge(t *testing.T) {
	testCompositeChatCompletionsDispatch(t, true, false, true)
}

func TestGatewayGroupSelectionSkipsCompositeWithoutAnAccountForMappedModel(t *testing.T) {
	testCompositeChatCompletionsDispatch(t, true, false, true, "gpt-5")
}

func TestSmartRoutingClaudePrimaryTextClientsCanUseComposite(t *testing.T) {
	for _, tc := range []struct {
		path, endpoint, payload string
		anthropicTarget         bool
	}{
		{"/backend-api/codex/responses", "responses", `"input":"hi","stream":false`, true},
		{"/v1/responses", "responses", `"input":"hi","stream":true`, true},
		{"/chat/completions", "chat_completions", `"messages":[{"role":"user","content":"hi"}],"stream":false`, true},
		{"/v1/messages", "messages", `"messages":[{"role":"user","content":"hi"}],"max_tokens":32,"stream":false`, false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			testCompositeTextDispatch(t, true, false, tc.anthropicTarget, service.PlatformAnthropic, tc.path, tc.endpoint, tc.payload, "")
		})
	}
}

func TestSmartRoutingCodexOpenAIPrimaryCanUseClaude(t *testing.T) {
	testCompositeTextDispatch(t, true, false, true, service.PlatformOpenAI, "/backend-api/codex/responses", "responses",
		`"input":"hi","stream":true`, "")
}

func TestSmartRoutingGeminiKeyCanUseOrdinaryDeepSeekGroup(t *testing.T) {
	for _, tt := range []struct {
		name    string
		revoked bool
	}{
		{name: "permitted"},
		{name: "permission revoked", revoked: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			testCompositeTextDispatch(t, true, tt.revoked, false, service.PlatformGemini, "/v1/chat/completions", "chat_completions",
				`"messages":[{"role":"user","content":"hi"}],"stream":false`, "", service.PlatformDeepseek)
		})
	}
}

func TestSmartRoutingGeminiKeyCanUseOrdinaryOpenAIGroup(t *testing.T) {
	testCompositeTextDispatch(t, true, false, false, service.PlatformGemini, "/v1/messages", "messages",
		`"messages":[{"role":"user","content":"hi"}],"max_tokens":32,"stream":false`, "", service.PlatformOpenAI)
}

func TestRegularOpenAIGroupChatKeepsItsNativeAccount(t *testing.T) {
	testCompositeTextDispatch(t, false, false, false, service.PlatformOpenAI, "/v1/chat/completions", "chat_completions",
		`"messages":[{"role":"user","content":"hi"}],"stream":false`, "")
}

func TestRegularClaudeGroupMessagesKeepsItsNativeAccount(t *testing.T) {
	testCompositeTextDispatch(t, false, false, false, service.PlatformAnthropic, "/v1/messages", "messages",
		`"messages":[{"role":"user","content":"hi"}],"max_tokens":32,"stream":false`, "")
}

func testCompositeChatCompletionsDispatch(t *testing.T, selectGroup, revoked, anthropicTarget bool, unsupportedCompositeModel ...string) {
	t.Helper()
	var model string
	if len(unsupportedCompositeModel) > 0 {
		model = unsupportedCompositeModel[0]
	}
	testCompositeTextDispatch(t, selectGroup, revoked, anthropicTarget, "", "/v1/chat/completions", "chat_completions",
		`"messages":[{"role":"user","content":"hi"}],"stream":false`, model)
}

func testCompositeTextDispatch(t *testing.T, selectGroup, revoked, anthropicTarget bool, primaryPlatform, path, endpoint, payload, unsupportedCompositeModel string, candidatePlatforms ...string) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	publicModel := compositeDispatchPublicModel
	modelMismatch := unsupportedCompositeModel != ""
	if modelMismatch {
		publicModel = unsupportedCompositeModel
	}
	regular := !selectGroup && primaryPlatform != ""
	if regular {
		publicModel = "gpt-5"
	}
	if endpoint == "messages" {
		publicModel = "gpt-5"
	}
	if regular && primaryPlatform == service.PlatformAnthropic {
		publicModel = "claude-sonnet-4-5"
	}
	if primaryPlatform == "" {
		primaryPlatform = service.PlatformOpenAI
	}
	requestBody := `{"model":"` + publicModel + `",` + payload + `}`
	stream := gjson.Get(requestBody, "stream").Bool()
	groupID := compositeDispatchGroupID
	group := &service.Group{
		ID: groupID, Platform: service.PlatformComposite, Status: service.StatusActive,
		SubscriptionType: service.SubscriptionTypeStandard, Hydrated: true, RateMultiplier: 1,
	}
	if len(candidatePlatforms) > 0 {
		group.Platform = candidatePlatforms[0]
	}
	user := &service.User{ID: 4103, Status: service.StatusActive}
	apiKey := &service.APIKey{
		ID:      4102,
		UserID:  user.ID,
		GroupID: &groupID,
		User:    user,
		Group:   group,
	}

	repo := &compositeDispatchAccountRepo{
		accounts: []service.Account{
			{
				ID: compositeDispatchDeepseekID, Name: "cn-deepseek",
				Platform: service.PlatformDeepseek, Type: service.AccountTypeAPIKey,
				Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
				Credentials: map[string]any{
					"api_key":       "test-deepseek-key",
					"base_url":      compositeDispatchDeepseekBase,
					"model_mapping": map[string]any{compositeDispatchPublicModel: "deepseek-chat"},
				},
				GroupIDs:      []int64{compositeDispatchGroupID},
				AccountGroups: []service.AccountGroup{{AccountID: compositeDispatchDeepseekID, GroupID: compositeDispatchGroupID, Priority: 1}},
			},
			{
				ID: compositeDispatchOpenCodeID, Name: "opencode-go",
				Platform: service.PlatformOpenCodeGo, Type: service.AccountTypeAPIKey,
				Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 2,
				Credentials: map[string]any{
					"api_key":       "test-opencode-key",
					"base_url":      compositeDispatchOpenCodeBase,
					"model_mapping": map[string]any{compositeDispatchPublicModel: "deepseek-v4"},
				},
				GroupIDs:      []int64{compositeDispatchGroupID},
				AccountGroups: []service.AccountGroup{{AccountID: compositeDispatchOpenCodeID, GroupID: compositeDispatchGroupID, Priority: 1}},
			},
		},
	}
	groupRepo := &compositeDispatchGroupRepo{group: group}
	upstream := &compositeDispatchUpstream{}

	// 无显式 route：空 repo 的 resolver，经 NewGatewayService 绑定真实的
	// resolveCompositeModelOwnership（账号归属判定），与生产装配同构。
	var compositeResolver *service.CompositeRouteResolver
	if anthropicTarget {
		const anthropicID int64 = 4113
		repo.accounts = append(repo.accounts, service.Account{
			ID: anthropicID, Name: "claude-native",
			Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":  "test-claude-key",
				"base_url": "https://claude-composite-fake.test",
			},
			GroupIDs:      []int64{groupID},
			AccountGroups: []service.AccountGroup{{AccountID: anthropicID, GroupID: groupID, Priority: 1}},
		})
		if modelMismatch {
			repo.accounts[len(repo.accounts)-1].Credentials["model_mapping"] = map[string]any{"claude-sonnet-4-0": "claude-sonnet-4-0"}
		}
		compositeResolver = service.NewCompositeRouteResolver(compositeRouteRepoStub{routes: []service.CompositeModelRoute{{
			GroupID: groupID, Enabled: true, MatchType: service.CompositeRouteMatchExact,
			PublicModel: publicModel, Endpoint: endpoint,
			TargetPlatform: service.PlatformAnthropic, UpstreamModel: "claude-sonnet-4-5",
		}}})
	} else if endpoint == "messages" {
		group.AllowMessagesDispatch = true
		const openAIID int64 = 4114
		repo.accounts = append(repo.accounts, service.Account{
			ID: openAIID, Name: "openai-native", Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{"api_key": "test-openai-key", "base_url": "https://openai-composite-fake.test/v1"},
			Extra:       map[string]any{"openai_responses_supported": false},
			GroupIDs:    []int64{groupID},
		})
		compositeResolver = service.NewCompositeRouteResolver(compositeRouteRepoStub{routes: []service.CompositeModelRoute{{
			GroupID: groupID, Enabled: true, MatchType: service.CompositeRouteMatchExact,
			PublicModel: publicModel, Endpoint: endpoint,
			TargetPlatform: service.PlatformOpenAI, UpstreamModel: publicModel,
		}}})
	} else {
		compositeResolver = service.NewCompositeRouteResolver(nil)
	}

	cfg := &config.Config{RunMode: config.RunModeSimple}
	cfg.SimpleMode.GroupIsolation = true
	cfg.Gateway.MaxBodySize = 1024 * 1024
	cfg.Gateway.TextMaxBodySize = 1024 * 1024
	cfg.Gateway.MaxAccountSwitches = 3
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true

	billingService := service.NewBillingService(cfg, nil)
	billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	concurrencyService := service.NewConcurrencyService(&compositeDispatchConcurrencyCache{})
	deferred := &service.DeferredService{}

	genericGateway := service.NewGatewayService(
		repo, groupRepo, nil, nil, nil, nil, nil, nil, cfg, nil,
		concurrencyService, billingService, nil, billingCache, nil,
		upstream, deferred, nil, nil, nil, nil, nil, nil, nil, nil,
		compositeResolver, nil, nil,
	)
	openAIGateway := service.NewOpenAIGatewayService(
		repo, nil, nil, nil, nil, nil, nil, cfg, nil, nil,
		billingService, nil, billingCache, upstream, deferred,
		nil, nil, nil, service.NewChannelService(compositeDispatchChannelRepo{}, groupRepo, nil, nil, nil), nil, nil, nil,
	)

	handlers := &handler.Handlers{
		Gateway: handler.NewGatewayHandler(
			genericGateway, nil, nil, nil, nil,
			concurrencyService, billingCache, nil, nil, nil, nil, nil, nil,
			cfg, nil,
		),
		OpenAIGateway: handler.NewOpenAIGatewayHandler(
			openAIGateway, concurrencyService, billingCache, &service.APIKeyService{},
			nil, nil, nil, nil, cfg,
		),
		AsyncImage: handler.NewAsyncImageHandler(nil, nil),
	}

	router := gin.New()
	authenticatedKey := apiKey
	var beforeComposite []gin.HandlerFunc
	var effectiveGroupID int64
	if selectGroup || regular {
		primaryID := groupID + 1
		groupRepo.primary = &service.Group{
			ID: primaryID, Platform: primaryPlatform, Status: service.StatusActive,
			SubscriptionType: service.SubscriptionTypeStandard, Hydrated: true, RateMultiplier: 2,
		}
		if modelMismatch || regular {
			primaryAccount := service.Account{
				ID: 4115, Name: "healthy-primary", Platform: primaryPlatform, Type: service.AccountTypeAPIKey,
				Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
				Credentials: map[string]any{"api_key": "test-primary-key", "base_url": "https://primary-fake.test/v1"},
				Extra:       map[string]any{"openai_responses_supported": false},
				GroupIDs:    []int64{primaryID},
			}
			if primaryPlatform == service.PlatformAnthropic {
				primaryAccount.Credentials["base_url"] = "https://primary-fake.test"
			}
			repo.accounts = append(repo.accounts, primaryAccount)
		}
		groupRepo.revoked = revoked
		authenticatedKey = &service.APIKey{
			ID: apiKey.ID, GroupID: &primaryID, User: user, UserID: user.ID, Group: groupRepo.primary,
		}
	}
	if selectGroup || regular {
		primaryID := groupRepo.primary.ID
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() })
		mock.ExpectQuery("SELECT api_key_id").WithArgs(apiKey.ID).WillReturnRows(sqlmock.NewRows([]string{
			"api_key_id", "enabled", "mode", "strategy", "price_weight", "speed_weight", "success_weight", "sticky_ttl_seconds", "exploration_rate", "version",
		}).AddRow(apiKey.ID, selectGroup, "smart", "price", 100, 0, 0, 0, 0, 1))
		mock.ExpectQuery("SELECT rg.group_id").WithArgs(apiKey.ID).WillReturnRows(sqlmock.NewRows([]string{
			"group_id", "sort_order", "enabled", "name", "platform",
		}).AddRow(groupID, 0, true, "candidate", group.Platform))
		if selectGroup {
			statsCalls := []int64{primaryID}
			if !revoked && !modelMismatch {
				statsCalls = append(statsCalls, groupID)
			}
			mock.ExpectQuery("GROUP BY group_id$").WithArgs(pq.Array(statsCalls), publicModel, endpoint, stream).WillReturnRows(sqlmock.NewRows([]string{
				"group_id", "samples", "success", "speed_samples", "speed", "p90", "fallback_samples", "fallback_success", "fallback_speed_samples", "fallback_speed", "fallback_p90",
			}))
		}
		if modelMismatch {
			mock.ExpectQuery("GROUP BY group_id, account_id$").WithArgs(pq.Array([]int64{primaryID}), publicModel, endpoint, stream).WillReturnRows(sqlmock.NewRows([]string{
				"group_id", "account_id", "samples", "speed_samples", "speed", "p90", "error_rate", "fallback_samples", "fallback_speed_samples", "fallback_speed", "fallback_p90", "fallback_error_rate",
			}))
		}
		permissions := service.NewAPIKeyService(nil, compositeDispatchUserRepo{user: user}, groupRepo, compositeDispatchSubscriptions{}, nil, nil, cfg)
		module := smartrouting.NewModule(db, permissions, groupRepo, repo, genericGateway, openAIGateway, nil)
		beforeComposite = []gin.HandlerFunc{module.GatewayMiddleware(compositeResolver, nil, cfg), func(c *gin.Context) {
			effective, ok := servermiddleware.GetAPIKeyFromContext(c)
			require.True(t, ok)
			effectiveGroupID = *effective.GroupID
			ctxKey, ok := service.APIKeyFromContext(c.Request.Context())
			require.True(t, ok)
			require.Same(t, effective, ctxKey)
			dispatched := selectGroup && !revoked && !modelMismatch
			require.Equal(t, dispatched, service.SmartRoutingStateFromContext(c.Request.Context()).NativeGroupDispatch)
			if dispatched {
				require.NotSame(t, authenticatedKey, effective)
			} else {
				require.Same(t, authenticatedKey, effective)
			}
			c.Next()
		}}
		t.Cleanup(func() { require.NoError(t, mock.ExpectationsWereMet()) })
	}
	RegisterGatewayRoutes(
		router,
		handlers,
		servermiddleware.APIKeyAuthMiddleware(func(c *gin.Context) {
			c.Set(string(servermiddleware.ContextKeyAPIKey), authenticatedKey)
			c.Set(string(servermiddleware.ContextKeyUser), servermiddleware.AuthSubject{UserID: user.ID, Concurrency: 1})
			ctx := service.WithAPIKeyContext(c.Request.Context(), authenticatedKey)
			ctx = service.WithSmartRoutingState(ctx, &service.SmartRoutingRequestState{
				MainGroupID: *authenticatedKey.GroupID, CurrentGroupID: *authenticatedKey.GroupID,
				PrimaryGroupSnapshot: authenticatedKey.Group, EndpointType: endpoint,
			})
			c.Request = c.Request.WithContext(ctx)
			c.Next()
		}),
		nil,
		nil,
		nil,
		nil,
		compositeResolver,
		cfg,
		beforeComposite...,
	)

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	captured := upstream.snapshot()
	if regular {
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Equal(t, groupRepo.primary.ID, effectiveGroupID)
		require.Len(t, captured, 1)
		require.Equal(t, "primary-fake.test", captured[0].host)
		require.Equal(t, path, captured[0].path)
		require.Equal(t, publicModel, captured[0].model)
		require.Equal(t, "hi", gjson.GetBytes(captured[0].body, "messages.0.content").String())
		if endpoint == "messages" {
			require.Equal(t, "message", gjson.GetBytes(w.Body.Bytes(), "type").String())
		} else {
			require.Equal(t, "chat.completion", gjson.GetBytes(w.Body.Bytes(), "object").String())
		}
		return
	}
	if modelMismatch {
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Equal(t, groupRepo.primary.ID, effectiveGroupID)
		require.Len(t, captured, 1)
		require.Equal(t, "primary-fake.test", captured[0].host)
		return
	}
	if revoked {
		require.Equal(t, groupRepo.primary.ID, effectiveGroupID)
		require.Empty(t, captured)
		return
	}
	if selectGroup {
		require.Equal(t, groupID, effectiveGroupID)
		require.Equal(t, groupRepo.primary.ID, *authenticatedKey.GroupID)
	}
	if anthropicTarget {
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Len(t, captured, 1)
		require.Equal(t, "claude-composite-fake.test", captured[0].host)
		require.Equal(t, "/v1/messages", captured[0].path)
		require.Equal(t, "claude-sonnet-4-5", captured[0].model)
		content := gjson.GetBytes(captured[0].body, "messages.0.content")
		if content.IsArray() {
			content = content.Get("0.text")
		}
		require.Equal(t, "hi", content.String())
		if endpoint == "responses" {
			if stream {
				require.Contains(t, w.Header().Get("Content-Type"), "text/event-stream")
				require.Contains(t, w.Body.String(), "event: response.output_text.delta")
				require.Contains(t, w.Body.String(), `"delta":"ok"`)
				require.Contains(t, w.Body.String(), "event: response.completed")
			} else {
				require.Equal(t, "response", gjson.GetBytes(w.Body.Bytes(), "object").String())
			}
		} else {
			require.Equal(t, "chat.completion", gjson.GetBytes(w.Body.Bytes(), "object").String())
		}
		return
	}
	if endpoint == "messages" {
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Len(t, captured, 1)
		require.Equal(t, "openai-composite-fake.test", captured[0].host)
		require.Equal(t, "/v1/chat/completions", captured[0].path)
		require.Equal(t, "gpt-5", captured[0].model)
		require.Equal(t, "message", gjson.GetBytes(w.Body.Bytes(), "type").String())
		return
	}
	require.NotEmpty(t, captured,
		"composite CC request must be forwarded to an upstream, got status=%d body=%s", w.Code, w.Body.String())

	expectedModelByHost := map[string]string{
		"deepseek-composite-fake.test": "deepseek-chat",
		"opencode-composite-fake.test": "deepseek-v4",
	}
	for _, request := range captured {
		require.NotContainsf(t, request.path, "/messages",
			"composite chat completions must never be dispatched through the Anthropic messages bridge (account=%d url=%s model=%s)",
			request.accountID, request.url, request.model)
		// 精确相等而非后缀匹配：两个 fake base 均以 /v1 结尾，后缀匹配放得过
		// /v1/v1/chat/completions 这类重复版本段拼接。
		require.Equalf(t, "/v1/chat/completions", request.path,
			"outbound must hit the OpenAI-compatible chat completions endpoint exactly once-versioned (account=%d url=%s)", request.accountID, request.url)
		expectedModel, knownHost := expectedModelByHost[request.host]
		require.Truef(t, knownHost, "outbound must only hit the fake composite upstreams (url=%s)", request.url)
		require.Equalf(t, expectedModel, request.model,
			"outbound body.model must be the selected account's model_mapping target (account=%d url=%s)", request.accountID, request.url)
	}
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}
