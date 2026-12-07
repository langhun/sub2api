package registrationprotection

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBuildRiskGroupsDeduplicatesMembersAndEdges(t *testing.T) {
	items := []riskListItem{
		{UserID: 1, Email: "one@example.com", EventSources: []string{"fingerprint_repeat"}, RelatedAccounts: []riskRelatedAccount{{UserID: 2, Email: "two@example.com", SignalTypes: []string{"exact_fingerprint"}}}},
		{UserID: 2, Email: "two@example.com", RelatedAccounts: []riskRelatedAccount{{UserID: 1, Email: "one@example.com", SignalTypes: []string{"exact_fingerprint", "network_ua_cluster"}}}},
		{UserID: 3, Email: "three@example.com"},
	}

	groups := buildRiskGroups(items, false)

	require.Len(t, groups, 2)
	require.Equal(t, []int64{1, 2}, []int64{groups[0].Members[0].UserID, groups[0].Members[1].UserID})
	require.Len(t, groups[0].Evidence, 2)
	require.Equal(t, "exact", groups[0].StrongestCategory)
	require.False(t, groups[0].Partial)
	require.Len(t, groups[1].Members, 1)
	require.Empty(t, groups[1].Evidence)
}

func TestBuildRiskGroupsMarksBoundedSnapshotPartial(t *testing.T) {
	groups := buildRiskGroups([]riskListItem{{UserID: 5, Email: "five@example.com"}}, true)

	require.Len(t, groups, 1)
	require.True(t, groups[0].Partial)
	require.NotEmpty(t, groups[0].GroupID)
	require.NotEqual(t, "5", groups[0].GroupID)
}

func TestBuildRiskGroupsAddsCheckinEvidenceWithCaveat(t *testing.T) {
	latest := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
	items := []riskListItem{
		{UserID: 7, Email: "seven@example.com", CheckinCorrelations: []checkinCorrelation{{UserID: 8, Email: "eight@example.com", SharedDays: 4, LatestSharedAt: &latest}}},
		{UserID: 8, Email: "eight@example.com"},
	}

	groups := buildRiskGroups(items, false)

	require.Len(t, groups, 1)
	require.Len(t, groups[0].Evidence, 1)
	require.Equal(t, "association", groups[0].Evidence[0].Category)
	require.Equal(t, "shared_checkin_ip_ua", groups[0].Evidence[0].Type)
	require.NotEmpty(t, groups[0].Evidence[0].Caveat)
}

func TestBuildRiskGroupsSerializesEmptyEvidenceAsArray(t *testing.T) {
	groups := buildRiskGroups([]riskListItem{{UserID: 9, Email: "nine@example.com"}}, false)
	require.Len(t, groups, 1)

	payload, err := json.Marshal(groups)
	require.NoError(t, err)
	var result []struct {
		Evidence json.RawMessage `json:"evidence"`
	}
	require.NoError(t, json.Unmarshal(payload, &result))
	require.Len(t, result, 1)
	require.JSONEq(t, `[]`, string(result[0].Evidence))
}

func TestSummarizeAndFilterRiskGroups(t *testing.T) {
	groups := []riskGroup{
		{
			GroupID:           "g-cluster-exact",
			MemberCount:       2,
			StrongestCategory: "exact",
			Members: []riskListItem{
				{UserID: 101, Email: "alpha@example.com", Action: "observe"},
				{UserID: 102, Email: "beta@example.com", Action: RiskActionHigh},
			},
		},
		{
			GroupID:           "g-singleton-observe",
			MemberCount:       1,
			StrongestCategory: "none",
			Members: []riskListItem{
				{UserID: 103, Email: "gamma@example.com", Action: "observe"},
			},
		},
		{
			GroupID:           "g-singleton-event",
			MemberCount:       1,
			StrongestCategory: "none",
			Members: []riskListItem{
				{UserID: 104, Email: "delta@example.com", EventOnly: true, Action: "observe"},
			},
		},
	}

	summary := summarizeRiskGroups(groups)
	require.Equal(t, riskGroupSummary{
		TotalGroups:     3,
		ClusterGroups:   1,
		SingletonGroups: 2,
		ExactGroups:     1,
		PendingAccounts: 2,
	}, summary)

	require.Len(t, filterRiskGroups(groups, riskGroupFilter{GroupType: "cluster"}), 1)
	require.Len(t, filterRiskGroups(groups, riskGroupFilter{GroupType: "singleton"}), 2)
	require.Len(t, filterRiskGroups(groups, riskGroupFilter{Category: "exact"}), 1)
	require.Len(t, filterRiskGroups(groups, riskGroupFilter{PendingOnly: true}), 2)
	require.Len(t, filterRiskGroups(groups, riskGroupFilter{Search: "GAMMA"}), 1)
	require.Len(t, filterRiskGroups(groups, riskGroupFilter{Search: "102"}), 1)
}
