// Package debounce coalesces rapid, repeated calls into a single delayed
// call: each call to After cancels and reschedules the previous one rather
// than letting it run, so fn only actually fires once no call has come in
// for delay — useful anywhere a fast-changing input should only trigger a
// reaction once it settles.
package debounce

import (
	"sync"
	"time"
)

// Debouncer holds at most one pending call at a time; the zero value is
// ready to use.
type Debouncer struct {
	mu      sync.Mutex
	timer   *time.Timer
	pending bool
	// done is closed once the most recently scheduled fn has finished
	// running, or would have but got canceled first — Cancel/Stop's way of
	// knowing when it's safe to say nothing is left running.
	done chan struct{}
}

// After schedules fn to run delay after the most recent call to After,
// canceling and replacing any call still pending from an earlier one. fn
// runs on its own goroutine (via time.AfterFunc); a panic there is
// recovered and silently dropped instead of crashing the process.
func (d *Debouncer) After(delay time.Duration, fn func()) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
	}
	done := make(chan struct{})
	d.done = done
	d.pending = true
	d.timer = time.AfterFunc(delay, func() {
		d.mu.Lock()
		d.pending = false
		d.mu.Unlock()
		defer close(done)
		defer func() { _ = recover() }()
		fn()
	})
}

// Pending reports whether a call is currently scheduled and hasn't fired
// yet.
func (d *Debouncer) Pending() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.pending
}

// Cancel drops a still-pending call scheduled by After, if there is one,
// so it never runs. Reports whether a pending call was actually canceled —
// false if nothing was pending, or if the pending call had already started
// running (Cancel can't stop a call once it's running; see Stop, which
// waits for it instead).
func (d *Debouncer) Cancel() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer == nil {
		return false
	}
	stopped := d.timer.Stop()
	if stopped {
		close(d.done)
	}
	d.timer = nil
	d.pending = false
	return stopped
}

// Stop cancels a pending call so it never runs, and additionally blocks
// until a call that's already running finishes — so by the time Stop
// returns, nothing scheduled by this Debouncer is pending or in flight.
// Useful during shutdown, where letting a debounced call fire (or leaving
// one still running) after the surrounding system has torn down isn't
// safe. A no-op if nothing is pending or running.
func (d *Debouncer) Stop() {
	d.mu.Lock()
	var running chan struct{}
	if d.timer != nil {
		if stopped := d.timer.Stop(); stopped {
			close(d.done)
		} else {
			running = d.done // already running (or just finished) — wait for it below
		}
		d.timer = nil
		d.pending = false
	}
	d.mu.Unlock()

	if running != nil {
		<-running
	}
}
