package game

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/platform"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/window"
)

func TestCaptureTiming(t *testing.T) {
	p := captureProfile{}
	var b bytes.Buffer
	p.report(&b)
	if b.Len() != 0 {
		t.Fatal("empty run reported")
	}
	for i := 100; i > 0; i-- {
		p.intervals = append(p.intervals, time.Duration(i)*time.Millisecond)
	}
	p.readback = 500 * time.Microsecond
	p.report(&b)
	for _, want := range []string{"Final interval #100 1.00 ms, including 0.50 ms", "p50 50.00", "p95 95.00", "p99 99.00", "max 100.00"} {
		if !strings.Contains(b.String(), want) {
			t.Fatal(b.String())
		}
	}
	if p.intervals[0] != 100*time.Millisecond || p.intervals[99] != time.Millisecond {
		t.Fatal("timing report changed the frame order")
	}
	b.Reset()
	p.record(time.Millisecond*100, []render.PassSample{{Name: "opaque", GPU: time.Second, GPUIntervals: 1}, {Name: "opaque", GPU: time.Second, GPUIntervals: 1}})
	p.report(&b)
	if strings.Count(b.String(), "opaque\n") != 1 || !strings.Contains(b.String(), "20.000") || strings.Contains(b.String(), "p50") {
		t.Fatal(b.String())
	}
}

func TestCapturePeakBeforeReadback(t *testing.T) {
	p := captureProfile{readback: 30 * time.Millisecond}
	var b bytes.Buffer
	p.intervals = []time.Duration{41 * time.Millisecond}
	p.report(&b)
	if strings.Contains(b.String(), "before final readback") {
		t.Fatal("no interval before readback", b.String())
	}
	b.Reset()
	p.intervals = []time.Duration{9 * time.Millisecond, 15 * time.Millisecond, 10 * time.Millisecond, 41 * time.Millisecond}
	p.report(&b)
	for _, want := range []string{"before final readback #2 15.00 ms", "Final interval #4 41.00 ms", "max 41.00"} {
		if !strings.Contains(b.String(), want) {
			t.Fatal(b.String())
		}
	}
}

func TestPresentReport(t *testing.T) {
	var p captureProfile
	var b bytes.Buffer
	p.intervals = append(p.intervals, 200*time.Millisecond)
	for range 120 {
		p.intervals = append(p.intervals, 20*time.Millisecond)
	}
	p.presentReport(&b)
	for _, key := range []string{"interval #1, 1 over 25 ms", "First second max 200.00 ms over 41 intervals", "After first second", "max 20.00", "80/80"} {
		if !strings.Contains(b.String(), key) {
			t.Fatal(b.String())
		}
	}
}

func TestPresentStages(t *testing.T) {
	var h harbor
	var b bytes.Buffer
	start := time.Unix(100, 0)
	h.observePresent(window.Stats{LastPresent: start})
	stats := window.Stats{
		LastAcquire: start.Add(8 * time.Millisecond),
		LastDraw:    start.Add(17 * time.Millisecond),
		LastPresent: start.Add(31 * time.Millisecond),
	}
	h.observePresent(stats)
	h.observePresent(stats)
	// Missing timestamps still count toward the distribution, but cannot
	// contribute a valid breakdown.
	h.observePresent(window.Stats{LastPresent: start.Add(61 * time.Millisecond)})
	h.surface.presentReport(&b)
	for _, key := range []string{"2 over 25 ms", "Slow intervals measured 1, mean", "acquisition 8.00 ms", "limiter 9.00 ms", "events 14.00 ms"} {
		if !strings.Contains(b.String(), key) {
			t.Fatal(b.String())
		}
	}
}

type titleRecorder struct {
	platform.Window
	calls int
}

func TestPresentBudget(t *testing.T) {
	var h harbor
	now := time.Unix(100, 0)
	h.observePresent(window.Stats{LastPresent: now})
	for i := range 21 {
		d := time.Second / 60
		if i > 0 {
			d++
		}
		h.observePresent(window.Stats{LastAcquire: now.Add(time.Millisecond), LastDraw: now.Add(5 * time.Millisecond), LastPresent: now.Add(d)})
		now = now.Add(d)
	}
	var b bytes.Buffer
	h.surface.presentReport(&b)
	if !strings.Contains(b.String(), "Over 60 Hz budget #2 16.667 ms") || strings.Count(b.String(), "Over 60 Hz budget") != 16 ||
		!strings.Contains(b.String(), "Slow intervals measured 20, mean") || !strings.Contains(b.String(), "0 over 25 ms") {
		t.Fatal(b.String())
	}
}

func (w *titleRecorder) SetTitle(string) { w.calls++ }

func TestClockTitleNotifications(t *testing.T) {
	var win titleRecorder
	h := harbor{clock: dayClock{active: true, period: defaultDay}}
	for i := range 60 {
		h.seconds = float32(i) / 60
		h.clock.advance(1. / 60)
		h.updateTitle(&win)
	}
	if win.calls < 4 || win.calls > 5 {
		t.Fatalf("title requests in one second: %d", win.calls)
	}
	before := win.calls
	h.clock.paused = true
	h.updateTitle(&win)
	h.updateTitle(&win)
	if win.calls != before+1 {
		t.Fatal("pause should update the title once")
	}
}

func TestPeakShadowMetrics(t *testing.T) {
	var m measurements
	m.observe(gfx.RenderStats{}, render.VirtualShadowStats{Pages: 52})
	m.observe(gfx.RenderStats{}, render.VirtualShadowStats{Pages: 48, OverflowLights: 2})
	m.observe(gfx.RenderStats{}, render.VirtualShadowStats{Pages: 3})
	if m.ShadowPagesPeak != 52 || m.ShadowOverflowPeak != 2 {
		t.Fatal("lost shadow pressure between captures", m)
	}
}
