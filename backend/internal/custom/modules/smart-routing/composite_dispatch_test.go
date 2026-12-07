package smartrouting

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCompositeTargetAvailableRequiresNativePlatform(t *testing.T) {
	accounts := []service.Account{{Platform: service.PlatformOpenAI}, {Platform: service.PlatformAntigravity}}
	require.True(t, compositeTargetAvailable(accounts, service.CompositeRouteDecision{TargetPlatform: service.PlatformOpenAI}))
	require.False(t, compositeTargetAvailable(accounts, service.CompositeRouteDecision{TargetPlatform: service.PlatformAnthropic}))
	require.False(t, compositeTargetAvailable(accounts, service.CompositeRouteDecision{CandidatePlatforms: []string{service.PlatformDeepseek, service.PlatformAnthropic}}))
	require.True(t, compositeTargetAvailable(accounts, service.CompositeRouteDecision{CandidatePlatforms: []string{service.PlatformDeepseek, service.PlatformOpenAI}}))
	accounts[1].Extra = map[string]any{"mixed_scheduling": true}
	require.True(t, compositeTargetAvailable(accounts, service.CompositeRouteDecision{TargetPlatform: service.PlatformAnthropic}))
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
