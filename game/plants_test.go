package game

import (
	"slices"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
)

func TestPlantWindWeights(t *testing.T) {
	for _, mesh := range []*gfx.MeshData{branchMesh(), fernSpray()} {
		roots, tips := 0, 0
		for i := 0; i < len(mesh.Vertices); i += mesh.Format.Floats() {
			y, weight := mesh.Vertices[i+1], mesh.Vertices[i+7]
			if y == 0 {
				roots++
				if weight != 0 {
					t.Fatal(mesh.Label, "root moves in wind", weight)
				}
			} else if y > .9 {
				tips++
				if !(weight > 0 && weight <= 1) {
					t.Fatal(mesh.Label, "bad tip weight", weight)
				}
			}
		}
		if roots == 0 || tips == 0 {
			t.Fatal(mesh.Label, "missing root or tip")
		}
	}
}

func TestFernWalk(t *testing.T) {
	h := harbor{fern: 1, branch: 2, trunk: 3, dry: true}
	h.streetPalm(1, palmRows[0], 7, 1)
	h.streetPalm(-1, palmRows[0], 7, 1)
	if err := h.selectView("ferns"); err != nil {
		t.Fatal(err)
	}
	rest := slices.Clone(h.objects)
	var p gfx.FramePacket
	var peak float32
	for frame := range 241 {
		h.place(fernPose(float32(frame) / 240))
		d := mgl32.Vec2{h.x - palmX, h.z - palmRows[0]}.Len()
		if d < clearance-.00001 || h.x > walkHalf || h.tilt >= 0 {
			t.Fatalf("invalid walk at %d: %v %v", frame, h.x, h.z)
		}
		h.stepPlants()
		p.Reset()
		p.Instances = append(p.Instances, gfx.Instance{Mesh: 99})
		if err := h.frame(&p, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		for i, obj := range p.Instances[1:] {
			src := rest[i]
			if src.Mesh != h.fern || src.Transform[12] < 0 {
				if obj != src {
					t.Fatalf("unrelated object %d moved at %d", i, frame)
				}
				continue
			}
			if obj.MotionID != uint64(i+1) || obj.Transform.Col(3) != src.Transform.Col(3) {
				t.Fatalf("lost motion identity or root at %d", i)
			}
			peak = max(peak, src.Transform.Col(1).Sub(obj.Transform.Col(1)).Len())
		}
	}
	if peak < .06 || !slices.Equal(rest, h.objects) {
		t.Fatal("missing contact or mutated rest pose", peak)
	}
	for range 90 {
		h.stepPlants()
	}
	objects := slices.Clone(rest)
	h.bendPlants(objects)
	if !slices.Equal(objects, rest) {
		t.Fatal("ferns did not settle")
	}
}

func TestPottedShrubContact(t *testing.T) {
	h := harbor{branch: 7, x: walkHalf, z: 3, dry: true}
	h.pot(vec{4.9, .103, 3}, .85, .28, 1)
	if err := h.selectView("bay"); err != nil {
		t.Fatal(err)
	}
	for range 12 {
		h.stepPlants()
	}
	draw := func() []gfx.Instance {
		var p gfx.FramePacket
		if err := h.frame(&p, 320, 180, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		return p.Instances
	}
	pose := draw()
	if pose[0] != h.objects[0] || !slices.Equal(pose, draw()) {
		t.Fatal("pot moved or repeated draw changed the simulation")
	}
	for i := 1; i < len(pose); i++ {
		if pose[i].Transform[4] <= h.objects[i].Transform[4] || pose[i].MotionID == 0 {
			t.Fatal("spray did not bend away from player", i)
		}
	}
	h.resetPlants()
	if !slices.Equal(draw(), h.objects) {
		t.Fatal("restart left the shrub bent")
	}
}
