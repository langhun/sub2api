package groupplatformrouting

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type groupReaderStub struct{}

func (groupReaderStub) GetByIDLite(_ context.Context, id int64) (*service.Group, error) {
	return &service.Group{ID: id, Platform: service.PlatformGemini}, nil
}

func TestAdminToggleChangesRoutingPolicy(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	module := NewModule(db, groupReaderStub{}, false)
	router := gin.New()
	module.RegisterRoutes(router.Group("/admin"))
	ctx := context.Background()

	mock.ExpectQuery("SELECT group_id FROM custom_group_platform_routing").WillReturnRows(sqlmock.NewRows([]string{"group_id"}))
	require.False(t, module.Enabled(ctx, 42))

	toggle := func(value string) {
		req := httptest.NewRequest(http.MethodPut, "/admin/group-platform-routing/42", strings.NewReader(value))
		req.Header.Set("Content-Type", "application/json")
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		require.Equal(t, http.StatusOK, out.Code, out.Body.String())
	}
	mock.ExpectExec("INSERT INTO custom_group_platform_routing").WithArgs(int64(42)).WillReturnResult(sqlmock.NewResult(0, 1))
	toggle(`{"enabled":true}`)
	mock.ExpectQuery("SELECT group_id FROM custom_group_platform_routing").WillReturnRows(sqlmock.NewRows([]string{"group_id"}).AddRow(42))
	require.True(t, module.Enabled(ctx, 42))
	require.False(t, module.Enabled(ctx, 41))

	mock.ExpectExec("DELETE FROM custom_group_platform_routing").WithArgs(int64(42)).WillReturnResult(sqlmock.NewResult(0, 1))
	toggle(`{"enabled":false}`)
	mock.ExpectQuery("SELECT group_id FROM custom_group_platform_routing").WillReturnRows(sqlmock.NewRows([]string{"group_id"}))
	require.False(t, module.Enabled(ctx, 42))
	require.NoError(t, mock.ExpectationsWereMet())
}
