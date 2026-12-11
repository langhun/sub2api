package groupplatformrouting

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type groupReader interface {
	GetByIDLite(context.Context, int64) (*service.Group, error)
}

type Module struct {
	db     *sql.DB
	groups groupReader
	simple bool

	mu        sync.Mutex
	enabled   map[int64]bool
	expiresAt time.Time
}

func NewModule(db *sql.DB, groups groupReader, simple bool) *Module {
	return &Module{db: db, groups: groups, simple: simple}
}

func (m *Module) Enabled(ctx context.Context, id int64) bool {
	if m.simple {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if time.Now().After(m.expiresAt) {
		enabled, err := m.readEnabled(ctx)
		if err != nil {
			slog.Warn("load group platform routing switches", "error", err)
			m.enabled = nil
			m.expiresAt = time.Now().Add(time.Second)
			return false
		}
		m.enabled = enabled
		m.expiresAt = time.Now().Add(5 * time.Second)
	}
	return m.enabled[id]
}

func (m *Module) readEnabled(ctx context.Context) (map[int64]bool, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	rows, err := m.db.QueryContext(ctx, "SELECT group_id FROM custom_group_platform_routing")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	enabled := make(map[int64]bool)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		enabled[id] = true
	}
	return enabled, rows.Err()
}

func (m *Module) RegisterRoutes(admin *gin.RouterGroup) {
	admin.GET("/group-platform-routing", m.list)
	admin.PUT("/group-platform-routing/:id", m.update)
}

func (m *Module) list(c *gin.Context) {
	ids := make([]int64, 0)
	if !m.simple {
		enabled, err := m.readEnabled(c.Request.Context())
		if err != nil {
			response.Error(c, http.StatusServiceUnavailable, "Group routing settings are unavailable")
			return
		}
		for id := range enabled {
			ids = append(ids, id)
		}
	}
	response.Success(c, gin.H{"group_ids": ids})
}

func (m *Module) update(c *gin.Context) {
	if m.simple {
		response.Error(c, http.StatusBadRequest, "Group platform routing requires standard mode")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		Enabled *bool `json:"enabled" binding:"required"`
	}
	if err != nil || id <= 0 || c.ShouldBindJSON(&req) != nil {
		response.Error(c, http.StatusBadRequest, "A group ID and an enabled value are required")
		return
	}
	group, err := m.groups.GetByIDLite(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if *req.Enabled && (!domain.IsConcretePlatform(group.Platform) || group.Platform == service.PlatformOpenAI || group.ClaudeCodeOnly) {
		response.Error(c, http.StatusBadRequest, "This group does not support cross-platform routing")
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if *req.Enabled {
		_, err = m.db.ExecContext(c.Request.Context(), `
			INSERT INTO custom_group_platform_routing (group_id) VALUES ($1) ON CONFLICT DO NOTHING`, id)
	} else {
		_, err = m.db.ExecContext(c.Request.Context(), "DELETE FROM custom_group_platform_routing WHERE group_id = $1", id)
	}
	if err != nil {
		response.Error(c, http.StatusServiceUnavailable, "Could not update group routing")
		return
	}
	m.expiresAt = time.Time{}
	response.Success(c, gin.H{"enabled": *req.Enabled})
}
