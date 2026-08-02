package debounce

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestAfterFiresOnceAfterDelay(t *testing.T) {
	var d Debouncer
	var calls int32

	d.After(30*time.Millisecond, func() { atomic.AddInt32(&calls, 1) })

	if atomic.LoadInt32(&calls) != 0 {
		t.Fatalf("fn ran before the delay elapsed")
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if atomic.LoadInt32(&calls) == 1 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("fn never ran")
}

func TestAfterCoalescesRapidCalls(t *testing.T) {
	var d Debouncer
	var calls int32
	var lastValue int32

	for i := int32(1); i <= 5; i++ {
		v := i
		d.After(50*time.Millisecond, func() {
			atomic.AddInt32(&calls, 1)
			atomic.StoreInt32(&lastValue, v)
		})
		time.Sleep(10 * time.Millisecond) // well under the delay, so each call reschedules
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if atomic.LoadInt32(&calls) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	time.Sleep(100 * time.Millisecond) // let anything erroneously double-scheduled show up
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("fn ran %d times, want exactly 1", got)
	}
	if got := atomic.LoadInt32(&lastValue); got != 5 {
		t.Errorf("last call's captured value = %d, want 5 (the final reschedule)", got)
	}
}

func TestCancelStopsAPendingCall(t *testing.T) {
	var d Debouncer
	var calls int32

	d.After(30*time.Millisecond, func() { atomic.AddInt32(&calls, 1) })

	if !d.Cancel() {
		t.Fatal("Cancel() = false, want true for a still-pending call")
	}

	time.Sleep(100 * time.Millisecond) // well past the original delay
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Errorf("fn ran %d times, want 0 — Cancel should have prevented it", got)
	}
}

func TestCancelWithNothingPendingReturnsFalse(t *testing.T) {
	var d Debouncer
	if d.Cancel() {
		t.Error("Cancel() = true, want false when nothing was ever scheduled")
	}
}

func TestCancelAfterFnAlreadyRanReturnsFalse(t *testing.T) {
	var d Debouncer
	done := make(chan struct{})

	d.After(10*time.Millisecond, func() { close(done) })

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("fn never ran")
	}

	if d.Cancel() {
		t.Error("Cancel() = true, want false — the call had already started running")
	}
}

func TestPendingFalseInitially(t *testing.T) {
	var d Debouncer
	if d.Pending() {
		t.Error("Pending() = true, want false for a fresh Debouncer")
	}
}

func TestPendingTrueWhileScheduledFalseAfterFiring(t *testing.T) {
	var d Debouncer
	done := make(chan struct{})

	d.After(30*time.Millisecond, func() { close(done) })

	if !d.Pending() {
		t.Error("Pending() = false immediately after After, want true")
	}

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("fn never ran")
	}

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if !d.Pending() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Error("Pending() = true after fn finished, want false")
}

func TestPendingFalseAfterCancel(t *testing.T) {
	var d Debouncer
	d.After(30*time.Millisecond, func() {})
	d.Cancel()
	if d.Pending() {
		t.Error("Pending() = true after Cancel, want false")
	}
}

func TestStopCancelsAPendingCall(t *testing.T) {
	var d Debouncer
	var calls int32

	d.After(30*time.Millisecond, func() { atomic.AddInt32(&calls, 1) })
	d.Stop()

	time.Sleep(100 * time.Millisecond) // well past the original delay
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Errorf("fn ran %d times, want 0 — Stop should have prevented it", got)
	}
}

func TestStopWaitsForARunningCallToFinish(t *testing.T) {
	var d Debouncer
	started := make(chan struct{})
	var finished int32

	d.After(10*time.Millisecond, func() {
		close(started)
		time.Sleep(100 * time.Millisecond)
		atomic.StoreInt32(&finished, 1)
	})

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("fn never started")
	}

	d.Stop()

	if atomic.LoadInt32(&finished) != 1 {
		t.Error("Stop() returned before the already-running call finished")
	}
}

func TestStopNoOpWhenNothingScheduled(t *testing.T) {
	var d Debouncer
	done := make(chan struct{})
	go func() {
		d.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Stop() blocked with nothing pending or running")
	}
}

func TestAfterRecoversFromPanic(t *testing.T) {
	var d Debouncer
	done := make(chan struct{})

	d.After(10*time.Millisecond, func() {
		defer close(done)
		panic("boom")
	})

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("fn never ran")
	}
	// If the panic weren't recovered inside Debouncer.After, it would have
	// crashed the test binary rather than landing here.
}
