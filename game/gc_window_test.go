package game

import (
	"runtime/debug"
	"runtime/metrics"
	"testing"
	"time"
)

func TestGCWindow(t *testing.T) {
	// Read the actual policy without changing it while the timer runs.
	read := func() (uint64, int64) {
		s := []metrics.Sample{{Name: "/gc/gogc:percent"}, {Name: "/gc/gomemlimit:bytes"}}
		metrics.Read(s)
		return s[0].Value.Uint64(), int64(s[1].Value.Uint64())
	}
	const initial = 79
	old := debug.SetGCPercent(initial)
	defer debug.SetGCPercent(old)
	limit := debug.SetMemoryLimit(-1)
	defer debug.SetMemoryLimit(limit)
	for _, d := range []time.Duration{0, -1, maxGCWindow + 1, maxGCWindow, 50 * time.Millisecond} {
		w := gcWindow{duration: d}
		w.start()
		defer w.stop()
		active := d > 0 && d <= maxGCWindow
		if (w.timer != nil) != active {
			t.Fatalf("window %v, timer %v", d, w.timer)
		}
		if active {
			if d == maxGCWindow {
				if p, l := read(); p != ^uint64(0) || l > limit {
					t.Fatalf("window %v, percent=%d limit=%d", d, p, l)
				}
			} else {
				end := time.Now().Add(3 * time.Second)
				for time.Now().Before(end) {
					if p, l := read(); p == initial && l == limit {
						break
					}
					time.Sleep(time.Millisecond)
				}
				if p, l := read(); p != initial || l != limit {
					t.Fatal("timer did not restore settings")
				}
			}
		}
		w.stop()
		w.stop()
		if p, l := read(); p != initial || l != limit {
			t.Fatalf("after stop, percent=%d limit=%d", p, l)
		}
	}
	// An existing budget smaller than the extra headroom must not grow.
	// Keep GOGC off if that was already the caller's policy.
	debug.SetGCPercent(-1)
	const smaller = 128 << 20
	debug.SetMemoryLimit(smaller)
	w := gcWindow{duration: maxGCWindow}
	w.start()
	defer w.stop()
	if _, l := read(); l > smaller {
		t.Fatalf("raised limit to %d", l)
	}
	w.stop()
	if p, l := read(); p != ^uint64(0) || l != smaller {
		t.Fatalf("changed caller policy: percent=%d limit=%d", p, l)
	}
}
