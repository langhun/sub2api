package smartrouting

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestResolveUsesClientModelForAllowlistAndCandidateDispatch(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	const keyID int64 = 902
	const primaryID int64 = 903
	const candidateID int64 = 904
	const clientModel = "claude-custom"
	const mappedModel = "primary-upstream-model"
	const candidateModel = "gpt-candidate-model"

	mock.ExpectQuery("SELECT api_key_id").WithArgs(keyID).WillReturnRows(sqlmock.NewRows([]string{
		"api_key_id", "enabled", "mode", "strategy", "price_weight", "speed_weight", "success_weight", "sticky_ttl_seconds", "exploration_rate", "version",
	}).AddRow(keyID, true, "smart", "price", 100, 0, 0, 0, 0, 1))
	mock.ExpectQuery("SELECT rg.group_id").WithArgs(keyID).WillReturnRows(sqlmock.NewRows([]string{
		"group_id", "sort_order", "enabled", "name", "platform",
	}).AddRow(candidateID, 0, true, "candidate", service.PlatformOpenAI))
	statsRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{
			"samples", "success", "speed_samples", "speed", "speed_p90",
			"fallback_samples", "fallback_success", "fallback_speed_samples", "fallback_speed", "fallback_speed_p90",
		}).AddRow(0, 0, 0, sql.NullInt64{}, sql.NullInt64{}, 0, 0, 0, sql.NullInt64{}, sql.NullInt64{})
	}
	mock.ExpectQuery("FROM custom_route_attempts").WithArgs(primaryID, mappedModel, "messages", true).WillReturnRows(statsRows())
	mock.ExpectQuery("FROM custom_route_attempts").WithArgs(candidateID, mappedModel, "messages", true).WillReturnRows(statsRows())

	primary := &service.Group{
		ID: primaryID, Name: "primary", Platform: service.PlatformOpenAI,
		RateMultiplier: 1, Status: service.StatusActive, SubscriptionType: "standard",
		AllowMessagesDispatch: true,
	}
	mainGroupID := primaryID
	candidate := &service.Group{
		ID: candidateID, Name: "candidate", Platform: service.PlatformOpenAI,
		RateMultiplier: 0.8, Status: service.StatusActive, SubscriptionType: "standard",
		AllowMessagesDispatch: true,
		MessagesDispatchModelConfig: service.OpenAIMessagesDispatchModelConfig{
			ExactModelMappings: map[string]string{clientModel: candidateModel},
		},
		ModelAllowlist: service.GroupModelAllowlist{Enabled: true, Models: []string{clientModel}},
	}
	m := &Module{
		repo:            NewRepository(db),
		availableGroups: allowRoutingGroups(primaryID, candidateID),
		groups:          &routingGroupRepoStub{groups: map[int64]*service.Group{primaryID: primary, candidateID: candidate}},
		accounts: &routingAccountRepoStub{groups: map[int64][]service.Account{
			primaryID: {{ID: 1, Status: service.StatusActive, Schedulable: true}},
			candidateID: {{
				ID: 2, Status: service.StatusActive, Schedulable: true,
				Credentials: map[string]any{"model_mapping": map[string]any{candidateModel: candidateModel}},
			}},
		}},
	}
	state := &service.SmartRoutingRequestState{
		MainGroupID: primaryID, CurrentGroupID: primaryID,
		EndpointType: "messages", Stream: true, RequestedModel: clientModel,
		ExhaustedGroups: map[int64]struct{}{primaryID: {}},
		TriedGroups:     map[int64]struct{}{primaryID: {}},
	}
	ctx := service.WithOpenAIForwardModel(
		service.WithSmartRoutingState(context.Background(), state),
		mappedModel,
		false,
	)
	key := &service.APIKey{ID: keyID, UserID: 7, GroupID: &mainGroupID, Group: primary}

	decision, err := m.Resolve(ctx, key, mappedModel, "", nil)
	require.NoError(t, err)
	require.NotNil(t, decision, "candidate allowing the client model must remain routable")
	require.Equal(t, candidateID, decision.GroupID)
	require.Equal(t, clientModel, state.RequestedModel, "routing state should retain the client-facing model")
	require.NoError(t, mock.ExpectationsWereMet())
}
