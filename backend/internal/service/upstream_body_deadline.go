package service

import (
	"io"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

const (
	upstreamBodyDeadlineArmed uint32 = iota
	upstreamBodyDeadlineStopped
	upstreamBodyDeadlineExpired
)

// upstreamBodyDeadline interrupts only the current response body. Stopping it
// before publishing output keeps the rest of a healthy stream unrestricted.
type upstreamBodyDeadline struct {
	at    time.Time
	timer *time.Timer
	state atomic.Uint32
}

func newUpstreamBodyDeadline(body io.Closer, start time.Time, timeout time.Duration) *upstreamBodyDeadline {
	if timeout <= 0 {
		return nil
	}
	d := &upstreamBodyDeadline{at: start.Add(timeout)}
	d.timer = time.AfterFunc(time.Until(d.at), func() {
		if d.state.CompareAndSwap(upstreamBodyDeadlineArmed, upstreamBodyDeadlineExpired) {
			_ = body.Close()
		}
	})
	return d
}

func (d *upstreamBodyDeadline) expired() bool {
	if d == nil {
		return false
	}
	state := d.state.Load()
	return state == upstreamBodyDeadlineExpired ||
		(state == upstreamBodyDeadlineArmed && !time.Now().Before(d.at))
}

// stop returns false when the deadline won the race with output or completion.
func (d *upstreamBodyDeadline) stop() bool {
	if d == nil {
		return true
	}
	if d.expired() {
		return false
	}
	if d.state.CompareAndSwap(upstreamBodyDeadlineArmed, upstreamBodyDeadlineStopped) {
		d.timer.Stop()
		return true
	}
	return d.state.Load() == upstreamBodyDeadlineStopped
}

func streamFirstOutputTimeout(cfg *config.Config) time.Duration {
	if cfg == nil {
		return 0
	}
	return time.Duration(cfg.Gateway.StreamFirstOutputTimeoutSeconds) * time.Second
}
