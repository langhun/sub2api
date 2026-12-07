package registrationprotection

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type Module struct {
	db   *sql.DB
	risk *RiskStore
}

func NewModule(db *sql.DB, risk *RiskStore) *Module {
	return &Module{db: db, risk: risk}
}

func (m *Module) RegisterRoutes(admin *gin.RouterGroup) {
	if m == nil || admin == nil {
		return
	}
	group := admin.Group("/registration-risk")
	group.GET("", m.list)
	group.GET("/groups", m.listGroups)
	group.POST("/groups/actions", m.groupActions)
	group.GET("/search", m.searchUser)
	group.GET("/inspect", m.inspectUser)
	group.GET("/:user_id/audit", m.listAudit)
	group.POST("/manual-checkin-block", m.manualCheckinBlock)
	group.POST("/:user_id/manual-checkin-unblock", m.removeManualCheckinBlock)
	group.POST("/:user_id/unlock", m.unlock)
	group.POST("/:user_id/lock", m.lock)
}

type riskListItem struct {
	UserID               int64                `json:"user_id"`
	Email                string               `json:"email"`
	Score                int                  `json:"score"`
	Action               string               `json:"action"`
	Signals              []string             `json:"signals"`
	Evidence             []riskEvidence       `json:"evidence"`
	RelatedAccounts      []riskRelatedAccount `json:"related_accounts"`
	ExpiresAt            any                  `json:"expires_at"`
	PaymentOpen          bool                 `json:"payment_unlocked"`
	ManualCheckinBlocked bool                 `json:"manual_checkin_blocked"`
	ManualCheckinReason  string               `json:"manual_checkin_reason"`
	ProfilePresent       bool                 `json:"profile_present"`
	EventOnly            bool                 `json:"event_only"`
	EventSources         []string             `json:"event_sources"`
	EventCounts          riskEventCounts      `json:"event_counts"`
	LastEventAt          any                  `json:"last_event_at"`
	CheckinCorrelations  []checkinCorrelation `json:"checkin_correlations"`
}

type riskEventCounts struct {
	FingerprintRepeats   int `json:"fingerprint_repeats"`
	ClusterRegistrations int `json:"cluster_registrations"`
	CheckinPairDays      int `json:"checkin_pair_days"`
}

type riskRelatedAccount struct {
	UserID      int64    `json:"user_id"`
	Email       string   `json:"email"`
	SignalTypes []string `json:"signal_types"`
}

// riskEvidence is intentionally descriptive rather than raw telemetry. The
// detail is a stable translation key consumed by the admin UI, so this API
// never exposes raw IP addresses, user agents, device values, or fingerprints.
type riskEvidence struct {
	Signal string `json:"signal"`
	Detail string `json:"detail"`
}

type riskGroupActionRequest struct {
	GroupID   string   `json:"group_id"`
	UserIDs   []int64  `json:"user_ids"`
	Actions   []string `json:"actions"`
	Reason    string   `json:"reason"`
	RequestID string   `json:"request_id"`
}

type riskGroupActionResult struct {
	UserID int64  `json:"user_id"`
	OK     bool   `json:"ok"`
	Error  string `json:"error,omitempty"`
}

type riskAuditItem struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Action    string    `json:"action"`
	Reason    string    `json:"reason"`
	RiskScore int       `json:"risk_score"`
	Signals   []string  `json:"signals"`
	GroupID   string    `json:"group_id"`
	RequestID string    `json:"request_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (m *Module) groupActions(c *gin.Context) {
	if m == nil || m.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "registration risk store unavailable"})
		return
	}
	var request riskGroupActionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	request.GroupID = strings.TrimSpace(request.GroupID)
	request.Reason = strings.TrimSpace(request.Reason)
	request.RequestID = strings.TrimSpace(request.RequestID)
	if request.GroupID == "" || len(request.UserIDs) == 0 || len(request.UserIDs) > 100 || request.Reason == "" || utf8.RuneCountInString(request.Reason) > 500 || request.RequestID == "" || utf8.RuneCountInString(request.RequestID) > 120 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "group_id, user_ids, reason and request_id are required"})
		return
	}
	allowed := map[string]bool{"lock": true, "unlock": true, "checkin_block": true, "checkin_unblock": true}
	seenActions := make(map[string]bool, len(request.Actions))
	for _, action := range request.Actions {
		if !allowed[action] || seenActions[action] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported or duplicate action"})
			return
		}
		seenActions[action] = true
	}
	if len(seenActions) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one action is required"})
		return
	}
	if (seenActions["lock"] && seenActions["unlock"]) || (seenActions["checkin_block"] && seenActions["checkin_unblock"]) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "conflicting actions cannot be submitted together"})
		return
	}
	items, err := m.loadRiskItems(c, maxRiskGroupCandidates+1, 0)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to validate registration risk group"})
		return
	}
	partial := riskItemsPartial(items)
	if partial {
		items = items[:maxRiskGroupCandidates]
	}
	var current *riskGroup
	for _, group := range buildRiskGroups(items, partial) {
		if group.GroupID == request.GroupID {
			current = &group
			break
		}
	}
	if current == nil || current.Partial {
		c.JSON(http.StatusConflict, gin.H{"error": "registration risk group is stale or incomplete"})
		return
	}
	memberSet := make(map[int64]riskListItem, len(current.Members))
	for _, member := range current.Members {
		memberSet[member.UserID] = member
	}
	selected := make(map[int64]bool, len(request.UserIDs))
	for _, userID := range request.UserIDs {
		if userID <= 0 || selected[userID] || memberSet[userID].UserID == 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "selected user is not a current member of the group"})
			return
		}
		selected[userID] = true
	}
	payload, _ := json.Marshal(struct {
		GroupID string   `json:"group_id"`
		UserIDs []int64  `json:"user_ids"`
		Actions []string `json:"actions"`
		Reason  string   `json:"reason"`
	}{request.GroupID, request.UserIDs, request.Actions, request.Reason})
	payloadHashBytes := sha256.Sum256(payload)
	payloadHash := hex.EncodeToString(payloadHashBytes[:])
	var previous []byte
	var previousHash string
	err = m.db.QueryRowContext(c.Request.Context(), `SELECT payload_hash, response FROM custom_registration_risk_group_requests WHERE request_id = $1`, request.RequestID).Scan(&previousHash, &previous)
	if err == nil {
		if previousHash != payloadHash {
			c.JSON(http.StatusConflict, gin.H{"error": "request_id was already used for a different action"})
			return
		}
		var results []riskGroupActionResult
		if json.Unmarshal(previous, &results) == nil {
			c.JSON(http.StatusOK, gin.H{"group_id": request.GroupID, "results": results, "idempotent": true})
			return
		}
		c.JSON(http.StatusConflict, gin.H{"error": "request is already being processed"})
		return
	} else if !errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to check action idempotency"})
		return
	}
	reservation, err := m.db.ExecContext(c.Request.Context(), `INSERT INTO custom_registration_risk_group_requests (request_id, group_id, payload_hash) VALUES ($1, $2, $3) ON CONFLICT (request_id) DO NOTHING`, request.RequestID, request.GroupID, payloadHash)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to reserve action request"})
		return
	}
	reserved, err := reservation.RowsAffected()
	if err != nil || reserved != 1 {
		c.JSON(http.StatusConflict, gin.H{"error": "request is already being processed"})
		return
	}
	results := make([]riskGroupActionResult, 0, len(request.UserIDs))
	for _, userID := range request.UserIDs {
		result := riskGroupActionResult{UserID: userID}
		if err := m.applyGroupActions(c, memberSet[userID], request.Actions, request.Reason, request.GroupID, request.RequestID); err != nil {
			result.Error = "action failed; refresh and retry"
			_, _ = m.db.ExecContext(c.Request.Context(), `INSERT INTO custom_registration_risk_audit (user_id, action, reason, group_id, request_id) VALUES ($1, $2, $3, $4, $5)`, userID, "group_action_failed", request.Reason, request.GroupID, request.RequestID)
		} else {
			result.OK = true
		}
		results = append(results, result)
	}
	response, _ := json.Marshal(results)
	if _, err := m.db.ExecContext(c.Request.Context(), `UPDATE custom_registration_risk_group_requests SET response = $2, updated_at = NOW() WHERE request_id = $1 AND payload_hash = $3`, request.RequestID, response, payloadHash); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to store action idempotency"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"group_id": request.GroupID, "results": results, "idempotent": false})
}

func (m *Module) applyGroupActions(c *gin.Context, item riskListItem, actions []string, reason, groupID, requestID string) error {
	tx, err := m.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, action := range actions {
		switch action {
		case "lock", "unlock":
			targetAction := RiskActionManualLock
			if action == "unlock" {
				targetAction = RiskActionManualUnlock
			}
			result, err := tx.ExecContext(c.Request.Context(), `
				INSERT INTO custom_registration_risk_profiles (user_id, risk_action, admin_override, override_reason, risk_expires_at, updated_at)
				SELECT id, $2, $2, $3, NULL, NOW() FROM users WHERE id = $1 AND deleted_at IS NULL
				ON CONFLICT (user_id) DO UPDATE SET
					risk_action = EXCLUDED.risk_action,
					admin_override = EXCLUDED.admin_override,
					override_reason = EXCLUDED.override_reason,
					risk_expires_at = NULL,
					updated_at = NOW()`,
				item.UserID, targetAction, reason)
			if err != nil {
				return err
			}
			count, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if count == 0 {
				return sql.ErrNoRows
			}
			if _, err := tx.ExecContext(c.Request.Context(), `INSERT INTO custom_registration_risk_audit (user_id, action, reason, group_id, request_id) VALUES ($1, $2, $3, $4, $5)`, item.UserID, targetAction, reason, groupID, requestID); err != nil {
				return err
			}
		case "checkin_block", "checkin_unblock":
			blocked := action == "checkin_block"
			checkinReason := ""
			if blocked {
				checkinReason = reason
			}
			result, err := tx.ExecContext(c.Request.Context(), `
				INSERT INTO custom_registration_risk_profiles (user_id, manual_checkin_blocked, manual_checkin_reason, updated_at)
				SELECT id, $2, $3, NOW() FROM users WHERE id = $1 AND deleted_at IS NULL
				ON CONFLICT (user_id) DO UPDATE SET
					manual_checkin_blocked = EXCLUDED.manual_checkin_blocked,
					manual_checkin_reason = EXCLUDED.manual_checkin_reason,
					updated_at = NOW()`, item.UserID, blocked, checkinReason)
			if err != nil {
				return err
			}
			count, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if count == 0 {
				return sql.ErrNoRows
			}
			if _, err := tx.ExecContext(c.Request.Context(), `INSERT INTO custom_registration_risk_audit (user_id, action, reason, group_id, request_id) VALUES ($1, $2, $3, $4, $5)`, item.UserID, "manual_"+action, reason, groupID, requestID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func evidenceForSignals(signals []string) []riskEvidence {
	evidence := make([]riskEvidence, 0, len(signals))
	for _, signal := range signals {
		detail := "unknown"
		switch signal {
		case "exact_fingerprint_repeat":
			detail = "fingerprint_repeat"
		case "api_key_created":
			detail = "api_key_created"
		case "fast_checkin":
			detail = "fast_checkin"
		case "cluster_6h":
			detail = "cluster_6h"
		case "cluster_24h":
			detail = "cluster_24h"
		}
		evidence = append(evidence, riskEvidence{Signal: signal, Detail: detail})
	}
	return evidence
}

func (m *Module) list(c *gin.Context) {
	if m == nil || m.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "registration risk store unavailable"})
		return
	}
	limit := 100
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	offset := 0
	if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}
		offset = parsed
	}
	items, err := m.loadRiskItems(c, limit+1, offset)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to load registration risk profiles"})
		return
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	for i := range items {
		sort.Slice(items[i].RelatedAccounts, func(a, b int) bool {
			return items[i].RelatedAccounts[a].UserID < items[i].RelatedAccounts[b].UserID
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "has_more": hasMore})
}

func scanRiskItem(scanner interface{ Scan(dest ...any) error }) (riskListItem, error) {
	var item riskListItem
	var raw, relatedRaw, eventSourcesRaw, eventCountsRaw, checkinRaw []byte
	if err := scanner.Scan(&item.UserID, &item.Email, &item.Score, &item.Action, &raw, &item.ExpiresAt, &item.PaymentOpen, &item.ManualCheckinBlocked, &item.ManualCheckinReason, &relatedRaw, &item.ProfilePresent, &item.EventOnly, &eventSourcesRaw, &eventCountsRaw, &item.LastEventAt, &checkinRaw); err != nil {
		return riskListItem{}, err
	}
	var signals []string
	if err := json.Unmarshal(raw, &signals); err != nil {
		return riskListItem{}, err
	}
	seen := make(map[string]bool, len(signals))
	for _, signal := range signals {
		if !seen[signal] {
			item.Signals = append(item.Signals, signal)
			seen[signal] = true
		}
	}
	if item.Signals == nil {
		item.Signals = []string{}
	}
	item.Evidence = evidenceForSignals(item.Signals)
	if err := json.Unmarshal(relatedRaw, &item.RelatedAccounts); err != nil {
		return riskListItem{}, err
	}
	if err := json.Unmarshal(eventSourcesRaw, &item.EventSources); err != nil {
		return riskListItem{}, err
	}
	if err := json.Unmarshal(eventCountsRaw, &item.EventCounts); err != nil {
		return riskListItem{}, err
	}
	if err := json.Unmarshal(checkinRaw, &item.CheckinCorrelations); err != nil {
		return riskListItem{}, err
	}
	if item.EventSources == nil {
		item.EventSources = []string{}
	}
	if item.CheckinCorrelations == nil {
		item.CheckinCorrelations = []checkinCorrelation{}
	}
	if item.RelatedAccounts == nil {
		item.RelatedAccounts = []riskRelatedAccount{}
	}
	if item.Action == RiskActionNone {
		item.Action = "observe"
	}
	return item, nil
}

func (m *Module) loadRiskItems(c *gin.Context, limit, offset int) ([]riskListItem, error) {
	rows, err := m.db.QueryContext(c.Request.Context(), riskListQuery, limit, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]riskListItem, 0)
	for rows.Next() {
		item, err := scanRiskItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (m *Module) listGroups(c *gin.Context) {
	if m == nil || m.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "registration risk store unavailable"})
		return
	}
	limit := 25
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	offset := 0
	if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}
		offset = parsed
	}
	items, err := m.loadRiskItems(c, maxRiskGroupCandidates+1, 0)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to load registration risk groups"})
		return
	}
	partial := riskItemsPartial(items)
	if len(items) > maxRiskGroupCandidates {
		items = items[:maxRiskGroupCandidates]
	}
	groups := buildRiskGroups(items, partial)
	summary := summarizeRiskGroups(groups)
	pendingRaw := strings.ToLower(strings.TrimSpace(c.Query("pending_only")))
	filter := riskGroupFilter{
		Search:      strings.TrimSpace(c.Query("search")),
		Category:    strings.TrimSpace(c.Query("category")),
		GroupType:   strings.TrimSpace(c.Query("group_type")),
		PendingOnly: pendingRaw == "true" || pendingRaw == "1",
	}
	filtered := filterRiskGroups(groups, filter)
	filteredTotal := len(filtered)
	if offset >= len(filtered) {
		filtered = []riskGroup{}
	} else {
		filtered = filtered[offset:]
	}
	hasMore := len(filtered) > limit
	if hasMore {
		filtered = filtered[:limit]
	}
	c.JSON(http.StatusOK, gin.H{
		"groups":         filtered,
		"has_more":       hasMore,
		"partial":        partial,
		"snapshot_at":    time.Now().UTC(),
		"summary":        summary,
		"filtered_total": filteredTotal,
	})
}

func riskItemsPartial(items []riskListItem) bool {
	partial := len(items) > maxRiskGroupCandidates
	if partial {
		items = items[:maxRiskGroupCandidates]
	}
	known := make(map[int64]bool, len(items))
	for _, item := range items {
		known[item.UserID] = true
	}
	for _, item := range items {
		if len(item.RelatedAccounts) >= 50 || len(item.CheckinCorrelations) >= 50 {
			return true
		}
		for _, peer := range item.RelatedAccounts {
			if !known[peer.UserID] {
				return true
			}
		}
		for _, peer := range item.CheckinCorrelations {
			if !known[peer.UserID] {
				return true
			}
		}
	}
	return partial
}

type manualRiskUser struct {
	UserID               int64  `json:"user_id"`
	Email                string `json:"email"`
	ManualCheckinBlocked bool   `json:"manual_checkin_blocked"`
	ManualCheckinReason  string `json:"manual_checkin_reason"`
}

func (m *Module) searchUser(c *gin.Context) {
	if m == nil || m.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "registration risk store unavailable"})
		return
	}
	query := strings.TrimSpace(c.Query("query"))
	if query == "" || utf8.RuneCountInString(query) > 254 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query must contain 1 to 254 characters"})
		return
	}
	var user manualRiskUser
	var err error
	if userID, parseErr := strconv.ParseInt(query, 10, 64); parseErr == nil {
		if userID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
			return
		}
		err = m.db.QueryRowContext(c.Request.Context(), `
			SELECT u.id, u.email, COALESCE(p.manual_checkin_blocked, FALSE), COALESCE(p.manual_checkin_reason, '')
			FROM users u
			LEFT JOIN custom_registration_risk_profiles p ON p.user_id = u.id
			WHERE u.id = $1 AND u.deleted_at IS NULL`, userID).
			Scan(&user.UserID, &user.Email, &user.ManualCheckinBlocked, &user.ManualCheckinReason)
	} else {
		err = m.db.QueryRowContext(c.Request.Context(), `
			SELECT u.id, u.email, COALESCE(p.manual_checkin_blocked, FALSE), COALESCE(p.manual_checkin_reason, '')
			FROM users u
			LEFT JOIN custom_registration_risk_profiles p ON p.user_id = u.id
			WHERE LOWER(u.email) = LOWER($1) AND u.deleted_at IS NULL`, query).
			Scan(&user.UserID, &user.Email, &user.ManualCheckinBlocked, &user.ManualCheckinReason)
	}
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to search user"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (m *Module) resolveActiveUserID(c *gin.Context, query string) (int64, error) {
	if userID, parseErr := strconv.ParseInt(query, 10, 64); parseErr == nil {
		if userID <= 0 {
			return 0, errors.New("invalid user_id")
		}
		var foundID int64
		err := m.db.QueryRowContext(c.Request.Context(), `SELECT id FROM users WHERE id = $1 AND deleted_at IS NULL`, userID).Scan(&foundID)
		return foundID, err
	}
	var foundID int64
	err := m.db.QueryRowContext(c.Request.Context(), `SELECT id FROM users WHERE LOWER(email) = LOWER($1) AND deleted_at IS NULL`, query).Scan(&foundID)
	return foundID, err
}

func (m *Module) loadRiskAudit(c *gin.Context, userID int64, limit int) ([]riskAuditItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := m.db.QueryContext(c.Request.Context(), `
		SELECT id, COALESCE(user_id, 0), action, reason, risk_score, COALESCE(signals, '[]'::jsonb), group_id, request_id, created_at
		FROM custom_registration_risk_audit
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]riskAuditItem, 0)
	for rows.Next() {
		var entry riskAuditItem
		var rawSignals []byte
		var action string
		var groupID, requestID string
		if err := rows.Scan(&entry.ID, &entry.UserID, &action, &entry.Reason, &entry.RiskScore, &rawSignals, &groupID, &requestID, &entry.CreatedAt); err != nil {
			return nil, err
		}
		entry.Action = action
		entry.GroupID = groupID
		entry.RequestID = requestID
		if len(rawSignals) > 0 {
			_ = json.Unmarshal(rawSignals, &entry.Signals)
		}
		if entry.Signals == nil {
			entry.Signals = []string{}
		}
		items = append(items, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (m *Module) inspectUser(c *gin.Context) {
	if m == nil || m.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "registration risk store unavailable"})
		return
	}
	query := strings.TrimSpace(c.Query("query"))
	if query == "" || utf8.RuneCountInString(query) > 254 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query must contain 1 to 254 characters"})
		return
	}
	userID, err := m.resolveActiveUserID(c, query)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if err.Error() == "invalid user_id" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to search user"})
		return
	}
	item, err := scanRiskItem(m.db.QueryRowContext(c.Request.Context(), riskInspectQuery, userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to load registration risk profile"})
		return
	}
	audit, err := m.loadRiskAudit(c, userID, 50)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to load registration risk audit"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"item": item, "audit": audit})
}

func (m *Module) listAudit(c *gin.Context) {
	if m == nil || m.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "registration risk store unavailable"})
		return
	}
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	limit := 50
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, parseErr := strconv.Atoi(raw); parseErr == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	items, err := m.loadRiskAudit(c, userID, limit)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to load registration risk audit"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user_id": userID, "items": items})
}

func (m *Module) manualCheckinBlock(c *gin.Context) {
	var body struct {
		UserID int64  `json:"user_id"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	body.Reason = strings.TrimSpace(body.Reason)
	if body.UserID <= 0 || body.Reason == "" || utf8.RuneCountInString(body.Reason) > 500 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id must be positive and reason must contain 1 to 500 characters"})
		return
	}
	if m == nil || m.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "registration risk store unavailable"})
		return
	}
	if err := m.setManualCheckinBlock(c, body.UserID, true, body.Reason); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to add manual check-in restriction"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user_id": body.UserID, "manual_checkin_blocked": true})
}

func (m *Module) removeManualCheckinBlock(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	body.Reason = strings.TrimSpace(body.Reason)
	if body.Reason == "" || utf8.RuneCountInString(body.Reason) > 500 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reason must contain 1 to 500 characters"})
		return
	}
	if m == nil || m.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "registration risk store unavailable"})
		return
	}
	if err := m.setManualCheckinBlock(c, userID, false, body.Reason); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "manual check-in restriction not found"})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to remove manual check-in restriction"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user_id": userID, "manual_checkin_blocked": false})
}

func (m *Module) setManualCheckinBlock(c *gin.Context, userID int64, blocked bool, reason string) error {
	tx, err := m.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	action := "manual_checkin_unblock"
	if blocked {
		action = "manual_checkin_block"
		result, err := tx.ExecContext(c.Request.Context(), `
			INSERT INTO custom_registration_risk_profiles (user_id, manual_checkin_blocked, manual_checkin_reason, updated_at)
			SELECT id, TRUE, $2, NOW() FROM users WHERE id = $1 AND deleted_at IS NULL
			ON CONFLICT (user_id) DO UPDATE SET
				manual_checkin_blocked = TRUE, manual_checkin_reason = EXCLUDED.manual_checkin_reason, updated_at = NOW()`,
			userID, reason)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count == 0 {
			return sql.ErrNoRows
		}
	} else {
		result, err := tx.ExecContext(c.Request.Context(), `
			UPDATE custom_registration_risk_profiles
			SET manual_checkin_blocked = FALSE, manual_checkin_reason = '', updated_at = NOW()
			WHERE user_id = $1`, userID)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count == 0 {
			return sql.ErrNoRows
		}
	}
	if _, err := tx.ExecContext(c.Request.Context(), `
		INSERT INTO custom_registration_risk_audit (user_id, action, reason)
		VALUES ($1, $2, $3)`, userID, action, reason); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *Module) updateOverride(c *gin.Context, action string) {
	if m == nil || m.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "registration risk store unavailable"})
		return
	}
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	body.Reason = strings.TrimSpace(body.Reason)
	if body.Reason == "" || utf8.RuneCountInString(body.Reason) > 500 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reason must contain 1 to 500 characters"})
		return
	}
	tx, err := m.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to update registration risk profile"})
		return
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(c.Request.Context(), `
		INSERT INTO custom_registration_risk_profiles (user_id, risk_action, admin_override, override_reason, risk_expires_at, updated_at)
		SELECT id, $2, $2, $3, NULL, NOW() FROM users WHERE id = $1 AND deleted_at IS NULL
		ON CONFLICT (user_id) DO UPDATE SET
			risk_action = EXCLUDED.risk_action,
			admin_override = EXCLUDED.admin_override,
			override_reason = EXCLUDED.override_reason,
			risk_expires_at = NULL,
			updated_at = NOW()`, userID, action, body.Reason)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to update registration risk profile"})
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to update registration risk profile"})
		return
	}
	if count == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "registration risk profile not found"})
		return
	}
	if _, err := tx.ExecContext(c.Request.Context(), `INSERT INTO custom_registration_risk_audit (user_id, action, reason) VALUES ($1, $2, $3)`, userID, action, body.Reason); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to audit registration risk override"})
		return
	}
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to commit registration risk override"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user_id": userID, "action": action})
}

func (m *Module) unlock(c *gin.Context) { m.updateOverride(c, RiskActionManualUnlock) }
func (m *Module) lock(c *gin.Context)   { m.updateOverride(c, RiskActionManualLock) }
