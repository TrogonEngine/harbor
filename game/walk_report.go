package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/metrics"
	"runtime/pprof"
	"time"

	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/window"
)

// Use the same timestamps as the window timing report. Only an explicit
// GPU trace requests delayed pass samples. The window driver serializes
// the update and draw callbacks.
type walkInterval struct {
	Present                             uint64
	Frame                               int
	Eye                                 [3]float32
	ElapsedNS, IntervalNS               int64
	StagesValid                         bool
	ThroughAcquireNS, DrawNS, PresentNS int64
	ShadowValid                         bool
	Shadow                              render.GPUShadowStats
	Camera                              render.GPUInstanceStats
	Maps                                render.ShadowCacheStats
	DepthPasses                         int
	Trace                               *walkTiming `json:",omitempty"`
}

type walkRuntime struct {
	Cycles, AllocatedBytes, HeapBytes, LimitBytes  uint64
	HeapGoalBytes                                  uint64
	MarkAssistSeconds                              float64
	DirectHandoffs, FallbackHandoffs, ShortAssists uint64
}

// Only finite boundaries can be encoded in JSON. The outer buckets
// extend to negative and positive infinity, as in runtime/metrics.
type walkPauses struct {
	BoundsSeconds []float64
	Counts        []uint64
}

func pauseDelta(start, end *metrics.Float64Histogram) walkPauses {
	counts := make([]uint64, len(end.Counts))
	for i, n := range end.Counts {
		counts[i] = n - start.Counts[i]
	}
	return walkPauses{end.Buckets[1 : len(end.Buckets)-1], counts}
}

func sampleWalkRuntime() (walkRuntime, *metrics.Float64Histogram) {
	s := [...]metrics.Sample{
		{Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/gc/heap/allocs:bytes"},
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/gc/gomemlimit:bytes"},
		{Name: "/cpu/classes/gc/mark/assist:cpu-seconds"},
		{Name: "/sched/trogon/locked/direct:events"},
		{Name: "/sched/trogon/locked/fallback:events"},
		{Name: "/gc/trogon/short-assists:events"},
		{Name: "/gc/heap/goal:bytes"},
		{Name: "/sched/pauses/total/gc:seconds"},
	}
	metrics.Read(s[:])
	counter := func(i int) uint64 {
		if s[i].Value.Kind() == metrics.KindUint64 {
			return s[i].Value.Uint64()
		}
		return 0 // Optional counters on a stock Go toolchain.
	}
	return walkRuntime{
		Cycles: counter(0), AllocatedBytes: counter(1), HeapBytes: counter(2),
		LimitBytes: counter(3), MarkAssistSeconds: s[4].Value.Float64(),
		DirectHandoffs: counter(5), FallbackHandoffs: counter(6),
		ShortAssists: counter(7), HeapGoalBytes: counter(8),
	}, s[9].Value.Float64Histogram()
}

type walkReport struct {
	Route, Culling, GoVersion string
	TraceMode                 string `json:",omitempty"`
	Seed                      uint64
	Width, Height             uint32
	Presents                  uint64
	Start, End                walkRuntime
	GCPauses                  walkPauses
	Misses, LongestStreak     int
	ElapsedNS, ExcessNS       int64
	Intervals                 []walkInterval

	initialPauses    *metrics.Float64Histogram
	started, stopped bool
	trace            *walkTraceState
	streak           int
	eye              [3]float32
	shadow           render.GPUShadowStats
	camera           render.GPUInstanceStats
	maps             render.ShadowCacheStats
	depthPasses      int
	hasShadow        bool
	cpuPath          string
	profile          *os.File
	closeErr         error
}

func newWalkReport(view string, seed uint64, mode string, duration time.Duration, fps int, cpu string) *walkReport {
	p := &walkReport{Route: view, Seed: seed, Culling: mode, GoVersion: runtime.Version(), cpuPath: cpu, depthPasses: -1}
	if cpu == "" {
		// Bound the initial reservation even for an unusually long duration.
		if fps == 0 {
			fps = 240
		}
		n := int(min(100000, (duration/time.Second+1)*time.Duration(fps)))
		p.Intervals = make([]walkInterval, 0, n)
	}
	return p
}

func (p *walkReport) start() error {
	p.started = true
	if p.cpuPath != "" {
		f, err := os.OpenFile(p.cpuPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			return errors.Join(err, f.Close())
		}
		p.profile = f
	}
	p.Start, p.initialPauses = sampleWalkRuntime()
	return nil
}

func (p *walkReport) stop() {
	if !p.started || p.stopped {
		return
	}
	p.stopped = true
	var finalPauses *metrics.Float64Histogram
	p.End, finalPauses = sampleWalkRuntime()
	p.GCPauses = pauseDelta(p.initialPauses, finalPauses)
	if p.trace != nil {
		p.trace.stop()
	}
	if p.profile != nil {
		pprof.StopCPUProfile()
		p.closeErr = p.profile.Close()
	}
}

func (p *walkReport) record(stats window.Stats, previous time.Time, frame int) {
	if p.cpuPath != "" {
		return
	}
	d := stats.LastPresent.Sub(previous).Nanoseconds()
	p.ElapsedNS += d
	if d > int64(time.Second/60) {
		p.Misses++
		p.streak++
		p.LongestStreak = max(p.LongestStreak, p.streak)
		p.ExcessNS += d - int64(time.Second/60)
	} else {
		p.streak = 0
	}
	row := walkInterval{Present: stats.Presents, Frame: frame, Eye: p.eye,
		ElapsedNS: p.ElapsedNS, IntervalNS: d, ShadowValid: p.hasShadow}
	if p.trace != nil {
		row.Trace = p.trace.take(frame, stats.LastDraw)
	}
	if p.hasShadow {
		row.Shadow = p.shadow
		row.Camera, row.Maps, row.DepthPasses = p.camera, p.maps, p.depthPasses
	}
	if !stats.LastAcquire.Before(previous) && !stats.LastDraw.Before(stats.LastAcquire) && !stats.LastPresent.Before(stats.LastDraw) {
		row.StagesValid = true
		row.ThroughAcquireNS = stats.LastAcquire.Sub(previous).Nanoseconds()
		row.DrawNS = stats.LastDraw.Sub(stats.LastAcquire).Nanoseconds()
		row.PresentNS = stats.LastPresent.Sub(stats.LastDraw).Nanoseconds()
	}
	p.Intervals = append(p.Intervals, row)
}

func (p *walkReport) finish(path string, stats window.Stats) error {
	p.stop()
	if p.closeErr != nil || p.cpuPath != "" {
		return p.closeErr
	}
	if len(p.Intervals) == 0 {
		return fmt.Errorf("no presentation intervals recorded")
	}
	p.Width, p.Height, p.Presents = stats.SurfaceW, stats.SurfaceH, stats.Presents
	if p.trace != nil {
		p.trace.attachGPU(p.Intervals)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	return errors.Join(json.NewEncoder(f).Encode(p), f.Close())
}
