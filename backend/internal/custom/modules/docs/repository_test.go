package docs

import (
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRepositoryListKeepsArchivedRevisionsOutOfCurrent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("open mock database: %v", err)
	}
	defer func() { _ = db.Close() }()

	const optionalReviewer = `COALESCE\(NULLIF\(reviewer\.username, ''\), 'user #' \|\| reviewer\.id::text, ''\)`
	revisions := sqlmock.NewRows([]string{
		"id", "slug", "locale", "content", "edit_summary", "author_user_id",
		"author_name", "created_at", "status", "reviewer_name", "reviewed_at", "review_note", "archived",
	})
	createdAt := time.Date(2026, time.August, 17, 0, 0, 0, 0, time.UTC)
	revisions.AddRow(int64(3), "grok", "zh", "pending edit", "", int64(12), "Reader", createdAt, "pending", "", nil, "", true)
	revisions.AddRow(int64(2), "grok", "zh", "old article", "", int64(12), "Reader", createdAt, "approved", "", nil, "", true)
	mock.ExpectQuery(optionalReviewer+`.*AND \(d\.status = 'approved' OR d\.author_user_id = \$3 OR \$4\)`).
		WithArgs("grok", "zh", int64(12), false, MaxHistoryItems).
		WillReturnRows(revisions)
	mock.ExpectQuery(optionalReviewer+`.*AND d\.status = 'approved' AND NOT d\.archived`).
		WithArgs("grok", "zh").
		WillReturnError(sql.ErrNoRows)

	result, err := NewRepository(db).List(t.Context(), "grok", "zh", 12, false)
	if err != nil {
		t.Fatalf("list revisions: %v", err)
	}
	if result.Current != nil || len(result.History) != 2 {
		t.Fatalf("unexpected revision selection: %+v", result)
	}
	for _, revision := range result.History {
		if !revision.Archived || revision.ReviewerName != "" {
			t.Fatalf("unexpected history entry: %+v", revision)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
