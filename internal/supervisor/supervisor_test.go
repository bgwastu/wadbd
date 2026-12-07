package supervisor

import (
	"errors"
	"testing"
	"time"
)

func TestHealthy(t *testing.T) {
	unreadable := errors.New("unreadable")
	for _, tc := range []struct {
		listening bool
		err       error
		state     string
		want      bool
	}{
		{true, nil, "running", true},
		{false, nil, "running", false}, // stale "running" must not hide a dead adbd
		{true, nil, "stopped", true},   // stale "stopped" must not cause restarts
		{false, unreadable, "running", true},
		{false, unreadable, "stopped", false},
	} {
		if got := healthy(tc.listening, tc.err, tc.state); got != tc.want {
			t.Errorf("healthy(%v, %v, %q) = %v, want %v", tc.listening, tc.err, tc.state, got, tc.want)
		}
	}
}

func TestHealer(t *testing.T) {
	var h healer
	now := time.Unix(0, 0)
	// step advances the clock, runs one check, and asserts the restart decision.
	step := func(after time.Duration, healthy, want bool) {
		t.Helper()
		now = now.Add(after)
		if got := h.shouldRestart(healthy, now); got != want {
			t.Fatalf("shouldRestart(healthy=%v) at %s = %v, want %v", healthy, now.Sub(time.Unix(0, 0)), got, want)
		}
	}

	step(4*time.Second, false, false) // one bad check may be a restart in progress
	step(4*time.Second, false, true)
	step(4*time.Second, false, false) // backing off
	step(minBackoff, false, true)
	step(minBackoff, false, false) // the delay doubled
	step(minBackoff, false, true)

	for range 10 {
		step(maxBackoff, false, true)
	}
	if h.backoff != maxBackoff {
		t.Fatalf("backoff = %s, want cap %s", h.backoff, maxBackoff)
	}

	step(4*time.Second, true, false) // recovery resets everything
	step(4*time.Second, false, false)
	step(4*time.Second, false, true)
}
