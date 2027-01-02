package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/lighting/environment"
)

func TestCeramicWindows(t *testing.T) {
	for _, metal := range []bool{true, false} {
		m := cabinet(metal)
		if len(m.Indices) == 0 || len(m.Indices)/3 > 9400 {
			t.Fatal("empty or oversized cabinet", metal, len(m.Indices)/3)
		}
	}
	var s harbor
	meshes := map[gfx.MeshID]*assets.Mesh{}
	load := func(m *assets.Mesh, p *cargoPiece) error {
		p.mesh = gfx.MeshID(len(meshes) + 1)
		meshes[p.mesh] = m
		p.material = gfx.MaterialID(15 + p.mesh)
		return nil
	}
	if err := s.ceramics.prepare(func(m *assets.Mesh, p *cargoPiece) error {
		t.Log(p.name, m.VertexCount, "vertices", m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
		if m.IndexCount()/3 > 6000 || len(m.LODs) < 1 {
			t.Fatalf("mesh budget or LODs for %s", p.name)
		}
		maps, err := cargoMaps(p.name)
		if err != nil {
			return err
		}
		for _, tex := range []*gfx.TextureData{&maps.Color, &maps.Normal, &maps.Packed} {
			if tex.Width != 512 || tex.Width != tex.Height || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("incomplete map", p.name)
			}
		}
		return load(m, p)
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.books.prepare(load); err != nil {
		t.Fatal(err)
	}
	if err := s.loadCafe(load); err != nil {
		t.Fatal(err)
	}
	for side, sign := range []float32{-1, 1} {
		base := vec{5.67 * sign, .281, -11}
		s.objects = nil
		at := func(depth, y, u float32) vec { return base.Add(vec{-sign * depth, y, u}) }
		s.ceramicWindow(at, mgl32.HomogRotate3DY(-sign*math.Pi/2), side)
		right := float32(-1.14)
		count := 0
		for _, o := range s.objects {
			m := meshes[o.Mesh]
			if m == nil {
				continue
			}
			bottom, left, edge := float32(10), float32(10), float32(-10)
			for i := range int(m.VertexCount) {
				v := o.Transform.Mul4x1(vec(m.Position(i)).Vec4(1)).Vec3().Sub(base)
				d, u := v[0]*sign, (v[2]-.64)*sign
				if d < .129 || d > .655 || mgl32.Abs(u) > 1.14 || v[1] > 1.809 {
					t.Fatal("outside cabinet", side, o.Mesh, v)
				}
				bottom, left, edge = min(bottom, v[1]), min(left, u), max(edge, u)
			}
			t.Log(side, o.Mesh, left, edge, bottom)
			if left <= right || side == 1 && (left < -.632 || edge > .632) {
				t.Fatal("piece behind frame or overlapping", side, o.Mesh, left, right, edge)
			}
			rise := float32(0)
			if side == 0 {
				rise = []float32{jugStand, dishStand, roosterStand}[count]
			}
			if mgl32.Abs(bottom-displayShelf-rise) > .0001 {
				t.Fatal("unsupported", side, o.Mesh, bottom)
			}
			right = edge
			count++
		}
		if count != 3 {
			t.Fatal("incomplete display", side, count)
		}
	}
	if s.ceramics.lamp != 1 || len(s.lights) != 2 {
		t.Fatal("missing display light")
	}
	p := gfx.FramePacket{Lights: append([]gfx.Light{{Intensity: 5}}, s.lights...)}
	s.switchLights(&p, 0, 1, environment.Daylight{Lamps: 1})
	if p.Lights[0].Intensity != 5 || p.Lights[1].Intensity >= .38*s.lights[0].Intensity || p.Lights[2].Intensity != s.lights[1].Intensity {
		t.Fatal("daylight gain leaked beyond the cabinet")
	}
}

func TestCeramicCamera(t *testing.T) {
	var s harbor
	for _, name := range []string{"ceramica", "bilha", "travessa", "galo", "viela", "sala", "olaria"} {
		s.stage = nil
		if err := s.selectView(name); err != nil {
			t.Fatal(err)
		}
		eye, dir := s.cameraPose()
		stage := harborstage.Default()
		slot := 0
		if name == "sala" {
			slot = 9
		}
		shift := vec{.233, .37, -.4}
		stage.Shops[slot] = vec(stage.Shops[slot]).Add(shift)
		s.stage = &stage
		moved, aim := s.cameraPose()
		if moved.Sub(eye).Sub(shift).Len() > .0001 || aim.Sub(dir).Len() > .0001 {
			t.Fatal("wrong storefront", name)
		}
	}
	first, dir := s.cameraPose()
	last := first
	for i := 1; i <= 720; i++ {
		s.seconds = float32(i) / 60
		eye, aim := s.cameraPose()
		if eye.Sub(last).Len() > .014 || aim[0] > -.54 || math.IsNaN(float64(aim.Len())) {
			t.Fatal("discontinuous tour", i, eye, aim)
		}
		if i == 720 && (eye.Sub(first).Len() > .0001 || aim.Sub(dir).Len() > .0001) {
			t.Fatal("loop failed to close")
		}
		last = eye
	}
}
