// Package accountranking keeps recent account quality separate from operator
// configuration. It has no dependencies on gateway scheduling or persistence.
package accountranking

import (
	"sync"
	"time"
)

const (
	NeutralScore          = 100
	slowFirstToken        = 8 * time.Second
	slowDecay             = time.Minute
	sampleTTL             = 5 * time.Minute
	recoveryStateTTL      = 30 * time.Minute
	recoveryTTL           = 5 * time.Minute
	recoveryScore         = 20
	recoveryOfferInterval = time.Second
	maxEntries            = 8192
)

type Scope struct {
	GroupID  int64
	Model    string
	Endpoint string
	Stream   bool
}

type entry struct {
	updated, ignoreBefore, cooldownUntil, probeUntil time.Time
	nextOffer                                        time.Time
	owner, probe                                     uint64
	failures, slowSamples                            int
	recoveryStage, recoveryRequests                  int
}

type Store struct {
	mu       sync.Mutex
	scopes   map[Scope]map[int64]entry
	size     int
	lastTrim time.Time
	next     uint64
}

type Outcome uint8

const (
	Unobserved Outcome = iota
	Succeeded
	UpstreamFailed
)

type Attempt struct {
	scope   Scope
	account int64
	request uint64
	probe   uint64
	started time.Time
}

func slowPenalty(e entry, now time.Time) int {
	return max(0, e.slowSamples-max(0, int(now.Sub(e.updated)/slowDecay)))
}

func (e entry) expired(now time.Time) bool {
	ttl := sampleTTL
	if e.failures > 0 {
		ttl = recoveryStateTTL
	}
	return now.Sub(e.updated) >= ttl && !e.probeUntil.After(now)
}

// RecoveryCandidate offers one due account independently of configured
// priority. Normal selection still offers recovering accounts as a last resort.
func (s *Store) RecoveryCandidate(scope Scope, excluded map[int64]struct{}, now time.Time) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	bucket := s.scopes[scope]
	var selected int64
	var lastOffered, updated time.Time
	for id, e := range bucket {
		if _, skip := excluded[id]; skip || e.failures == 0 || e.expired(now) ||
			e.cooldownUntil.After(now) || e.probeUntil.After(now) || e.nextOffer.After(now) {
			continue
		}
		var gap int
		switch e.recoveryStage {
		case 1:
			gap = 20
		case 2:
			gap = 5
		}
		if e.recoveryRequests < gap {
			e.recoveryRequests++
			bucket[id] = e
		}
		if e.recoveryRequests < gap {
			continue
		}
		// Rotate past candidates that last time were busy, unavailable for
		// this group, or disabled. Their older failure must not starve peers.
		if selected == 0 || e.nextOffer.Before(lastOffered) ||
			(e.nextOffer.Equal(lastOffered) && (e.updated.Before(updated) || e.updated.Equal(updated) && id < selected)) {
			selected, lastOffered, updated = id, e.nextOffer, e.updated
		}
	}
	if selected != 0 {
		e := bucket[selected]
		e.recoveryRequests = 0
		e.nextOffer = now.Add(recoveryOfferInterval)
		bucket[selected] = e
	}
	return selected
}

// Snapshot returns non-neutral scores. The failing request retains its
// existing same-account retry.
func (s *Store) Snapshot(scope Scope, request uint64, now time.Time) map[int64]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	var scores map[int64]int
	for id, e := range s.scopes[scope] {
		if e.expired(now) {
			continue
		}
		score := NeutralScore - 20*slowPenalty(e, now)
		if e.probeUntil.After(now) || (e.cooldownUntil.After(now) && e.owner != request) {
			score = 0
		} else if e.failures > 0 && !e.cooldownUntil.After(now) {
			score = recoveryScore
		}
		if score < NeutralScore {
			if scores == nil {
				scores = make(map[int64]int)
			}
			scores[id] = score
		}
	}
	return scores
}

// Begin rechecks the selected account immediately before forwarding. Only one
// request may test a recovering account, even if many selected it.
func (s *Store) Begin(scope Scope, account int64, request uint64, now time.Time) (Attempt, bool) {
	return s.begin(scope, account, request, now, false)
}

// BeginBound preserves an existing session. A success during cooldown does
// not admit new sessions early, and a bound request never takes another probe's lease.
func (s *Store) BeginBound(scope Scope, account int64, request uint64, now time.Time) Attempt {
	a, _ := s.begin(scope, account, request, now, true)
	return a
}

func (s *Store) begin(scope Scope, account int64, request uint64, now time.Time, bound bool) (Attempt, bool) {
	a := Attempt{scope: scope, account: account, request: request, started: now}
	s.mu.Lock()
	defer s.mu.Unlock()
	bucket := s.scopes[scope]
	e := bucket[account]
	if e.probeUntil.After(now) || (e.owner != request && e.cooldownUntil.After(now)) {
		if bound {
			return a, true
		}
		return Attempt{}, false
	}
	if !bound && e.failures > 0 && !e.expired(now) && !e.cooldownUntil.After(now) {
		s.next++
		a.probe = s.next
		e.probe = a.probe
		e.probeUntil = now.Add(recoveryTTL)
		bucket[account] = e
	}
	return a, true
}

func (s *Store) Finish(a Attempt, outcome Outcome, firstToken time.Duration, now time.Time) {
	if outcome == Unobserved && a.probe == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if now.Sub(s.lastTrim) >= 30*time.Second {
		s.trim(now)
	}
	bucket := s.scopes[a.scope]
	e, exists := bucket[a.account]
	if a.probe == 0 && e.expired(now) {
		e = entry{}
	}
	if a.probe != 0 {
		if e.probe != a.probe || !e.probeUntil.After(now) {
			return
		}
		e.probe = 0
		e.probeUntil = time.Time{}
		if outcome != Unobserved {
			e.ignoreBefore = now
		}
	} else if e.probeUntil.After(now) || a.started.Before(e.ignoreBefore) {
		return
	}
	switch outcome {
	case Succeeded:
		if a.probe == 0 && e.failures > 0 {
			return
		}
		if a.probe != 0 {
			e.recoveryRequests = 0
			if !a.scope.Stream || firstToken > 0 {
				e.recoveryStage++
			} else {
				e.nextOffer = now.Add(15 * time.Second)
			}
			// Observed output recovers availability. Slow output is still
			// scored below, independent of the recovery stage.
			if e.recoveryStage >= 3 {
				e.failures = 0
				e.recoveryStage = 0
				e.cooldownUntil = time.Time{}
				e.owner = 0
			}
		}
		if firstToken >= slowFirstToken {
			e.slowSamples = min(slowPenalty(e, now)+1, 3)
		} else if firstToken > 0 {
			e.slowSamples = 0
		}
	case UpstreamFailed:
		// Retries from the same request must not grow or extend the cooldown.
		if e.cooldownUntil.After(now) {
			return
		}
		e.failures = min(e.failures+1, 4)
		e.ignoreBefore = now
		e.cooldownUntil = now.Add(15 * time.Second * time.Duration(1<<(e.failures-1)))
		e.owner = a.request
		e.slowSamples = 0
		e.recoveryStage = 0
		e.recoveryRequests = 0
	}
	if !exists && e.failures == 0 && e.slowSamples == 0 {
		return
	}
	if !exists {
		if s.size == maxEntries {
			return
		}
		if s.scopes == nil {
			s.scopes = make(map[Scope]map[int64]entry)
		}
		if bucket == nil {
			bucket = make(map[int64]entry)
			s.scopes[a.scope] = bucket
		}
		s.size++
	}
	if outcome != Unobserved {
		e.updated = now
	}
	bucket[a.account] = e
}

func (s *Store) trim(now time.Time) {
	s.lastTrim = now
	for scope, bucket := range s.scopes {
		for id, e := range bucket {
			if e.expired(now) {
				delete(bucket, id)
				s.size--
			}
		}
		if len(bucket) == 0 {
			delete(s.scopes, scope)
		}
	}
}
