package game

import (
	"errors"
	"time"

	"github.com/trogonengine/trogon/graphics/render"
)

// Each sample belongs to one thread. Linux scheduler counters cover only
// the time on CPU and time runnable. Blocking on I/O or the GPU is separate.
type walkClock struct {
	at         time.Time
	thread     int
	cpu, queue int64
	valid      bool
}

type walkSpan struct {
	WallNS            int64
	Thread            int
	CPUValid          bool
	CPUNS, RunnableNS int64
}

func between(a, b walkClock) walkSpan {
	v := walkSpan{WallNS: b.at.Sub(a.at).Nanoseconds()}
	if a.valid && b.valid && a.thread == b.thread && b.cpu >= a.cpu && b.queue >= a.queue {
		v.Thread, v.CPUValid = a.thread, true
		v.CPUNS, v.RunnableNS = b.cpu-a.cpu, b.queue-a.queue
	}
	return v
}

type walkPassTimes struct {
	TotalNS, OpaqueNS, ShadowNS, DepthNS, ToneNS int64
	Compilations                                 uint64
	Incomplete                                   bool
	Error                                        string `json:",omitempty"`
}

type walkTiming struct {
	// Packet is the engine frame ID. The walk's Frame counts extractions.
	Packet                            uint64
	Extract, Throttle, Encode, Submit walkSpan
	// The remaining callback includes any pre-present pacing.
	AfterSubmitNS int64
	// LimiterNS is the measured portion inside AfterSubmitNS, including
	// any time descheduled while waiting for the frame deadline.
	LimiterValid bool
	LimiterNS    int64
	Replayed     bool           `json:",omitempty"`
	GPU          *walkPassTimes `json:",omitempty"`
}

type drawLimiterProbe interface {
	SetDrawLimiterProbe(func(start, end time.Time))
}

type submissionProbe interface {
	SetSubmissionProbe(func(uint64, string))
}

type walkTraceState struct {
	gpu                          bool
	renderer                     *render.Renderer
	samples                      []render.TimedFrame
	gameThread, renderThread     walkThread
	extract                      [2]walkClock
	marks                        [4]walkClock
	replay, limitStart, limitEnd time.Time
	next                         int
	frame                        int
	packet                       uint64
	rows                         []walkTiming
}

func (t *walkTraceState) start(r *render.Renderer) error {
	observer, ok := any(r).(submissionProbe)
	if !ok {
		return errors.New("walk trace requires the live renderer")
	}
	if t.gpu {
		if err := r.SetFrameMonitor(render.MonitorConfig{History: 4096}); err != nil {
			return err
		}
	}
	t.renderer = r
	observer.SetSubmissionProbe(t.probe)
	return nil
}

func (t *walkTraceState) stop() {
	if r := t.renderer; r != nil {
		any(r).(submissionProbe).SetSubmissionProbe(nil)
		// Collect only results already available. The final submission can
		// still be in flight and must retain a missing sample.
		if t.gpu {
			t.samples = r.FrameTimings()
		}
		t.renderer = nil
	}
	t.gameThread.close()
	t.renderThread.close()
}

func (t *walkTraceState) beginExtract(frame int, packet uint64) {
	// A tickless update may reuse the front packet. The engine clock
	// advances on that update even though the extraction count does not.
	t.frame, t.packet, t.next = frame, packet, 0
	t.replay, t.limitStart, t.limitEnd = time.Time{}, time.Time{}, time.Time{}
	t.extract[0] = t.gameThread.sample()
}
func (t *walkTraceState) endExtract() { t.extract[1] = t.gameThread.sample() }

var walkPhases = [...]string{"throttle", "encode", "submit", "submitted"}

func (t *walkTraceState) probe(frame uint64, phase string) {
	// The window can submit the previous packet once more after its last
	// update requests shutdown. Keep the completed timestamps until we
	// can match them against the draw time of the actual presentation.
	if t.frame != 0 && frame == t.packet && t.next == len(t.marks) {
		if t.replay.IsZero() && phase == walkPhases[0] {
			t.replay = time.Now()
		}
		if !t.replay.IsZero() {
			return
		}
	}
	if t.frame == 0 || frame != t.packet || t.next >= len(t.marks) || walkPhases[t.next] != phase {
		t.frame = 0
		return
	}
	t.marks[t.next] = t.renderThread.sample()
	t.next++
}

func (t *walkTraceState) limit(start, end time.Time) {
	if t.frame != 0 && t.next == len(t.marks) && t.replay.IsZero() {
		t.limitStart, t.limitEnd = start, end
	}
}

func (t *walkTraceState) take(frame int, drawn time.Time) *walkTiming {
	if frame <= 0 || t.frame != frame || t.next != len(t.marks) {
		return nil
	}
	t.frame = 0
	m := &t.marks
	if drawn.Before(m[3].at) || (!t.replay.IsZero() && !drawn.Before(t.replay)) {
		return nil
	}
	v := walkTiming{Packet: t.packet, Replayed: !t.replay.IsZero(),
		Extract: between(t.extract[0], t.extract[1]), Throttle: between(m[0], m[1]),
		Encode: between(m[1], m[2]), Submit: between(m[2], m[3]), AfterSubmitNS: drawn.Sub(m[3].at).Nanoseconds()}
	if !t.limitStart.Before(m[3].at) && !t.limitEnd.Before(t.limitStart) && !t.limitEnd.After(drawn) {
		v.LimiterValid = true
		v.LimiterNS = t.limitEnd.Sub(t.limitStart).Nanoseconds()
	}
	t.rows = append(t.rows, v)
	return &t.rows[len(t.rows)-1]
}

// A delayed GPU result is identified by packet ID, never by its position
// in the history. A history may have gaps, including at either end.
func (t *walkTraceState) attachGPU(rows []walkInterval) {
	if !t.gpu {
		return
	}
	timings := make(map[uint64]*walkPassTimes, len(t.samples))
	for _, sample := range t.samples {
		if _, seen := timings[sample.Frame]; seen {
			// Multiple submissions used the same packet. A delayed
			// timestamp cannot be assigned to a unique presentation.
			timings[sample.Frame] = nil
			continue
		}
		v := &walkPassTimes{TotalNS: sample.GPU.Nanoseconds(), Incomplete: sample.Incomplete}
		if sample.TimingError != nil {
			v.Error = sample.TimingError.Error()
		}
		for _, p := range sample.Samples {
			v.Compilations += p.Compilations
			switch p.Name {
			case "opaque":
				v.OpaqueNS += p.GPU.Nanoseconds()
			case "shadows":
				v.ShadowNS += p.GPU.Nanoseconds()
			case "depth-prepass":
				v.DepthNS += p.GPU.Nanoseconds()
			case "tonemap":
				v.ToneNS += p.GPU.Nanoseconds()
			}
		}
		timings[sample.Frame] = v
	}
	for i, row := range rows {
		if row.Trace != nil {
			// Even a single result may be ambiguous if the other
			// submission for a reused packet is still in flight.
			if row.Trace.Replayed || (i+1 < len(rows) && rows[i+1].Frame == row.Frame) {
				continue
			}
			row.Trace.GPU = timings[row.Trace.Packet]
		}
	}
	t.samples = nil
}
