package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/lighting/environment"
)

func TestStormLantern(t *testing.T) {
	if err := lanternSurface().Validate(); err != nil {
		t.Fatal(err)
	}
	var k cargoPiece
	for _, q := range quayModels {
		if q.name == "kegs" {
			m, err := cargoMesh(q.name)
			if err != nil {
				t.Fatal(err)
			}
			k = q.fit(m.Bounds)
		}
	}
	if mgl32.Abs(k.height-kegRim) > .003 {
		t.Fatal("keg rim changed", k.height)
	}
	m, err := cargoMesh("lantern")
	if err != nil {
		t.Fatal(err)
	}
	d, err := m.MeshData()
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Indices) == 0 || len(d.Indices)/3 > 6000 || len(d.LODs) == 0 || len(d.LODs[0].Indices) >= len(d.Indices) || d.LODs[0].Error <= 0 {
		t.Fatal("lantern triangle or LOD budget", len(d.Indices)/3, len(d.LODs))
	}
	t.Log(len(d.Indices)/3, "triangles", len(d.LODs), "coarser levels")
	p := k.lantern(m.Bounds)
	p.mesh, p.material = 16, 17
	bottom := float32(10)
	for i := range int(m.VertexCount) {
		pt := p.transform.Mul4x1(vec(m.Position(i)).Vec4(1))
		bottom = min(bottom, pt[1])
		v := k.local(pt[0], pt[2])
		if k.distance(v).Len() > .0001 || mgl32.Abs(v[0]-kegX) > .214 || mgl32.Abs(v[1]-kegZ) > .159 {
			t.Fatal("lamp overhangs support", pt)
		}
	}
	if mgl32.Abs(bottom-lanternBase) > .0001 {
		t.Fatal("lamp base not on shelf", bottom)
	}
	h := harbor{kegLamp: p, cube: 14}
	h.placeCargo()
	if len(h.objects) != 0 || len(h.lights) != 0 {
		t.Fatal("lamp without keg")
	}
	h.cargo = []cargoPiece{k}
	h.placeCargo()
	if len(h.objects) != 5 || len(h.lights) != 1 || h.objects[4].Transform != p.transform || h.lights[0].Position != (vec{p.x, globeY, p.z}) {
		t.Fatal("misplaced fixture")
	}
	for _, board := range h.objects[1:4] {
		tr := board.Transform
		if board.Mesh != h.cube || mgl32.Abs(tr[13]-tr[5]-kegRim) > .0001 || mgl32.Abs(tr[13]+tr[5]-bottom) > .0001 {
			t.Fatal("plank not supported")
		}
	}
	if hit := h.rainHeight(p.x, p.z); hit < globeY || hit > p.height {
		t.Fatal("rain missed lamp", hit)
	}
	if hit := kegRain(mgl32.Vec2{kegX + .17, kegZ}, k.height); hit != lanternBase {
		t.Fatal("rain missed board", hit)
	}
	for _, hour := range []float64{12, 17.75, 21, 12} {
		sky := environment.At(hour)
		var frame gfx.FramePacket
		frame.Instances = append(frame.Instances, h.objects...)
		frame.Lights = append(frame.Lights, h.lights...)
		h.switchLights(&frame, 0, 0, sky)
		if frame.Instances[4].Color[0] != sky.Lamps || frame.Lights[0].Intensity != h.lights[0].Intensity*sky.Lamps || frame.Instances[1].Color != h.objects[1].Color {
			t.Fatal("globe and light disagree", hour)
		}
	}
}
