package game

import (
	"encoding/json/v2"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"time"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

// Monitor only on request. Sample VRAM between frames and Go heap at the
// endpoints. No forced collection or per-frame GPU readback.
type measurements struct {
	Adapter                                           string
	Width, Height, Frames                             int
	GPUStart, GPUFinal, GPUPeak, HeapStart, HeapFinal uint64
	ShadowPagesPeak, ShadowOverflowPeak               int
	DroppedMips, OverBudget                           uint64
	ShoreCells                                        int
	GI                                                render.GIWork
	ScheduledProbes, ProbeBatches                     int // after warmup, excluding reuse frames
	P50MS, P95MS, P99MS, MaxMS                        float64
}

func (m *measurements) observe(stats gfx.RenderStats, shadows render.VirtualShadowStats) {
	if m.Frames == 0 {
		var heap runtime.MemStats
		runtime.ReadMemStats(&heap)
		m.HeapStart = heap.HeapAlloc
		m.GPUStart = stats.Memory.Total
	}
	m.Frames++
	m.ShadowPagesPeak = max(m.ShadowPagesPeak, shadows.Pages)
	m.ShadowOverflowPeak = max(m.ShadowOverflowPeak, shadows.OverflowLights)
	m.GPUFinal = stats.Memory.Total
	m.GPUPeak = max(m.GPUPeak, m.GPUFinal)
	m.DroppedMips, m.OverBudget = stats.Memory.DroppedMips, stats.Memory.OverBudget
}

func (m *measurements) write(path string, times []time.Duration) error {
	var heap runtime.MemStats
	runtime.ReadMemStats(&heap)
	m.HeapFinal = heap.HeapAlloc
	if len(times) > 0 {
		samples := slices.Clone(times)
		slices.Sort(samples)
		at := func(q float64) float64 { return float64(samples[int(math.Ceil(q*float64(len(samples))))-1]) / 1e6 }
		m.P50MS, m.P95MS, m.P99MS, m.MaxMS = at(.50), at(.95), at(.99), at(1)
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("create metrics: %w", err)
	}
	if _, err = f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
