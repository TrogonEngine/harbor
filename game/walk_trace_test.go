package game

import (
	"errors"
	"testing"
	"time"

	"github.com/trogonengine/trogon/graphics/render"
)

func TestWalkTraceSpan(t *testing.T) {
	now := time.Now()
	a := walkClock{at: now, thread: 4, cpu: 50, queue: 150, valid: true}
	b := walkClock{at: now.Add(100), thread: 4, cpu: 60, queue: 210, valid: true}
	if got := between(a, b); got != (walkSpan{Thread: 4, CPUValid: true, WallNS: 100, CPUNS: 10, RunnableNS: 60}) {
		t.Fatal(got)
	}
	b.thread = 5
	if got := between(a, b); got != (walkSpan{WallNS: 100}) {
		t.Fatal("combined counters across threads", got)
	}
	b.thread, b.queue = 4, 149
	if between(a, b).CPUValid {
		t.Fatal("accepted counter reset")
	}
}

func TestWalkTraceGaps(t *testing.T) {
	var state walkTraceState
	defer state.stop()
	record := func(id int) {
		state.beginExtract(id, uint64(id))
		state.endExtract()
		for _, phase := range walkPhases {
			state.probe(uint64(id), phase)
		}
	}
	record(3)
	if state.take(4, time.Now()) != nil {
		t.Fatal("reused stale frame")
	}
	state.beginExtract(5, 5)
	state.endExtract()
	state.probe(5, "submit")
	if state.take(5, time.Now()) != nil {
		t.Fatal("accepted missing throttle and encode")
	}
	record(6)
	a := state.take(6, time.Now())
	if a == nil || state.take(6, time.Now()) != nil {
		t.Fatal("frame must be consumed exactly once")
	}
	record(7)
	b := state.take(7, time.Now())
	record(9)
	c := state.take(9, time.Now())
	state.gpu = true
	state.samples = []render.TimedFrame{
		{Frame: 9, TimingError: errors.New("missing query")},
		{Frame: 6, GPU: 60, Samples: []render.PassSample{{Name: "shadows", GPU: 21}, {Name: "shadows", GPU: 22}, {Name: "opaque", GPU: 17, Compilations: 1}}},
	}
	state.attachGPU([]walkInterval{{Frame: 6, Trace: a}, {Frame: 7, Trace: b}, {Frame: 8}, {Frame: 9, Trace: c}})
	if a.GPU == nil || a.GPU.TotalNS != 60 || a.GPU.ShadowNS != 43 || a.GPU.Compilations != 1 || b.GPU != nil || c.GPU == nil || c.GPU.Error == "" {
		t.Fatalf("incorrect delayed pass attribution %+v %+v %+v", a.GPU, b.GPU, c.GPU)
	}
}

func TestWalkTraceReusedPacket(t *testing.T) {
	var state walkTraceState
	defer state.stop()
	submit := func(packet uint64) {
		for _, phase := range walkPhases {
			state.probe(packet, phase)
		}
	}
	state.beginExtract(4, 4)
	state.endExtract()
	submit(4)
	first := state.take(4, time.Now())
	if first == nil {
		t.Fatal("missing original extraction")
	}
	submit(4)
	if state.take(4, time.Now()) != nil {
		t.Fatal("reused packet acquired another extraction")
	}
	state.beginExtract(5, 6)
	state.endExtract()
	submit(6)
	next := state.take(5, time.Now())
	if next == nil || next.Packet != 6 {
		t.Fatal("lost trace after reuse", next)
	}
	state.gpu = true
	state.samples = []render.TimedFrame{{Frame: 4, GPU: 40}, {Frame: 6, GPU: 60}}
	state.attachGPU([]walkInterval{{Frame: 4, Trace: first}, {Frame: 4}, {Frame: 5, Trace: next}})
	if first.GPU != nil || next.GPU == nil || next.GPU.TotalNS != 60 {
		t.Fatal("ambiguous or shifted GPU result", first.GPU, next.GPU)
	}
	state.samples = []render.TimedFrame{{Frame: 4, GPU: 40}, {Frame: 4, GPU: 41}}
	state.attachGPU([]walkInterval{{Frame: 4, Trace: first}})
	if first.GPU != nil {
		t.Fatal("accepted duplicate timestamps", first.GPU)
	}
	state.beginExtract(6, 7)
	state.endExtract()
	submit(6)
	if state.take(6, time.Now()) != nil {
		t.Fatal("matched the extraction counter instead of the packet ID")
	}
}

func TestWalkTraceFinalDraw(t *testing.T) {
	var state walkTraceState
	defer state.stop()
	submit := func() {
		for _, phase := range walkPhases {
			state.probe(11, phase)
		}
	}
	state.beginExtract(9, 11)
	state.endExtract()
	submit()
	end := state.marks[3].at
	state.limit(end, end)
	submit()
	// Place the replay after the original draw deterministically, even
	// on platforms with coarse wall clocks.
	state.replay = end.Add(5 * time.Millisecond)
	state.limit(state.replay, state.replay.Add(time.Second))
	got := state.take(9, end.Add(time.Millisecond))
	if got == nil || !got.Replayed || !got.LimiterValid || got.LimiterNS != 0 || got.AfterSubmitNS != 1e6 {
		t.Fatalf("lost final presentation before replay: %+v", got)
	}
	state.gpu = true
	state.samples = []render.TimedFrame{{Frame: 11, GPU: 8}}
	state.attachGPU([]walkInterval{{Frame: 9, Trace: got}})
	if got.GPU != nil {
		t.Fatal("assigned an ambiguous GPU result")
	}
	state.beginExtract(9, 11)
	state.endExtract()
	submit()
	submit()
	if state.take(9, state.replay) != nil {
		t.Fatal("attributed the original packet to a later replay")
	}
}

func TestWalkTraceLimiter(t *testing.T) {
	var state walkTraceState
	defer state.stop()
	for _, tc := range []struct {
		start, end time.Duration
		valid      bool
	}{{3, 7, true}, {-2, 3, false}, {3, 1, false}, {2, 11, false}} {
		state.beginExtract(8, 11)
		state.endExtract()
		for _, phase := range walkPhases {
			state.probe(11, phase)
		}
		at := state.marks[3].at
		state.limit(at.Add(tc.start), at.Add(tc.end))
		got := state.take(8, at.Add(10))
		if got == nil || got.LimiterValid != tc.valid || (tc.valid && got.LimiterNS != 4) || got.AfterSubmitNS != 10 {
			t.Fatalf("limit %+v: got %+v", tc, got)
		}
	}
}
