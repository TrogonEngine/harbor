package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestOrchidWindow(t *testing.T) {
	var s harbor
	meshes := map[gfx.MeshID]*assets.Mesh{}
	budgets := map[string]int{"falena": 13000, "cattleya": 11700, "pintada": 9600}
	err := s.orchids.prepare(func(m *assets.Mesh, p *cargoPiece) error {
		p.mesh = gfx.MeshID(10 + len(meshes))
		p.material = gfx.MaterialID(10 + p.mesh)
		meshes[p.mesh] = m
		if m.IndexCount()/3 > budgets[p.name] || len(m.LODs) == 0 {
			t.Fatal("orchid budget or missing LOD", p.name)
		}
		data, e := m.MeshData()
		if e != nil {
			return e
		}
		t.Log(p.name, len(data.Indices)/3, "triangles", len(m.LODs), "lower levels, last", len(data.LODs[len(m.LODs)-1].Indices)/3)
		// The flower colours now live in the shared atlas. Even the last
		// LOD needs the petal, lip, column and stem or bud tiles.
		if data.Format != gfx.MeshPosNormalUVTangent {
			t.Fatal("unexpected orchid vertex layout")
		}
		checkTiles := func(indices []uint32) {
			t.Helper()
			var seen [5]bool
			for _, index := range indices {
				k := int(index) * data.Format.Floats()
				u, v := data.Vertices[k+6], data.Vertices[k+7]
				if u <= .75 {
					seen[0] = true
					continue
				}
				if u < .76 || u > .99 || v < .01 || v > .99 {
					t.Fatal(p.name, "invalid petal UV", u, v)
				}
				seen[1+int(v*4)] = true
			}
			for tile, ok := range seen {
				if !ok {
					t.Fatal(p.name, "missing orchid atlas region", tile)
				}
			}
		}
		checkTiles(data.Indices)
		for _, lod := range data.LODs {
			checkTiles(lod.Indices)
		}
		maps, e := cargoMaps(p.name)
		if e != nil {
			return e
		}
		edge := uint32(1024)
		if p.name == "pintada" {
			edge = 512
		}
		for _, tex := range []*gfx.TextureData{&maps.Color, &maps.Packed, &maps.Normal} {
			if tex.Width != edge || tex.Height != edge || edge>>(len(tex.Mips)-1) != 1 {
				t.Fatal("bad orchid mip chain", p.name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	origin := vec{-5.88, .081, -8}
	at := func(x, y, z float32) vec { return origin.Add(vec{x, y, z}) }
	s.shops = [4]gfx.MaterialID{1, 2, 3, 4}
	s.orchids.stand = 7
	s.displayProps(at, mgl32.HomogRotate3DY(math.Pi/2), s.shops[3], 0)
	count, stands := 0, 0
	right := float32(-1.14)
	for _, o := range s.objects {
		if o.Mesh == s.orchids.stand {
			stands++
		}
		m := meshes[o.Mesh]
		if m == nil {
			continue
		}
		spec := orchidPots[count]
		if spec.depth+spec.radius > -.129 || spec.depth-spec.radius < -.64 {
			t.Fatal("stand off shelf", spec.name)
		}
		if o.Material != gfx.MaterialID(o.Mesh+10) || o.Mesh != s.orchids.plants[count].mesh {
			t.Fatal("wrong order or material", spec.name)
		}
		lo, hi := vec{10, 10, 10}, vec{-10, -10, -10}
		for k := range int(m.VertexCount) {
			p := o.Transform.Mul4x1(vec(m.Position(k)).Vec4(1)).Vec3().Sub(origin)
			v := vec{.64 - p[2], p[1] - displayShelf, p[0]}
			for j := range 3 {
				lo[j] = min(lo[j], v[j])
				hi[j] = max(hi[j], v[j])
			}
			if v[1] < spec.rise+.012 {
				delta := vec{v[0] - spec.across, 0, v[2] - spec.depth}
				if delta.Len() > .95*spec.radius {
					t.Fatal("pot overhang", spec.name, v)
				}
			}
		}
		t.Logf("%s bounds %.3f to %.3f", spec.name, lo, hi)
		if lo[0] < right || hi[0] > 1.14 || lo[2] < -.64 || hi[2] > -.035 || hi[1] > 1.329 {
			t.Error("orchid crosses frame, neighbour, cloth or glass", spec.name)
		}
		if mgl32.Abs(lo[1]-spec.rise) > .0001 {
			t.Error("floating pot", spec.name)
		}
		right = hi[0]
		count++
	}
	if count != 3 || stands != 3 || len(meshes) != 3 || len(s.lights) != 1 {
		t.Fatal("missing orchid or stand", count, stands)
	}
}

func TestOrchidCamera(t *testing.T) {
	stage := harborstage.Default()
	delta := vec{.4, .23, -.18}
	stage.Shops[3] = vec(stage.Shops[3]).Add(delta)
	for _, name := range []string{"orquideas", "orquidario", "falena", "pintada", "cattleya"} {
		var h harbor
		if err := h.selectView(name); err != nil {
			t.Fatal(err)
		}
		p, d := h.cameraPose()
		h.stage = &stage
		eye, aim := h.cameraPose()
		if eye.Sub(p).Sub(delta).Len() > .0001 || aim.Sub(d).Len() > .0001 {
			t.Fatal("camera moved off the display", name)
		}
	}
	h := harbor{camera: viewpoints["orquidario"]}
	start, dir := h.cameraPose()
	prev := start
	for tick := 1; tick <= 720; tick++ {
		h.seconds = float32(tick) / 60
		eye, aim := h.cameraPose()
		if math.IsNaN(float64(aim.Len())) || eye[0] < -5.78 || eye[1] < 1.27 || eye.Sub(prev).Len() > .011 || aim[0] >= 0 {
			t.Fatal("orchid tracking", tick, eye, aim)
		}
		if tick == 360 && eye.Sub(start).Len() < 1 {
			t.Fatal("missed close-up")
		}
		if tick == 720 && (eye.Sub(start).Len() > .0001 || aim.Sub(dir).Len() > .0001) {
			t.Fatal("open camera loop")
		}
		prev = eye
	}
}
