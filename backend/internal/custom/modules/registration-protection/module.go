package registrationprotection

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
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
	group.GET("/search", m.searchUser)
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
	rows, err := m.db.QueryContext(c.Request.Context(), riskListQuery, limit+1, offset)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to load registration risk profiles"})
		return
	}
	defer func() { _ = rows.Close() }()
	items := make([]riskListItem, 0)
	for rows.Next() {
		var item riskListItem
		var raw []byte
		var relatedRaw []byte
		var eventSourcesRaw []byte
		var eventCountsRaw []byte
		var checkinRaw []byte
		if err := rows.Scan(&item.UserID, &item.Email, &item.Score, &item.Action, &raw, &item.ExpiresAt, &item.PaymentOpen, &item.ManualCheckinBlocked, &item.ManualCheckinReason, &relatedRaw, &item.ProfilePresent, &item.EventOnly, &eventSourcesRaw, &eventCountsRaw, &item.LastEventAt, &checkinRaw); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode registration risk profile"})
			return
		}
		var signals []string
		if err := json.Unmarshal(raw, &signals); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode registration risk signals"})
			return
		}
		item.Signals = make([]string, 0, len(signals))
		seen := make(map[string]bool, len(signals))
		for _, signal := range signals {
			if !seen[signal] {
				item.Signals = append(item.Signals, signal)
				seen[signal] = true
			}
		}
		item.Evidence = evidenceForSignals(item.Signals)
		if err := json.Unmarshal(relatedRaw, &item.RelatedAccounts); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode related registration accounts"})
			return
		}
		if err := json.Unmarshal(eventSourcesRaw, &item.EventSources); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode registration risk event sources"})
			return
		}
		if err := json.Unmarshal(eventCountsRaw, &item.EventCounts); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode registration risk event counts"})
			return
		}
		if err := json.Unmarshal(checkinRaw, &item.CheckinCorrelations); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode check-in correlations"})
			return
		}
		if item.EventSources == nil {
			item.EventSources = make([]string, 0)
		}
		if item.CheckinCorrelations == nil {
			item.CheckinCorrelations = make([]checkinCorrelation, 0)
		}
		if item.Action == RiskActionNone {
			item.Action = "observe"
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to read registration risk profiles"})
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
			WHERE user_id = $1 AND manual_checkin_blocked = TRUE`, userID)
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
		UPDATE custom_registration_risk_profiles
		SET risk_action = $2, admin_override = $2, override_reason = $3, risk_expires_at = NULL, updated_at = NOW()
		WHERE user_id = $1`, userID, action, body.Reason)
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
