package game

import (
	"runtime/debug"
	"runtime/metrics"
	"sync"
	"time"
)

const (
	maxGCWindow = 30 * time.Second
	gcHeadroom  = 256 << 20
)

// gcWindow is owned by the standalone game. These knobs affect the entire
// Go process. Leave them alone during loading and in the default mode.
type gcWindow struct {
	duration time.Duration
	timer    *time.Timer
	restore  func()
}

func (w *gcWindow) start() {
	if w.duration <= 0 || w.duration > maxGCWindow || w.timer != nil {
		return
	}
	s := [...]metrics.Sample{{Name: "/memory/classes/total:bytes"}, {Name: "/memory/classes/heap/released:bytes"}}
	metrics.Read(s[:])
	used := int64(s[0].Value.Uint64() - s[1].Value.Uint64())
	limit := debug.SetMemoryLimit(-1)
	if used >= limit {
		return
	}
	// A negative percentage leaves GOMEMLIMIT in force. Bound growth even
	// when the caller did not set a limit. This is a soft runtime target.
	budget := min(gcHeadroom, limit-used)
	debug.SetMemoryLimit(used + budget)
	percent := debug.SetGCPercent(-1)
	w.restore = sync.OnceFunc(func() {
		debug.SetGCPercent(percent)
		debug.SetMemoryLimit(limit)
	})
	w.timer = time.AfterFunc(w.duration, w.restore)
}

// Shutdown can race the timer. OnceFunc waits for a concurrent restore
// to finish before the game starts tearing down the scene.
func (w *gcWindow) stop() {
	if w.timer != nil {
		w.timer.Stop()
		w.restore()
	}
}
