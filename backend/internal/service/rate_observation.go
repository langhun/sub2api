package service

import (
	"sync"
	"time"
)

// RateObservation is a generic, time-aware account-rate signal supplied by an
// application extension. Service consumers may use it for scheduling and
// diagnostics without knowing how the observation is stored or calculated.
type RateObservation struct {
	Rate      float64
	Available bool
	Source    string
	Warnings  []string
}

// RateObservationEvaluator evaluates an optional account-rate observation at
// the requested instant. Returning Available=false leaves the account's normal
// billing rate in effect.
type RateObservationEvaluator func(account *Account, at time.Time) RateObservation

var rateObservationEvaluatorRegistry struct {
	sync.RWMutex
	evaluator RateObservationEvaluator
}

// RegisterRateObservationEvaluator installs the application-specific evaluator
// used by generic account-rate consumers. The returned function restores the
// previous evaluator, which is useful when composing runtimes or isolating tests.
func RegisterRateObservationEvaluator(evaluator RateObservationEvaluator) func() {
	rateObservationEvaluatorRegistry.Lock()
	previous := rateObservationEvaluatorRegistry.evaluator
	rateObservationEvaluatorRegistry.evaluator = evaluator
	rateObservationEvaluatorRegistry.Unlock()

	return func() {
		rateObservationEvaluatorRegistry.Lock()
		rateObservationEvaluatorRegistry.evaluator = previous
		rateObservationEvaluatorRegistry.Unlock()
	}
}

// EvaluateRateObservation delegates to the registered application extension.
// With no extension installed, it returns an unavailable observation.
func EvaluateRateObservation(account *Account, at time.Time) RateObservation {
	rateObservationEvaluatorRegistry.RLock()
	evaluator := rateObservationEvaluatorRegistry.evaluator
	rateObservationEvaluatorRegistry.RUnlock()
	if evaluator == nil {
		return RateObservation{}
	}
	return evaluator(account, at)
}
