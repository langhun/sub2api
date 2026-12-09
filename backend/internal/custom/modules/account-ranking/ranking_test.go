package accountranking

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCooldownIsSharedAndRecoveryHasOneProbe(t *testing.T) {
	var store Store
	scope := Scope{GroupID: 1, Model: "model", Endpoint: "/chat", Stream: true}
	now := time.Unix(1000, 0)
	first, _ := store.Begin(scope, 12, 1, now)
	inFlight, _ := store.Begin(scope, 12, 3, now)
	store.Finish(first, UpstreamFailed, 0, now.Add(time.Second))
	store.Finish(inFlight, Succeeded, time.Millisecond, now.Add(2*time.Second))
	if score, exists := store.Snapshot(scope, 2, now.Add(2*time.Second))[12]; !exists || score != 0 {
		t.Fatalf("late success removed another request's cooldown: %v", store.Snapshot(scope, 2, now.Add(2*time.Second)))
	}
	if _, ok := store.Begin(scope, 12, 2, now.Add(2*time.Second)); ok {
		t.Fatal("another request entered during cooldown")
	}
	if _, ok := store.Begin(scope, 12, 1, now.Add(2*time.Second)); !ok {
		t.Fatal("the failing request lost its existing retry")
	}
	other := scope
	other.Model = "other-model"
	if _, ok := store.Begin(other, 12, 2, now.Add(2*time.Second)); !ok {
		t.Fatal("cooldown leaked to an unrelated model")
	}

	probeAt := now.Add(16 * time.Second)
	var admitted atomic.Int32
	var probe Attempt
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			if attempt, ok := store.Begin(scope, 12, uint64(i+10), probeAt); ok {
				admitted.Add(1)
				probe = attempt
			}
		})
	}
	wg.Wait()
	if admitted.Load() != 1 {
		t.Fatalf("want a single recovery probe, got %d", admitted.Load())
	}
	store.Finish(probe, Unobserved, 0, probeAt.Add(time.Second))
	next, ok := store.Begin(scope, 12, 30, probeAt.Add(time.Second))
	if !ok {
		t.Fatal("request cancellation should release the probe")
	}
	store.Finish(next, Succeeded, time.Millisecond, probeAt.Add(2*time.Second))
	if _, ok := store.Begin(scope, 12, 31, probeAt.Add(3*time.Second)); !ok {
		t.Fatal("successful probe did not restore the account")
	}
}

func TestSustainedSlowFirstTokenDemotesAndFastOutputRestores(t *testing.T) {
	var store Store
	scope := Scope{GroupID: 1, Model: "model", Endpoint: "/chat", Stream: true}
	now := time.Unix(1000, 0)
	for i := range 3 {
		a, _ := store.Begin(scope, 12, uint64(i+1), now)
		now = now.Add(10 * time.Second)
		store.Finish(a, Succeeded, 9*time.Second, now)
		if score := store.Snapshot(scope, 10, now)[12]; score != NeutralScore-20*(i+1) {
			t.Fatalf("sample %d: unexpected score %d", i+1, score)
		}
	}
	a, ok := store.Begin(scope, 12, 10, now)
	if !ok {
		t.Fatal("a slow account must still be usable when there is no alternative")
	}
	store.Finish(a, Succeeded, time.Second, now.Add(time.Second))
	if _, found := store.Snapshot(scope, 11, now.Add(time.Second))[12]; found {
		t.Fatal("normal first output did not restore the score")
	}
}

func TestSlowPriorityRecoversWithoutTraffic(t *testing.T) {
	var store Store
	scope := Scope{GroupID: 1, Model: "model", Endpoint: "/chat", Stream: true}
	now := time.Unix(1000, 0)
	for range 3 {
		a, _ := store.Begin(scope, 12, 1, now)
		now = now.Add(10 * time.Second)
		store.Finish(a, Succeeded, 9*time.Second, now)
	}
	for i, want := range []int{40, 60, 80, 0} {
		scores := store.Snapshot(scope, 2, now.Add(time.Duration(i)*time.Minute))
		if got := scores[12]; got != want {
			t.Fatalf("after %d minutes, got %v, want score %d (zero means absent)", i, scores, want)
		}
	}
}

func TestCooldownBackoffAndRecovery(t *testing.T) {
	var store Store
	scope := Scope{GroupID: 1, Model: "model", Endpoint: "/chat"}
	now := time.Unix(1000, 0)
	const account = 42
	attempt, _ := store.Begin(scope, account, 1, now)
	for i, duration := range []time.Duration{15, 30, 60, 120, 120} {
		store.Finish(attempt, UpstreamFailed, 0, now)
		now = now.Add(duration * time.Second)
		if _, ok := store.Begin(scope, account, 100, now.Add(-time.Nanosecond)); ok {
			t.Fatalf("round %d: cooldown ended earlier than %ds", i, duration)
		}
		var ok bool
		attempt, ok = store.Begin(scope, account, uint64(i+2), now)
		if !ok {
			t.Fatalf("round %d: recovery probe not admitted at %ds", i, duration)
		}
	}
	store.Finish(attempt, Succeeded, 0, now.Add(time.Second))
	if _, ok := store.Begin(scope, account, 100, now.Add(time.Second)); !ok {
		t.Fatal("account remained closed after successful recovery")
	}
}

func TestRecoveryOffersColdAccountBeforeNormalPriorityAndLimitsWarmupTraffic(t *testing.T) {
	var store Store
	scope := Scope{GroupID: 1, Model: "model", Endpoint: "/chat", Stream: true}
	now := time.Unix(1000, 0)
	const cold, healthy = int64(42), int64(10)
	a, _ := store.Begin(scope, cold, 1, now)
	store.Finish(a, UpstreamFailed, 0, now)
	if got := store.RecoveryCandidate(scope, nil, now.Add(14*time.Second)); got != 0 {
		t.Fatalf("cooling account offered for recovery: %d", got)
	}

	now = now.Add(15 * time.Second)
	if got := store.RecoveryCandidate(scope, map[int64]struct{}{cold: {}}, now); got != 0 {
		t.Fatalf("recovery ignored this request's account exclusions: %d", got)
	}
	if got := store.RecoveryCandidate(scope, nil, now); got != cold {
		t.Fatalf("account %d never got a dedicated recovery opportunity, got %d", cold, got)
	}
	probe, ok := store.Begin(scope, cold, 2, now)
	if !ok {
		t.Fatal("selected recovery probe was rejected")
	}
	store.Finish(probe, Succeeded, time.Second, now.Add(time.Second))
	now = now.Add(2 * time.Second)
	if score := store.Snapshot(scope, 3, now)[cold]; score <= 0 || score >= NeutralScore {
		t.Fatalf("one probe should leave the account on limited traffic, score=%d", score)
	}
	if score := store.Snapshot(scope, 3, now)[healthy]; score != 0 {
		t.Fatalf("healthy account should have no penalty, score=%d", score)
	}
	bound := store.BeginBound(scope, cold, 3, now)
	store.Finish(bound, Succeeded, time.Second, now)
	for stage, gap := range []int{20, 5} {
		for request := 1; request <= gap; request++ {
			want := int64(0)
			if request == gap {
				want = cold
			}
			if got := store.RecoveryCandidate(scope, nil, now); got != want {
				t.Fatalf("stage %d opportunity %d: got %d, want %d", stage, request, got, want)
			}
		}
		probe, ok = store.Begin(scope, cold, uint64(stage+4), now)
		if !ok {
			t.Fatal("warmup probe was rejected")
		}
		store.Finish(probe, Succeeded, time.Second, now.Add(time.Second))
		now = now.Add(2 * time.Second)
	}
	if score, found := store.Snapshot(scope, 6, now)[cold]; found {
		t.Fatalf("healthy probe series did not restore normal scheduling, score=%d", score)
	}
}

func TestRecoveryRotatesPastAnIneligibleAccount(t *testing.T) {
	var store Store
	scope := Scope{GroupID: 1, Model: "model", Endpoint: "/chat"}
	now := time.Unix(1000, 0)
	for _, id := range []int64{42, 43} {
		attempt, _ := store.Begin(scope, id, uint64(id), now)
		store.Finish(attempt, UpstreamFailed, 0, now)
	}
	if id := store.RecoveryCandidate(scope, nil, now.Add(16*time.Second)); id != 42 {
		t.Fatalf("first offer went to %d", id)
	}
	// Filtering rejected the first candidate without starting a probe.
	if id := store.RecoveryCandidate(scope, nil, now.Add(21*time.Second)); id != 43 {
		t.Fatalf("ineligible candidate starved another account: %d", id)
	}
}
