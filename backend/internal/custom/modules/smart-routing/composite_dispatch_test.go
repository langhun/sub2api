package smartrouting

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCompositeTextAdmissionRequiresNativePlatformAndModel(t *testing.T) {
	group := &service.Group{ID: 11, Platform: service.PlatformComposite}
	account := service.Account{ID: 5, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true}
	gateway := &service.GatewayService{}
	ctx := context.Background()
	decision := service.CompositeRouteDecision{GroupID: group.ID, Matched: true, PublicModel: "gpt-5", UpstreamModel: "gpt-5"}
	for _, tc := range []struct {
		name     string
		target   string
		pool     []string
		owner    int64
		accounts []service.Account
		endpoint string
		messages bool
		want     bool
	}{
		{name: "OpenAI model", target: service.PlatformOpenAI, accounts: []service.Account{account}, want: true},
		{name: "OpenAI Messages disabled", target: service.PlatformOpenAI, accounts: []service.Account{account}, endpoint: "messages"},
		{name: "OpenAI Messages enabled", target: service.PlatformOpenAI, accounts: []service.Account{account}, endpoint: "messages", messages: true, want: true},
		{name: "OpenAI only pool with Messages disabled", pool: []string{service.PlatformDeepseek, service.PlatformOpenAI}, accounts: []service.Account{account}, endpoint: "messages"},
		{name: "mixed pool with OpenAI Messages disabled", pool: []string{service.PlatformAnthropic, service.PlatformOpenAI}, accounts: []service.Account{account}, endpoint: "messages"},
		{name: "foreign target", target: service.PlatformAnthropic, accounts: []service.Account{account}},
		{name: "wrong pool", pool: []string{service.PlatformDeepseek, service.PlatformAnthropic}, accounts: []service.Account{account}},
		{name: "eligible pool", pool: []string{service.PlatformDeepseek, service.PlatformOpenAI}, accounts: []service.Account{account}, want: true},
		{name: "continuation owner in mixed pool", pool: []string{service.PlatformAnthropic, service.PlatformOpenAI}, owner: account.ID, accounts: []service.Account{account}, want: true},
		{name: "unavailable continuation owner", pool: []string{service.PlatformAnthropic, service.PlatformOpenAI}, owner: account.ID + 1, accounts: []service.Account{account}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			decision := decision
			decision.TargetPlatform, decision.CandidatePlatforms, decision.Endpoint = tc.target, tc.pool, tc.endpoint
			group := *group
			group.AllowMessagesDispatch = tc.messages
			require.Equal(t, tc.want, gateway.CompositeTextRouteHasAccount(ctx, &group, decision, tc.accounts, tc.owner, ""))
		})
	}
}

func TestResolveDoesNotReuseRankingAfterClaudeCodeDetection(t *testing.T) {
	const model = "claude-sonnet-4-5"
	state := compositeRankState(nil, 20, "messages", model, true)
	ctx := context.WithValue(context.Background(), initialRoutingRankKey{}, &initialRoutingRank{
		state:    state,
		rankedAt: time.Now(),
		groups: []Group{
			{GroupID: 20, Eligible: true},
			{GroupID: 21, Eligible: false, Reason: "endpoint not supported by group"},
		},
	})
	ctx = service.SetClaudeCodeClient(ctx, true)
	require.Nil(t, takeInitialRoutingRank(ctx, state, model, nil), "native client detection must trigger fresh ranking")
}

func TestResolveReusesIngressRankForOpenAIMessagesReasoningAlias(t *testing.T) {
	const public, native, endpoint = "gpt-5.4-high", "gpt-5.4", "messages"
	const groupID = int64(23)
	mainGroupID := groupID
	main := &service.Group{ID: groupID, Platform: service.PlatformOpenAI, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard}
	key := &service.APIKey{ID: 9, GroupID: &mainGroupID, Group: main}
	profile := &Profile{APIKeyID: key.ID, Enabled: true, Mode: "smart", Strategy: "price", PriceWeight: 100, Groups: []Group{{GroupID: 24, Enabled: true}}}
	state := compositeRankState(main, groupID, endpoint, public, false)
	basis := compositeRankState(main, groupID, endpoint, public, false)
	basis.RankedAccountMetrics = &service.SmartRoutingRankedAccountMetrics{
		Model: public, Endpoint: endpoint,
		ByGroup: map[int64]map[int64]service.SmartRoutingAccountMetric{groupID: {15: {SpeedMs: 400}}},
	}
	ctx := service.WithSmartRoutingState(context.Background(), state)
	ctx = service.WithOpenAIMessagesDispatch(service.WithOpenAIForwardModel(ctx, native, false), true)
	ctx = context.WithValue(ctx, requestProfileKey{}, profile)
	ctx = context.WithValue(ctx, initialRoutingRankKey{}, &initialRoutingRank{
		state:    basis,
		rankedAt: time.Now(),
		groups:   []Group{{GroupID: groupID, Platform: service.PlatformOpenAI, Eligible: true, Reason: "ingress decision"}},
	})
	// A fresh rank would need the group repository. A pure reasoning alias
	// must keep the same ordinary-group decision as at ingress.
	m := &Module{repo: NewRepository(nil)}
	decision, err := m.Resolve(ctx, key, native, "", nil)
	require.NoError(t, err)
	require.NotNil(t, decision)
	require.Equal(t, "ingress decision", decision.Reason)
	require.Equal(t, public, state.RequestedModel)
	service.LoadSmartRoutingAccountMetrics(ctx, m, &decision.GroupID)
	require.Equal(t, 400.0, state.AccountMetrics[15].SpeedMs)
}

func TestResolveRefreshesIngressRankWhenOrdinaryGroupRecovers(t *testing.T) {
	const model = "claude-sonnet-4-5"
	const mainID, groupID, compositeID int64 = 20, 21, 22
	for _, tc := range []struct {
		name              string
		age               time.Duration
		oldBackupEligible bool
	}{
		{name: "no ordinary capacity at ingress"},
		{name: "expired ranking after handler wait", age: time.Minute, oldBackupEligible: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mainGroupID := mainID
			main := &service.Group{ID: mainID, Platform: service.PlatformAnthropic, RateMultiplier: 1, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard}
			backup := &service.Group{ID: groupID, Platform: service.PlatformAnthropic, RateMultiplier: 2, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard}
			account := service.Account{ID: 11, Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true}
			m := &Module{
				repo:            NewRepository(nil),
				groups:          &routingGroupRepoStub{groups: map[int64]*service.Group{mainID: main, groupID: backup}},
				accounts:        &routingAccountRepoStub{groups: map[int64][]service.Account{mainID: {account}, groupID: {account}}},
				availableGroups: allowRoutingGroups(mainID, groupID),
			}
			key := &service.APIKey{ID: 9, GroupID: &mainGroupID, Group: main}
			profile := &Profile{APIKeyID: key.ID, Enabled: true, Mode: "smart", Strategy: "price", PriceWeight: 100, Groups: []Group{
				{GroupID: groupID, Platform: service.PlatformAnthropic, Enabled: true},
				{GroupID: compositeID, Platform: service.PlatformComposite, Enabled: true},
			}}
			state := compositeRankState(main, mainID, "messages", model, true)
			ctx := service.WithSmartRoutingState(context.Background(), state)
			ctx = context.WithValue(ctx, requestProfileKey{}, profile)
			ctx = context.WithValue(ctx, initialRoutingRankKey{}, &initialRoutingRank{
				state:    compositeRankState(main, mainID, "messages", model, true),
				rankedAt: time.Now().Add(-tc.age),
				groups: []Group{
					{GroupID: groupID, Platform: service.PlatformAnthropic, Eligible: tc.oldBackupEligible},
					{GroupID: mainID, Platform: service.PlatformAnthropic, Reason: "no schedulable accounts"},
				},
			})
			decision, err := m.Resolve(ctx, key, model, "", nil)
			require.NoError(t, err)
			require.NotNil(t, decision, "the recovered primary must be considered before returning NoRoute")
			require.Equal(t, mainID, decision.GroupID)
			require.False(t, state.NoRoute)
		})
	}
}

type compositeRoutingAccountRepo struct{ routingAccountRepoStub }

func (r *compositeRoutingAccountRepo) ListSchedulableByGroupID(_ context.Context, groupID int64) ([]service.Account, error) {
	return r.groups[groupID], nil
}

func TestResolveReusesStatsWithoutRankingAgainstLosingComposite(t *testing.T) {
	testResolveKeepsInitialCompositeRanking(t, 100)
}

func TestResolveKeepsInitialRankingWhenFirstCompositeFailsFinalAdmission(t *testing.T) {
	testResolveKeepsInitialCompositeRanking(t, 0.1)
}

func testResolveKeepsInitialCompositeRanking(t *testing.T, compositePrice float64) {
	t.Helper()
	const mainID, regularID, compositeID int64 = 20, 21, 22
	groupID := mainID
	main := &service.Group{ID: mainID, Platform: service.PlatformAnthropic, RateMultiplier: 1, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard, Hydrated: true}
	regular := &service.Group{ID: regularID, Platform: service.PlatformAnthropic, RateMultiplier: 2, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard, Hydrated: true}
	composite := &service.Group{ID: compositeID, Platform: service.PlatformComposite, RateMultiplier: compositePrice, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard, Hydrated: true}
	account := service.Account{ID: 12, Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true}
	repo := &compositeRoutingAccountRepo{routingAccountRepoStub{groups: map[int64][]service.Account{
		mainID: {account}, regularID: {account}, compositeID: {account},
	}}}
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectQuery("SELECT api_key_id").WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{
		"api_key_id", "enabled", "mode", "strategy", "price_weight", "speed_weight", "success_weight", "sticky_ttl_seconds", "exploration_rate", "version",
	}).AddRow(9, true, "smart", "custom", 60, 40, 0, 0, 0, 1))
	mock.ExpectQuery("SELECT rg.group_id").WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{
		"group_id", "sort_order", "enabled", "name", "platform",
	}).AddRow(regularID, 0, true, "regular", service.PlatformAnthropic).
		AddRow(compositeID, 1, true, "composite", service.PlatformComposite))
	const model = "claude-sonnet-4-5"
	compositeSpeed := int64(500)
	if compositePrice < 1 {
		// The composite group ranks first but the missing final permission
		// service rejects it. Its price must no longer affect ordinary groups.
		compositeSpeed = 100
	}
	rows := groupStatsRows()
	addGroupStatsRow(rows, mainID, 30, 30, 30, 200)
	addGroupStatsRow(rows, regularID, 30, 30, 30, 100)
	addGroupStatsRow(rows, compositeID, 30, 30, 30, compositeSpeed)
	expectGroupStats(mock, []int64{mainID, regularID, compositeID}, model, "messages", true).WillReturnRows(rows)
	availableCalls := 0
	allowed := allowRoutingGroups(mainID, regularID, compositeID)
	m := &Module{
		repo: NewRepository(db),
		availableGroups: func(ctx context.Context, userID int64) ([]service.Group, error) {
			availableCalls++
			return allowed(ctx, userID)
		},
		groups:   &routingGroupRepoStub{groups: map[int64]*service.Group{mainID: main, regularID: regular, compositeID: composite}},
		accounts: repo, composite: service.NewCompositeRouteResolver(nil),
	}
	key := &service.APIKey{ID: 9, GroupID: &groupID, Group: main, User: &service.User{ID: 7}, UserID: 7}
	state := &service.SmartRoutingRequestState{MainGroupID: mainID, CurrentGroupID: mainID, EndpointType: "messages", Stream: true}
	router := gin.New()
	router.POST("/v1/messages", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), key)
		c.Request = c.Request.WithContext(service.WithSmartRoutingState(c.Request.Context(), state))
		m.selectCompositeGroup(c, nil, true)
		require.False(t, state.NativeGroupDispatch)
		decision, err := m.Resolve(c.Request.Context(), key, model, "", nil)
		require.NoError(t, err)
		require.NotNil(t, decision)
		require.Equal(t, mainID, decision.GroupID, "an undispatched composite group must not set the score ranges for the native candidates")
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(`{"model":"`+model+`","stream":true}`))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(httptest.NewRecorder(), request)
	require.Equal(t, 1, availableCalls, "the native fallback must use the first eligibility pass and statistics")
	require.NoError(t, mock.ExpectationsWereMet())
}

type compositeSubscriptionStub struct {
	sub            *service.UserSubscription
	refreshed      *service.UserSubscription
	requestedUser  int64
	requestedGroup int64
	limitErr       error
	maintenance    bool
}

func (s *compositeSubscriptionStub) GetActiveSubscription(_ context.Context, user, group int64) (*service.UserSubscription, error) {
	s.requestedUser, s.requestedGroup = user, group
	return s.sub, nil
}

func (s *compositeSubscriptionStub) ValidateAndCheckLimits(_ *service.UserSubscription, _ *service.Group) (bool, error) {
	return s.maintenance, s.limitErr
}

func (s *compositeSubscriptionStub) EnsureWindowMaintenance(_ context.Context, _ *service.UserSubscription) (*service.UserSubscription, error) {
	s.maintenance = false
	return s.refreshed, nil
}

func TestCompositeDispatchUsesOnlySelectedGroupSubscription(t *testing.T) {
	group := &service.Group{ID: 46, SubscriptionType: service.SubscriptionTypeSubscription}
	correct := &service.UserSubscription{ID: 5, UserID: 42, GroupID: group.ID}
	main := &service.UserSubscription{ID: 4, UserID: 42, GroupID: 45}
	otherUser := &service.UserSubscription{ID: 6, UserID: 99, GroupID: group.ID}
	for _, tt := range []struct {
		name string
		stub compositeSubscriptionStub
		want bool
	}{
		{name: "selected subscription", stub: compositeSubscriptionStub{sub: correct}, want: true},
		{name: "primary subscription", stub: compositeSubscriptionStub{sub: main}},
		{name: "different user", stub: compositeSubscriptionStub{sub: otherUser}},
		{name: "missing subscription"},
		{name: "exhausted subscription", stub: compositeSubscriptionStub{sub: correct, limitErr: service.ErrDailyLimitExceeded}},
		{name: "validated maintenance", stub: compositeSubscriptionStub{sub: correct, maintenance: true, refreshed: correct}, want: true},
		{name: "unrelated maintenance result", stub: compositeSubscriptionStub{sub: correct, maintenance: true, refreshed: main}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sub, allowed := compositeDispatchSubscription(context.Background(), &tt.stub, false, 42, group)
			require.Equal(t, tt.want, allowed)
			require.EqualValues(t, 42, tt.stub.requestedUser)
			require.Equal(t, group.ID, tt.stub.requestedGroup)
			if allowed {
				require.Same(t, correct, sub)
			}
		})
	}
	_, allowed := compositeDispatchSubscription(context.Background(), nil, false, 42, group)
	require.False(t, allowed)
}
