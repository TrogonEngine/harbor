package game

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/trogonengine/trogon/render/window"
)

func TestWalkReport(t *testing.T) {
	h := new(harbor)
	p := newWalkReport("delivery", 9, "shadows", time.Second, 72, "")
	h.surface.walk = p
	if err := p.start(); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(987, 0)
	h.observePresent(window.Stats{LastPresent: now, Presents: 1})
	var stats window.Stats
	for i, d := range []time.Duration{16666666, 16666667, 20e6, 15e6, 18e6} {
		h.frames = i + 2
		p.eye = [3]float32{float32(i), 1, 2}
		p.hasShadow = i != 4
		stats = window.Stats{Presents: uint64(h.frames), SurfaceW: 1920, SurfaceH: 1080,
			LastAcquire: now.Add(time.Millisecond), LastDraw: now.Add(7 * time.Millisecond), LastPresent: now.Add(d)}
		if i == 4 {
			stats.LastDraw = time.Time{}
		}
		h.observePresent(stats)
		h.observePresent(stats)
		now = stats.LastPresent
	}
	p.stop()
	path := filepath.Join(t.TempDir(), "walk.json")
	if err := p.finish(path, stats); err != nil {
		t.Fatal(err)
	}
	if err := p.finish(path, stats); !os.IsExist(err) {
		t.Fatalf("must preserve existing report, got %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got walkReport
	if err = json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Misses != 3 || got.LongestStreak != 2 || got.ExcessNS != 4666669 || got.Presents != 6 || len(got.Intervals) != 5 || got.Width != 1920 || got.Seed != 9 {
		t.Fatalf("unexpected frame accounting %+v", got)
	}
	for i, row := range got.Intervals {
		if row.Frame != i+2 || row.Eye[0] != float32(i) || row.ShadowValid != (i != 4) || row.StagesValid != (i != 4) ||
			row.StagesValid && row.ThroughAcquireNS+row.DrawNS+row.PresentNS != row.IntervalNS {
			t.Fatalf("frame %d: %+v", i, row)
		}
	}
}

func TestWalkCPUProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "walk.pprof")
	p := newWalkReport("delivery", 0, "off", time.Second, 0, path)
	if err := p.start(); err != nil {
		t.Fatal(err)
	}
	p.stop()
	if err := p.finish("", window.Stats{}); err != nil {
		t.Fatal(err)
	}
	if stat, err := os.Stat(path); err != nil || stat.Size() == 0 || p.Intervals != nil {
		t.Fatalf("expected a standalone CPU profile, got %v, %v", stat, err)
	}
}
