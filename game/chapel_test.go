package game

import (
	"bytes"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestChapelPieces(t *testing.T) {
	for _, tc := range []struct {
		name string
		edge uint32
	}{{"portada", 2048}, {"sino", 1024}} {
		m, err := cargoMesh(tc.name)
		if err != nil {
			t.Fatal(err)
		}
		d, err := m.MeshData()
		if err != nil {
			t.Fatal(err)
		}
		levels := []int{len(d.Indices) / 3}
		for _, lod := range d.LODs {
			levels = append(levels, len(lod.Indices)/3)
		}
		t.Log(tc.name, levels)
		if levels[0] == 0 || levels[0] > 6000 || len(levels) < 3 || d.Format != gfx.MeshPosNormalUVTangent {
			t.Fatal(tc.name, "missing tangents or invalid triangle budgets", levels)
		}
		maps, err := cargoMaps(tc.name)
		if err != nil {
			t.Fatal(err)
		}
		for _, tex := range []gfx.TextureData{maps.Color, maps.Packed, maps.Normal} {
			if tex.Width != tc.edge || tex.Height != tc.edge || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("missing mip", tex.Label)
			}
		}
		p := chapelPiece(tc.name, m.Bounds)
		lo := p.transform.Mul4x1(vec(m.Bounds.Min).Vec4(1))
		hi := p.transform.Mul4x1(vec(m.Bounds.Max).Vec4(1))
		if tc.name == "portada" {
			if lo[0] > -.82 || hi[0] < .82 || lo[1] > .207 || hi[1] < 2.715 || lo[2] < -.16 || hi[2] > .09 {
				t.Fatal("door misses casing", lo, hi)
			}
		} else if mgl32.Abs(hi[1]) > .001 || lo[1] < -.9 || mgl32.Abs(lo[0]) > .51 || mgl32.Abs(lo[2]) > .51 {
			t.Fatal("bell misses beam or intersects stone", lo, hi)
		}
	}
}

func TestChapelGlass(t *testing.T) {
	if err := roseLight().Validate(); err != nil {
		t.Fatal(err)
	}
	m := roseWindow()
	if len(m.Indices) != 64*3 || len(m.Vertices) != 65*m.Format.Floats() {
		t.Fatal("open rose")
	}
	for i := 0; i < len(m.Indices); i += 3 {
		a, b := int(m.Indices[i+1])*m.Format.Floats(), int(m.Indices[i+2])*m.Format.Floats()
		if vec(m.Vertices[a : a+3]).Cross(vec(m.Vertices[b : b+3]))[2] <= 0 {
			t.Fatal("flipped pane", i)
		}
	}
	maps, err := roseGlass()
	if err != nil {
		t.Fatal(err)
	}
	if len(maps.Color.Mips) != 10 || len(maps.Packed.Mips) != 10 || len(maps.Normal.Mips) != 10 {
		t.Fatal("missing glass mip")
	}
	h := harbor{clock: dayClock{active: true, paused: true}}
	h.sanctuary = chapelArt{glass: 81, window: 92, door: cargoPiece{mesh: 93}, bell: cargoPiece{mesh: 94}}
	h.populate()
	for _, hour := range []float64{12, 0} {
		h.clock.hour = hour
		var p gfx.FramePacket
		if err := h.frame(&p, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		counts := map[gfx.MeshID]int{}
		for _, o := range p.Instances {
			counts[o.Mesh]++
			if o.Material == 81 && (o.Color[0] > .5) != (hour == 0) {
				t.Fatal("wrong dimmer", hour, o.Color)
			}
		}
		for _, id := range []gfx.MeshID{92, 93, 94} {
			if counts[id] != 1 {
				t.Fatal("chapel piece duplicated or absent", id)
			}
		}
		if n := h.sanctuary.archLight; n <= 0 || (p.Lights[n-1].Intensity > 0) != (hour == 12) {
			t.Fatal("wrong arch daylight", hour)
		}
	}
}

func TestChapelLightingCoverage(t *testing.T) {
	h := harbor{enhanced: true, cube: 1, slate: 2, glass: 3}
	h.populate()
	h.buildBounceGeometry()
	for _, point := range []vec{{.66, 2.92, 23.84}, {-3.116, 8, 23.82}, {-21, 3, 12}} {
		for i, x := range point {
			if x < h.quayLight.Min[i] || x > h.quayLight.Max[i] {
				t.Fatal("outside grid", point)
			}
		}
	}
	for _, o := range h.bounce {
		if o.Transform == h.objects[h.landingDeck-1].Transform {
			t.Fatal("buried landing probes")
		}
	}
	for _, name := range []string{"capela", "portada", "vitral", "sino"} {
		if err := h.selectView(name); err != nil {
			t.Fatal(err)
		}
		eye, forward := h.cameraPose()
		if eye[1] < 2.5 || forward[2] < .9 {
			t.Fatal(name, eye, forward)
		}
	}
}

func TestPortalContinuity(t *testing.T) {
	original, err := cargoMesh("portada")
	if err != nil {
		t.Fatal(err)
	}
	mesh, err := original.MeshData()
	if err != nil {
		t.Fatal(err)
	}
	n := len(mesh.Indices)
	portalMesh(&mesh)
	if len(mesh.LODs) != 0 || len(mesh.Indices) != n || n == 0 {
		t.Fatal("door carving can change during the approach")
	}
	full, err := cargoMaps("portada")
	if err != nil {
		t.Fatal(err)
	}
	lite, err := cargoMaps("portada")
	if err != nil {
		t.Fatal(err)
	}
	portalFinish(&full, true)
	portalFinish(&lite, false)
	for _, pair := range [][2]gfx.TextureData{{full.Color, lite.Color}, {full.Normal, lite.Normal}, {full.Packed, lite.Packed}} {
		a, b := pair[0], pair[1]
		if a.Width != 2048 || b.Width != 512 || b.Height != 512 || len(b.Mips) != 10 {
			t.Fatal("wrong door texture budget", b.Label)
		}
		for i, mip := range b.Mips {
			if !bytes.Equal(a.Mips[i+2], mip) {
				t.Fatal("materials disagree between presets", b.Label, i)
			}
		}
	}
	// Gold must still catch light, but exposed blue paint should have a
	// broad response, even at the first level shared by the two presets.
	var paint, metal int
	color, mr := lite.Color.Mips[0], lite.Packed.Mips[0]
	for i := 0; i < len(color); i += 4 {
		if int(color[i+2])-int(color[i]) > 50 && mr[i+1] >= 145 {
			paint++
		}
		if int(color[i])-int(color[i+2]) > 65 && mr[i+1] < 145 && mr[i+2] > 155 {
			metal++
		}
	}
	if paint < 1500 || metal < 50 {
		t.Fatal("door lost satin paint or brass", paint, metal)
	}
}
