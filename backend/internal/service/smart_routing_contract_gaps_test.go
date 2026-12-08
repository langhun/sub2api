package service

import (
	"context"
	"errors"
	"testing"
)

type smartRoutingContractActivationResolver struct {
	groupID int64
	calls   int
}

func (r *smartRoutingContractActivationResolver) Resolve(ctx context.Context, _ *APIKey, _, _ string, _ map[int64]struct{}) (*SmartRouteDecision, error) {
	r.calls++
	if state := SmartRoutingStateFromContext(ctx); state != nil {
		state.SmartRoutingActive = true
	}
	return &SmartRouteDecision{GroupID: r.groupID}, nil
}

type smartRoutingContractCountingAccountRepo struct {
	AccountRepository
	listCalls int
}

func (r *smartRoutingContractCountingAccountRepo) ListSchedulableByGroupIDAndPlatform(context.Context, int64, string) ([]Account, error) {
	r.listCalls++
	return nil, nil
}

type smartRoutingMessagesModelCapture struct {
	publicModel  string
	routingModel string
}

func (r *smartRoutingMessagesModelCapture) Resolve(ctx context.Context, _ *APIKey, model, _ string, _ map[int64]struct{}) (*SmartRouteDecision, error) {
	state := SmartRoutingStateFromContext(ctx)
	r.publicModel, r.routingModel = state.RequestedModel, model
	state.SmartRoutingActive = true
	return nil, nil
}

func TestOpenAIMessagesSmartRoutingPreservesPublicModel(t *testing.T) {
	groupID := int64(4101)
	key := &APIKey{ID: 4102, GroupID: &groupID}
	state := &SmartRoutingRequestState{MainGroupID: groupID, CurrentGroupID: groupID, EndpointType: "messages"}
	ctx := WithOpenAIMessagesDispatch(smartRoutingContractTestContext(key, state), true)
	resolver := &smartRoutingMessagesModelCapture{}
	svc := &OpenAIGatewayService{
		smartRoutingResolver: resolver,
		accountRepo:          &smartRoutingContractCountingAccountRepo{},
	}
	// This fixture intentionally has no group adapter; the resolver sees
	// the model pair before the scheduler fails closed.
	_, _, err := svc.SelectAccountWithSchedulerForCapability(ctx, &groupID, "", "", "gpt-5.4-high", nil,
		OpenAIUpstreamTransportAny, OpenAIEndpointCapabilityChatCompletions, false, false, false)
	if !errors.Is(err, ErrNoAvailableAccounts) {
		t.Fatalf("expected missing group adapter to stop scheduling, got %v", err)
	}
	if resolver.publicModel != "gpt-5.4-high" || resolver.routingModel != "gpt-5.4" {
		t.Fatalf("resolver models: public %q, routing %q", resolver.publicModel, resolver.routingModel)
	}
}

func smartRoutingContractTestContext(key *APIKey, state *SmartRoutingRequestState) context.Context {
	ctx := WithAPIKeyContext(context.Background(), key)
	return WithSmartRoutingState(ctx, state)
}

func TestGatewaySmartRoutingMissingGroupRepositoryFailsBeforeAccountList(t *testing.T) {
	const primaryID int64 = 4101
	mainGroupID := primaryID
	primary := &Group{ID: primaryID, Platform: PlatformOpenAI, SubscriptionType: SubscriptionTypeStandard, Status: StatusActive}
	key := &APIKey{ID: 4102, GroupID: &mainGroupID, Group: primary}
	state := &SmartRoutingRequestState{
		MainGroupID:          primaryID,
		CurrentGroupID:       primaryID,
		PrimaryGroupSnapshot: primary,
		EndpointType:         "chat_completions",
	}
	resolver := &smartRoutingContractActivationResolver{groupID: primaryID}
	accounts := &smartRoutingContractCountingAccountRepo{}
	svc := &GatewayService{accountRepo: accounts, smartRoutingResolver: resolver}

	_, err := svc.SelectAccountForModelWithExclusions(
		smartRoutingContractTestContext(key, state),
		key.GroupID,
		"session",
		"gpt-5",
		nil,
	)
	if !errors.Is(err, ErrNoAvailableAccounts) {
		t.Fatalf("selector error = %v, want ErrNoAvailableAccounts", err)
	}
	if resolver.calls != 1 {
		t.Fatalf("resolver calls = %d, want one profile confirmation", resolver.calls)
	}
	if !state.ContractInvalid {
		t.Fatal("missing group repository did not invalidate the active route")
	}
	if accounts.listCalls != 0 {
		t.Fatalf("account repository list calls = %d, want zero", accounts.listCalls)
	}
}

func TestOpenAISmartRoutingMissingGroupRepositoryFailsBeforeAccountList(t *testing.T) {
	const primaryID int64 = 4201
	mainGroupID := primaryID
	primary := &Group{ID: primaryID, Platform: PlatformOpenAI, SubscriptionType: SubscriptionTypeStandard, Status: StatusActive}
	key := &APIKey{ID: 4202, GroupID: &mainGroupID, Group: primary}
	state := &SmartRoutingRequestState{
		MainGroupID:          primaryID,
		CurrentGroupID:       primaryID,
		PrimaryGroupSnapshot: primary,
		EndpointType:         "responses",
	}
	resolver := &smartRoutingContractActivationResolver{groupID: primaryID}
	accounts := &smartRoutingContractCountingAccountRepo{}
	svc := &OpenAIGatewayService{accountRepo: accounts, smartRoutingResolver: resolver}

	_, _, err := svc.SelectAccountWithSchedulerForCapability(
		smartRoutingContractTestContext(key, state),
		key.GroupID,
		"",
		"session",
		"gpt-5",
		nil,
		OpenAIUpstreamTransportAny,
		"",
		false,
		false,
		true,
	)
	if !errors.Is(err, ErrNoAvailableAccounts) {
		t.Fatalf("selector error = %v, want ErrNoAvailableAccounts", err)
	}
	if resolver.calls != 1 {
		t.Fatalf("resolver calls = %d, want one profile confirmation", resolver.calls)
	}
	if !state.ContractInvalid {
		t.Fatal("missing group repository did not invalidate the active route")
	}
	if accounts.listCalls != 0 {
		t.Fatalf("account repository list calls = %d, want zero", accounts.listCalls)
	}
}
