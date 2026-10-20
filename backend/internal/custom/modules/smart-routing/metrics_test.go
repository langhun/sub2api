package smartrouting

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestMetricsSnapshot(t *testing.T) {
	m := &routingMetrics{}

	// 记录一些指标
	m.recordDecisionByStrategy("auto")
	m.recordDecisionByStrategy("price")
	m.recordDecisionOutcome(true, false)
	m.recordFallbackDepth(0)
	m.recordFallbackDepth(1)
	m.recordRankDuration(1000) // 1ms = 1000us
	m.recordStatsSlowQuery()

	snapshot := m.Snapshot()

	if snapshot.DecisionsTotalAuto != 1 {
		t.Errorf("expected 1 auto decision, got %d", snapshot.DecisionsTotalAuto)
	}

	if snapshot.DecisionsTotalPrice != 1 {
		t.Errorf("expected 1 price decision, got %d", snapshot.DecisionsTotalPrice)
	}

	if snapshot.DecisionsSucceeded != 1 {
		t.Errorf("expected 1 succeeded decision, got %d", snapshot.DecisionsSucceeded)
	}

	if snapshot.FallbackDepth0 != 1 {
		t.Errorf("expected 1 fallback depth 0, got %d", snapshot.FallbackDepth0)
	}

	if snapshot.FallbackDepth1 != 1 {
		t.Errorf("expected 1 fallback depth 1, got %d", snapshot.FallbackDepth1)
	}

	if snapshot.RankDurationAvgUs != 1000 {
		t.Errorf("expected avg duration 1000us, got %d", snapshot.RankDurationAvgUs)
	}

	if snapshot.StatsSlowCount != 1 {
		t.Errorf("expected 1 slow query, got %d", snapshot.StatsSlowCount)
	}
}

func TestRecordRoutingOutcomeRecordsOneTerminalResultAndFallbackDepth(t *testing.T) {
	m := &Module{metrics: &routingMetrics{}}

	record := func(requestID string, switches int, noRoute bool) context.Context {
		state := &service.SmartRoutingRequestState{
			SmartRoutingActive: true,
			NoRoute:            noRoute,
			GroupSwitches:      switches,
			Observer:           m,
		}
		ctx := context.WithValue(context.Background(), ctxkey.RequestID, requestID)
		ctx = service.WithAPIKeyContext(ctx, &service.APIKey{ID: 1})
		ctx = service.WithSmartRoutingState(ctx, state)
		return ctx
	}

	successCtx := record("success", 0, false)
	service.RecordSmartRoutingOutcome(successCtx, true, 1, 10, 0)
	service.RecordSmartRoutingOutcome(successCtx, false, 2, 20, 0)
	service.RecordSmartRoutingOutcome(record("failure", 1, false), false, 1, 10, 0)
	service.RecordSmartRoutingOutcome(record("no-route", 3, true), false, 0, 0, 0)

	snapshot := m.SnapshotMetrics()
	if snapshot.DecisionsSucceeded != 1 || snapshot.DecisionsFailed != 1 || snapshot.DecisionsNoRoute != 1 {
		t.Fatalf("terminal outcome counts = succeeded:%d failed:%d no_route:%d, want 1/1/1",
			snapshot.DecisionsSucceeded, snapshot.DecisionsFailed, snapshot.DecisionsNoRoute)
	}
	if snapshot.FallbackDepth0 != 1 || snapshot.FallbackDepth1 != 1 || snapshot.FallbackDepth2 != 0 || snapshot.FallbackDepth3Plus != 1 {
		t.Fatalf("fallback counts = %d/%d/%d/%d, want 1/1/0/1",
			snapshot.FallbackDepth0, snapshot.FallbackDepth1, snapshot.FallbackDepth2, snapshot.FallbackDepth3Plus)
	}
}

func TestWeightNormalization(t *testing.T) {
	// 这个测试需要在前端，这里仅作占位
	t.Skip("Weight normalization is tested in frontend")
}
