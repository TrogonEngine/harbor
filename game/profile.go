package game

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/window"
)

// Keep ordinary throughput measurements separate from synchronous GPU
// timestamp reads. The latter serialize submissions and distort frame pacing.
type captureProfile struct {
	intervals  []time.Duration
	slowStages [3]time.Duration
	slowCount  int
	samples    []render.PassSample
	extract    time.Duration
	readback   time.Duration
	maps       render.ShadowCacheStats
}

func (p *captureProfile) record(extract time.Duration, passes []render.PassSample) {
	p.extract += extract
	for _, v := range passes {
		i := slices.IndexFunc(p.samples, func(s render.PassSample) bool { return s.Name == v.Name })
		if i < 0 {
			p.samples = append(p.samples, render.PassSample{Name: v.Name})
			i = len(p.samples) - 1
		}
		s := &p.samples[i]
		s.Encode += v.Encode
		s.GPU += v.GPU
		s.GPUIntervals += v.GPUIntervals
		s.Draws += v.Draws
		s.UploadBytes += v.UploadBytes
	}
}

func (p *captureProfile) report(out io.Writer) {
	n := len(p.intervals)
	if n == 0 {
		return
	}
	if len(p.samples) == 0 {
		if p.readback > 0 {
			// ReadView drains the GPU queue. Keep the last interval in
			// the full distribution while identifying what it includes.
			if ordinary := p.intervals[:n-1]; len(ordinary) > 0 {
				peak := slices.Max(ordinary)
				fmt.Fprintf(out, "Longest interval before final readback #%d %.2f ms\n",
					slices.Index(ordinary, peak)+1, float64(peak)/1e6)
			}
			fmt.Fprintf(out, "Final interval #%d %.2f ms, including %.2f ms waiting for GPU and reading pixels\n",
				n, float64(p.intervals[n-1])/1e6, float64(p.readback)/1e6)
		}
		p.timing(out, "Offscreen wall")
		return
	}
	fmt.Fprintf(out, "Mean of %d instrumented frames (synchronous readback, excluded from throughput comparisons)\n", n)
	fmt.Fprintln(out, "    CPU ms     GPU ms    draws   upload KiB   stage")
	ms := func(d time.Duration) float64 { return float64(d) / 1e6 / float64(n) }
	fmt.Fprintf(out, "%10.3f          -        -            -   Harbor simulation and extraction\n", ms(p.extract))
	slices.SortStableFunc(p.samples, func(a, b render.PassSample) int { return cmp.Compare(b.GPU, a.GPU) })
	for _, s := range p.samples {
		gpu := "-"
		if s.GPUIntervals > 0 {
			gpu = fmt.Sprintf("%.3f", ms(s.GPU))
		}
		fmt.Fprintf(out, "%10.3f %10s %8.1f %12.1f   %s\n", ms(s.Encode), gpu, float64(s.Draws)/float64(n), float64(s.UploadBytes)/1024/float64(n), s.Name)
	}
}

// Keep startup in the full report. Split out the first second so a slow
// initial material upload can be distinguished from steady-state stutters.
func (p *captureProfile) presentReport(out io.Writer) {
	var elapsed, peak time.Duration
	cut, index, late := 0, 0, 0
	for i, d := range p.intervals {
		if elapsed < time.Second {
			cut = i + 1
		}
		elapsed += d
		if d > peak {
			peak, index = d, i+1
		}
		if d > 25*time.Millisecond {
			late++
		}
	}
	if len(p.intervals) == 0 {
		return
	}
	fmt.Fprintf(out, "Longest interval #%d, %d over 25 ms\n", index, late)
	if elapsed > 2*time.Second {
		fmt.Fprintf(out, "First second max %.2f ms over %d intervals\n", float64(slices.Max(p.intervals[:cut]))/1e6, cut)
	}
	if p.slowCount > 0 {
		ms := func(i int) float64 { return float64(p.slowStages[i]) / 1e6 / float64(p.slowCount) }
		fmt.Fprintf(out, "Slow intervals measured %d, mean through acquisition %.2f ms, draw including limiter %.2f ms, present and events %.2f ms\n", p.slowCount, ms(0), ms(1), ms(2))
	}
	q := captureProfile{intervals: p.intervals[cut:]}
	p.timing(out, "Present return")
	if elapsed > 2*time.Second {
		q.timing(out, "After first second")
	}
}

func (p *captureProfile) timing(out io.Writer, name string) {
	n := len(p.intervals)
	if n == 0 {
		return
	}
	intervals := slices.Clone(p.intervals)
	slices.Sort(intervals)
	var total time.Duration
	var slow int
	for _, d := range p.intervals {
		total += d
		if d > time.Second/60 {
			slow++
		}
	}
	percentile := func(percent int) float64 { return float64(intervals[(n*percent+99)/100-1]) / 1e6 }
	fmt.Fprintf(out, "%s intervals (ms)  p50 %.2f  p95 %.2f  p99 %.2f  max %.2f  over 16.67 ms %d/%d (%.2f%%)  %.1f Hz\n", name, percentile(50), percentile(95), percentile(99), percentile(100), slow, n, 100*float64(slow)/float64(n), float64(n)/total.Seconds())
}

func (s *harbor) observePresent(stats window.Stats) {
	now := stats.LastPresent
	if now.IsZero() || !now.After(s.lastFrame) {
		return
	}
	if !s.lastFrame.IsZero() {
		d := now.Sub(s.lastFrame)
		s.surface.intervals = append(s.surface.intervals, d)
		if d > 25*time.Millisecond && !stats.LastAcquire.Before(s.lastFrame) && !stats.LastDraw.Before(stats.LastAcquire) && !now.Before(stats.LastDraw) {
			s.surface.slowStages[0] += stats.LastAcquire.Sub(s.lastFrame)
			s.surface.slowStages[1] += stats.LastDraw.Sub(stats.LastAcquire)
			s.surface.slowStages[2] += now.Sub(stats.LastDraw)
			s.surface.slowCount++
		}
	}
	s.lastFrame = now
}
