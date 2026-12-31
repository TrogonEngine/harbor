package game

import (
	"errors"
	"testing"
	"time"

	"github.com/trogonengine/trogon/render"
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
