package migrations

import (
	"strings"
	"testing"
)

func TestRegistrationClusterRiskMigrationIsAdditiveAndHasAuditState(t *testing.T) {
	content, err := files.ReadFile("010_registration_cluster_risk.sql")
	if err != nil {
		t.Fatalf("read cluster risk migration: %v", err)
	}
	sql := string(content)
	for _, expected := range []string{
		"custom_registration_cluster_events",
		"custom_registration_risk_profiles",
		"custom_registration_risk_audit",
		"network_hash TEXT NOT NULL",
		"user_agent_hash TEXT NOT NULL",
		"payment_unlocked BOOLEAN",
		"override_reason TEXT",
	} {
		if !strings.Contains(sql, expected) {
			t.Fatalf("cluster risk migration missing %q", expected)
		}
	}
	if strings.Contains(sql, "DROP TABLE") || strings.Contains(sql, "TRUNCATE") {
		t.Fatal("cluster risk migration must be additive")
	}
}

func TestManualCheckinBlockMigrationAddsIndependentAuditedRestriction(t *testing.T) {
	content, err := files.ReadFile("023_registration_manual_checkin_block.sql")
	if err != nil {
		t.Fatalf("read manual check-in migration: %v", err)
	}
	sql := string(content)
	for _, expected := range []string{
		"ADD COLUMN IF NOT EXISTS manual_checkin_blocked BOOLEAN NOT NULL DEFAULT FALSE",
		"ADD COLUMN IF NOT EXISTS manual_checkin_reason TEXT NOT NULL DEFAULT ''",
	} {
		if !strings.Contains(sql, expected) {
			t.Fatalf("manual check-in migration missing %q", expected)
		}
	}
	if strings.Contains(sql, "DROP TABLE") || strings.Contains(sql, "TRUNCATE") {
		t.Fatal("manual check-in migration must preserve existing data")
	}
}

func TestRegistrationRiskGroupReviewMigrationAddsAuditAndIdempotency(t *testing.T) {
	content, err := files.ReadFile("026_registration_risk_group_review.sql")
	if err != nil {
		t.Fatalf("read group review migration: %v", err)
	}
	sql := string(content)
	for _, expected := range []string{
		"ADD COLUMN IF NOT EXISTS group_id",
		"ADD COLUMN IF NOT EXISTS request_id",
		"custom_registration_risk_group_requests",
		"payload_hash TEXT NOT NULL",
		"response JSONB",
	} {
		if !strings.Contains(sql, expected) {
			t.Fatalf("group review migration missing %q", expected)
		}
	}
	if strings.Contains(sql, "DROP TABLE") || strings.Contains(sql, "TRUNCATE") {
		t.Fatal("group review migration must preserve existing data")
	}
}
