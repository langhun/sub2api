package registrationprotection

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

const maxRiskGroupCandidates = 5000

type riskEvidenceEdge struct {
	SourceUserID int64      `json:"source_user_id"`
	TargetUserID int64      `json:"target_user_id"`
	Type         string     `json:"type"`
	Category     string     `json:"category"`
	ObservedAt   *time.Time `json:"observed_at,omitempty"`
	SharedDays   int        `json:"shared_days,omitempty"`
	Observation  string     `json:"observation"`
	Caveat       string     `json:"caveat"`
}

type riskGroup struct {
	GroupID           string             `json:"group_id"`
	Members           []riskListItem     `json:"members"`
	Evidence          []riskEvidenceEdge `json:"evidence"`
	MemberCount       int                `json:"member_count"`
	Partial           bool               `json:"partial"`
	StrongestCategory string             `json:"strongest_category"`
	LatestEvidenceAt  *time.Time         `json:"latest_evidence_at,omitempty"`
}

type riskGroupSummary struct {
	TotalGroups     int `json:"total_groups"`
	ClusterGroups   int `json:"cluster_groups"`
	SingletonGroups int `json:"singleton_groups"`
	ExactGroups     int `json:"exact_groups"`
	PendingAccounts int `json:"pending_accounts"`
}

type riskGroupFilter struct {
	Search      string
	Category    string
	GroupType   string
	PendingOnly bool
}

func riskMemberNeedsAttention(item riskListItem) bool {
	if item.EventOnly || item.ManualCheckinBlocked {
		return true
	}
	switch item.Action {
	case RiskActionMedium, RiskActionHigh, RiskActionManualLock:
		return true
	default:
		return false
	}
}

func summarizeRiskGroups(groups []riskGroup) riskGroupSummary {
	summary := riskGroupSummary{
		TotalGroups: len(groups),
	}
	for _, group := range groups {
		if group.MemberCount > 1 {
			summary.ClusterGroups++
		} else {
			summary.SingletonGroups++
		}
		if group.StrongestCategory == "exact" {
			summary.ExactGroups++
		}
		for _, member := range group.Members {
			if riskMemberNeedsAttention(member) {
				summary.PendingAccounts++
			}
		}
	}
	return summary
}

func filterRiskGroups(groups []riskGroup, filter riskGroupFilter) []riskGroup {
	query := strings.ToLower(strings.TrimSpace(filter.Search))
	category := strings.TrimSpace(filter.Category)
	groupType := strings.TrimSpace(filter.GroupType)
	filtered := make([]riskGroup, 0, len(groups))
	for _, group := range groups {
		switch groupType {
		case "cluster":
			if group.MemberCount <= 1 {
				continue
			}
		case "singleton":
			if group.MemberCount != 1 {
				continue
			}
		}
		if category != "" && group.StrongestCategory != category {
			continue
		}
		if filter.PendingOnly {
			hasPending := false
			for _, member := range group.Members {
				if riskMemberNeedsAttention(member) {
					hasPending = true
					break
				}
			}
			if !hasPending {
				continue
			}
		}
		if query != "" {
			matched := false
			for _, member := range group.Members {
				if strings.Contains(fmt.Sprint(member.UserID), query) || strings.Contains(strings.ToLower(member.Email), query) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		filtered = append(filtered, group)
	}
	return filtered
}

func buildRiskGroups(items []riskListItem, partialSnapshot bool) []riskGroup {
	byID := make(map[int64]riskListItem, len(items))
	parent := make(map[int64]int64, len(items))
	for _, item := range items {
		byID[item.UserID] = item
		parent[item.UserID] = item.UserID
	}
	var find func(int64) int64
	find = func(id int64) int64 {
		p := parent[id]
		if p != id {
			parent[id] = find(p)
		}
		return parent[id]
	}
	union := func(a, b int64) {
		if _, ok := parent[a]; !ok {
			return
		}
		if _, ok := parent[b]; !ok {
			return
		}
		ra, rb := find(a), find(b)
		if ra == rb {
			return
		}
		if ra < rb {
			parent[rb] = ra
		} else {
			parent[ra] = rb
		}
	}

	edges := make(map[riskEdgeKey]riskEvidenceEdge)
	for _, item := range items {
		for _, peer := range item.RelatedAccounts {
			if peer.UserID == item.UserID {
				continue
			}
			union(item.UserID, peer.UserID)
			types := peer.SignalTypes
			if len(types) == 0 {
				types = []string{"network_ua_cluster"}
			}
			for _, signal := range types {
				key := normalizedEdgeKey(item.UserID, peer.UserID, signal)
				edge := describeRiskEvidence(key.a, key.b, signal)
				switch value := item.LastEventAt.(type) {
				case *time.Time:
					edge.ObservedAt = value
				case time.Time:
					observed := value
					edge.ObservedAt = &observed
				}
				edges[key] = edge
			}
		}
		for _, correlation := range item.CheckinCorrelations {
			if correlation.UserID == item.UserID {
				continue
			}
			union(item.UserID, correlation.UserID)
			signal := correlation.Relation
			if signal == "" {
				signal = "shared_checkin_ip_ua"
			}
			key := normalizedEdgeKey(item.UserID, correlation.UserID, signal)
			edge := describeRiskEvidence(key.a, key.b, signal)
			edge.SharedDays = correlation.SharedDays
			edge.ObservedAt = correlation.LatestSharedAt
			edges[key] = edge
		}
	}

	type groupBuilder struct {
		members []riskListItem
		edges   []riskEvidenceEdge
	}
	builders := make(map[int64]*groupBuilder)
	for id, item := range byID {
		root := find(id)
		if builders[root] == nil {
			builders[root] = &groupBuilder{
				members: make([]riskListItem, 0),
				edges:   make([]riskEvidenceEdge, 0),
			}
		}
		item.RelatedAccounts = []riskRelatedAccount{}
		item.CheckinCorrelations = []checkinCorrelation{}
		builders[root].members = append(builders[root].members, item)
	}
	for _, edge := range edges {
		root := find(edge.SourceUserID)
		if builders[root] != nil {
			builders[root].edges = append(builders[root].edges, edge)
		}
	}
	groups := make([]riskGroup, 0, len(builders))
	for _, builder := range builders {
		sort.Slice(builder.members, func(i, j int) bool { return builder.members[i].UserID < builder.members[j].UserID })
		sort.Slice(builder.edges, func(i, j int) bool {
			a, b := builder.edges[i], builder.edges[j]
			if a.SourceUserID != b.SourceUserID {
				return a.SourceUserID < b.SourceUserID
			}
			if a.TargetUserID != b.TargetUserID {
				return a.TargetUserID < b.TargetUserID
			}
			return a.Type < b.Type
		})
		ids := make([]string, 0, len(builder.members))
		strongest := "temporal"
		var latest *time.Time
		for _, member := range builder.members {
			ids = append(ids, fmt.Sprint(member.UserID))
		}
		for _, edge := range builder.edges {
			if categoryRank(edge.Category) > categoryRank(strongest) {
				strongest = edge.Category
			}
			if edge.ObservedAt != nil && (latest == nil || edge.ObservedAt.After(*latest)) {
				latest = edge.ObservedAt
			}
		}
		edgeSignals := make(map[[2]int64]map[string]bool)
		for _, edge := range builder.edges {
			pair := [2]int64{edge.SourceUserID, edge.TargetUserID}
			if edgeSignals[pair] == nil {
				edgeSignals[pair] = make(map[string]bool)
			}
			edgeSignals[pair][edge.Type] = true
		}
		for pair, signals := range edgeSignals {
			if len(signals) < 2 {
				continue
			}
			if signals["exact_fingerprint"] {
				continue
			}
			for i := range builder.edges {
				if builder.edges[i].SourceUserID == pair[0] && builder.edges[i].TargetUserID == pair[1] {
					builder.edges[i].Category = "corroborated"
					builder.edges[i].Caveat = "multiple recorded signals strengthen the association but still do not establish identity or abuse"
				}
			}
			if categoryRank("corroborated") > categoryRank(strongest) {
				strongest = "corroborated"
			}
		}
		if len(builder.edges) == 0 {
			strongest = "none"
		}
		hash := sha256.Sum256([]byte(strings.Join(ids, ",")))
		groups = append(groups, riskGroup{
			GroupID: hex.EncodeToString(hash[:12]), Members: builder.members, Evidence: builder.edges,
			MemberCount: len(builder.members), Partial: partialSnapshot, StrongestCategory: strongest, LatestEvidenceAt: latest,
		})
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].LatestEvidenceAt == nil || groups[j].LatestEvidenceAt == nil {
			if groups[i].LatestEvidenceAt != nil {
				return true
			}
			if groups[j].LatestEvidenceAt != nil {
				return false
			}
		} else if !groups[i].LatestEvidenceAt.Equal(*groups[j].LatestEvidenceAt) {
			return groups[i].LatestEvidenceAt.After(*groups[j].LatestEvidenceAt)
		}
		return groups[i].GroupID < groups[j].GroupID
	})
	return groups
}

type riskEdgeKey struct {
	a, b int64
	t    string
}

func normalizedEdgeKey(a, b int64, signal string) riskEdgeKey {
	if a > b {
		a, b = b, a
	}
	return riskEdgeKey{a, b, signal}
}

func describeRiskEvidence(a, b int64, signal string) riskEvidenceEdge {
	edge := riskEvidenceEdge{
		SourceUserID: a, TargetUserID: b, Type: signal, Category: "association",
		Observation: "accounts share a recorded client or activity signal",
		Caveat:      "association only; this does not establish identity or abuse",
	}
	switch signal {
	case "exact_fingerprint":
		edge.Category = "exact"
		edge.Observation = "the same registration fingerprint hash was recorded for both accounts"
		edge.Caveat = "a technical match is strong association evidence, not proof that one person controls both accounts"
	case "shared_checkin_ip_ua":
		edge.Observation = "accounts appeared in the same successful check-in IP and browser group on multiple dates"
		edge.Caveat = "check-in audit rows are time-proximity matches and do not prove the original request device or identity"
	case "network_ua_cluster":
		edge.Observation = "accounts share a registration network-prefix and browser-trait cluster"
	}
	return edge
}

func categoryRank(category string) int {
	switch category {
	case "exact":
		return 3
	case "corroborated":
		return 2
	case "association":
		return 1
	case "temporal":
		return 0
	default:
		return -1
	}
}
