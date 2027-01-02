package game

import (
	"slices"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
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
	h := harbor{branch: 7, nursery: [6]gfx.MeshID{8, 9, 10, 11, 14, 15}, clayPot: [2]gfx.MeshID{12, 13}, x: walkHalf, z: 3, dry: true}
	h.pot(vec{4.9, .103, 3}, .85, .28, 1)
	if len(h.objects) != 2 || h.objects[0].Mesh != 13 || h.objects[1].Mesh != 9 {
		t.Fatal("expected one stationary pot and one detailed plant")
	}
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

// Trailing vines fall below their pots. Check distance to the stem base
// instead of height when identifying anchored vertices and new growth.
func TestNurseryWind(t *testing.T) {
	for _, build := range []func() *gfx.MeshData{ribbonPlant, monstera, bougainvillea, pothos, hangingPothos, strelitzia} {
		m := build()
		if next := build(); !slices.Equal(next.Vertices, m.Vertices) || !slices.Equal(next.Indices, m.Indices) {
			t.Fatal(m.Label, "changed on rebuild")
		}
		roots, tips := 0, 0
		for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
			p := vec(m.Vertices[i : i+3])
			w := m.Vertices[i+7]
			if !(w >= 0 && w < .15) {
				t.Fatal(m.Label, "excessive flutter", w)
			}
			if p.Len() <= .066 {
				roots++
				if w != 0 {
					t.Fatal(m.Label, "root moves", p)
				}
			}
			if p.Len() > .6 {
				tips++
				if w <= 0 {
					t.Fatal(m.Label, "stiff tip", p)
				}
			}
		}
		if roots == 0 || tips == 0 {
			t.Fatal(m.Label, "missing root or tips")
		}
	}
}

func TestPlanterClearance(t *testing.T) {
	for _, m := range []*gfx.MeshData{ribbonPlant(), monstera(), bougainvillea(), pothos(), strelitzia()} {
		low := float32(1)
		for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
			low = min(low, m.Vertices[i+1])
		}
		// The largest height variation still leaves room for wind.
		if .426+low*.926*1.08 < .018 {
			t.Errorf("%s reaches the paving: %v", m.Label, low)
		}
	}
}

func TestMonsteraVenation(t *testing.T) {
	const n = 128
	set, err := leafSkin(n)
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Color.Mips) != 8 || len(set.Normal.Mips) != 8 || len(set.Packed.Mips) != 8 {
		t.Fatal("missing leaf mip levels")
	}
	mask := set.Color.Mips[0]
	open := 0
	for y := range n {
		for x := range n {
			if mask[4*(x+n*y)+3] == 0 {
				open++
				if x == n/2 || x == 0 || y == 0 || x == n-1 || y == n-1 {
					t.Fatal("leaf openings intersect the midrib or the outer edge")
				}
			}
		}
	}
	if open == 0 || open > n*n/20 {
		t.Fatal("unexpected leaf opening area", open)
	}
	m := monstera()
	var left, right bool
	for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
		u, v := m.Vertices[i+12], m.Vertices[i+13]
		if !(u >= 0 && u <= 1 && v >= 0 && v <= 1) {
			t.Fatal("invalid leaf UV1")
		}
		left = left || u < .14 && v > .5
		right = right || u > .86 && v > .5
	}
	if !left || !right {
		t.Fatal("leaf UVs lost when applying wind weights")
	}
}

func TestRibbonLeafSurface(t *testing.T) {
	const n = 128
	s, err := ribbonSkin(n)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Color.Mips) != 8 || len(s.Normal.Mips) != 8 || len(s.Packed.Mips) != 8 {
		t.Fatal("missing ribbon leaf mip levels")
	}
	pixels := s.Color.Mips[0]
	var across, along float32
	for y := 1; y < n; y++ {
		for x := 1; x < n; x++ {
			i := (y*n + x) * 4
			if pixels[i+3] != 255 {
				t.Fatal("ribbon blades must be opaque")
			}
			across += mgl32.Abs(float32(pixels[i]) - float32(pixels[i-n*4]))
			along += mgl32.Abs(float32(pixels[i]) - float32(pixels[i-4]))
		}
	}
	if across <= along || along <= 0 {
		t.Fatal("fibres should follow the length of the leaf", across, along)
	}
	m := ribbonPlant()
	var edges [2]bool
	for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
		v := m.Vertices[i:]
		if v[6] == 0 && v[13] < .05 {
			edges[0] = true
		}
		if v[6] == 1 && v[13] > .95 {
			edges[1] = true
		}
	}
	if !edges[0] || !edges[1] {
		t.Fatal("UV1 no longer covers the whole blade")
	}
}
