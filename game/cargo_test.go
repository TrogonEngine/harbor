package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestQuayDeliveries(t *testing.T) {
	st := harborstage.Default()
	s := harbor{stage: &st, fishBox: 90}
	for i, q := range quayModels {
		m, err := cargoMesh(q.name)
		if err != nil {
			t.Fatal(err)
		}
		data, err := m.MeshData()
		if err != nil {
			t.Fatal(err)
		}
		if len(data.Indices) == 0 || data.Format != gfx.MeshPosNormalUVTangent {
			t.Fatal("missing geometry or tangents", q.name)
		}
		switch q.name {
		case "crabs":
			if len(data.Indices)/3 > 8192 || len(data.LODs) < 2 {
				t.Fatal("oversized tray or missing LODs")
			}
			// A broad horizontal face across the mouth would conceal the catch.
			for j := 0; j < len(data.Indices); j += 3 {
				a := vec(m.Position(int(data.Indices[j])))
				b := vec(m.Position(int(data.Indices[j+1])))
				c := vec(m.Position(int(data.Indices[j+2])))
				if min(a[1], b[1], c[1]) > .30 && mgl32.Abs(b.Sub(a).Cross(c.Sub(a))[1]) > .25 {
					t.Fatal("covered crab tray", j/3)
				}
			}
		case "gull", "catch", "scale", "ring", "cat":
			if len(data.Indices)/3 > 8000 || len(data.LODs) < 2 {
				t.Fatal("unexpected triangle budget or missing distance levels", q.name)
			}
		}
		p := q.fit(m.Bounds)
		if !s.cargoFits(p) {
			t.Fatal("delivery overlaps a default palm", q.name)
		}
		p.mesh = gfx.MeshID(i + 91)
		s.cargo = append(s.cargo, p)
		var minY float32 = 10
		for j := range int(m.VertexCount) {
			v := p.transform.Mul4x1(vec(m.Position(j)).Vec4(1))
			minY = min(minY, v[1])
			if q.name == "ring" {
				if v[2] > -17.78-walkRadius || v[2] < postZ+.125 || v[1] > postTop {
					t.Fatal("lifebuoy intersects the walk, post or bird", v)
				}
				continue
			}
			if (q.name == "scale" || q.name == "cat" || q.name == "crabs") && p.distance(p.local(v[0], v[2])).Len() > .0001 {
				t.Fatal(q.name, "overhangs crate footprint", v)
			}
			if q.name == "gull" {
				if v[2] > -17.78-walkRadius {
					t.Fatal("bird projects into the walk", v)
				}
				if v[1] < postTop+.02 && (mgl32.Vec2{v[0] - postSpacing, v[2] - postZ}).Len() > .128 {
					t.Fatal("foot misses post cap", v)
				}
				continue
			}
			if !(mgl32.Abs(v[0]) > 1.10 && mgl32.Abs(v[0]) < curbX-.116 && v[2] > -17.45 && v[2] < cargoStart-walkRadius) {
				t.Fatal("outside the loading strip", q.name, v)
			}
		}
		switch q.name {
		case "gull":
			if minY < postTop-.01 || minY > postTop {
				t.Fatal("bird not resting on post", minY)
			}
		case "ring":
			if mgl32.Abs(minY-ringBottom) > .0001 {
				t.Fatal("wrong hanging height", minY)
			}
		case "catch", "scale", "cat", "crabs":
			if mgl32.Abs(minY-2*crateHeight) > .0001 {
				t.Fatal("not resting on boxes", q.name, minY)
			}
		default:
			if mgl32.Abs(minY) > .0001 {
				t.Fatal("not resting on cobbles", q.name, minY)
			}
		}
		set, err := cargoMaps(q.name)
		if err != nil {
			t.Fatal(err)
		}
		for _, tex := range []*gfx.TextureData{&set.Color, &set.Normal, &set.Packed} {
			if tex.Width != tex.Height || tex.Width > 1024 || tex.Width < 512 || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("missing texture level", tex.Label)
			}
		}
		if set.Color.Format != gfx.FormatBC7RGBAUnormSRGB || set.Normal.Format != gfx.FormatBC5RGUnorm || set.Packed.Format != gfx.FormatBC7RGBAUnorm {
			t.Fatal("unexpected map encoding", q.name)
		}
		t.Log(q.name, len(data.Indices)/3, "triangles", len(data.LODs), "coarser levels")
	}
	s.waterfront()
	for _, p := range s.cargo {
		if p.name == "catch" || p.name == "scale" || p.name == "cat" || p.name == "crabs" {
			checkFishBoxes(t, &s, p)
		}
		count := 0
		for _, obj := range s.objects {
			if obj.Mesh == p.mesh && obj.ReflectInWater && obj.Transform == p.transform {
				count++
			}
		}
		if count != 1 {
			t.Fatal("missing or duplicate reflected delivery", p.name, count)
		}
		st.Palms[0] = vec{p.x, .103, p.z}
		if s.cargoFits(p) {
			t.Fatal("custom palm should take priority", p.name)
		}
		st.Palms[0] = harborstage.Default().Palms[0]
	}
}

func checkFishBoxes(t *testing.T, s *harbor, load cargoPiece) {
	t.Helper()
	box := fishCrate()
	stride := box.Format.Floats()
	levels := 0
	for _, obj := range s.objects {
		if obj.Mesh != s.fishBox || obj.Transform[12] != load.x || obj.Transform[14] != load.z {
			continue
		}
		lo, hi := float32(10), float32(-10)
		for i := 0; i < len(box.Vertices); i += stride {
			v := obj.Transform.Mul4x1(vec(box.Vertices[i : i+3]).Vec4(1))
			lo, hi = min(lo, v[1]), max(hi, v[1])
			if load.distance(load.local(v[0], v[2])).Len() > .0001 {
				t.Fatal("box protrudes beyond collision footprint", v)
			}
		}
		if !obj.ReflectInWater || mgl32.Abs(lo-float32(levels)*crateHeight) > .0001 || mgl32.Abs(hi-lo-crateHeight) > .0001 {
			t.Fatal("incorrect box placement", levels, lo, hi)
		}
		levels++
	}
	if levels != 2 {
		t.Fatal("expected two stacked boxes", levels)
	}
}

func TestCargoWalkAndRain(t *testing.T) {
	s := harbor{}
	for _, q := range quayModels {
		m, err := cargoMesh(q.name)
		if err != nil {
			t.Fatal(err)
		}
		s.cargo = append(s.cargo, q.fit(m.Bounds))
	}
	for _, x := range []float32{-walkHalf, -.95, 0, .95, walkHalf} {
		s.x, s.z = x, -13
		for range 100 {
			s.move(0, -.054)
		}
		if s.x != x || s.z > -17.7 {
			t.Fatal("blocked approach to water", x, s.x, s.z)
		}
	}
	for _, p := range s.cargo {
		s.x, s.z = 0, p.z
		for range 50 {
			s.move(.054*p.x/mgl32.Abs(p.x), 0)
		}
		if p.distance(p.local(s.x, s.z)).Len() < walkRadius-.0001 {
			t.Fatal("walked through", p.name, s.x, s.z)
		}
		localX, want := float32(0), p.height
		switch p.name {
		case "trike":
			localX = -.59
			want = .905
		case "freight":
			want = trapY + trapRadius
		case "cat", "scale":
			if h := s.cargoRain(p.x+.24, p.z); h != 2*crateHeight {
				t.Fatal(p.name, "shelters the exposed crate edge", h)
			}
		case "ring":
			if h := s.cargoRain(p.x+.8*p.half[0], p.z); mgl32.Abs(h-(ringBottom+.8*ringSize)) > .001 {
				t.Fatal("rain misses the curved rim", h)
			}
		case "gull":
			localX = -.18
		}
		at := mgl32.Rotate3DY(p.yaw).Mul3x1(vec{localX, 0, 0})
		if h := s.rainHeight(p.x+at[0], p.z+at[2]); mgl32.Abs(h-want) > .001 {
			t.Fatal("wrong rain surface", p.name, h)
		}
	}
	if s.rainHeight(0, -15) != 0 {
		t.Fatal("cargo shelters the open lane")
	}
	for name, route := range routes {
		for k := 0; k <= route.ticks; k++ {
			v := route.pose(float32(k) / float32(route.ticks))
			for _, p := range s.cargo {
				if p.distance(p.local(v.x, v.z)).Len() < walkRadius {
					t.Fatal(name, "walk intersects", p.name, k)
				}
			}
		}
	}
}

func TestFishTrap(t *testing.T) {
	m := fishTrap()
	if len(m.LODs) != 1 || !(m.LODs[0].Error > 0) || len(m.LODs[0].Indices) >= len(m.Indices) {
		t.Fatal("missing distant mesh")
	}
	stride := m.Format.Floats()
	for _, indices := range [][]uint32{m.Indices, m.LODs[0].Indices} {
		if len(indices) == 0 || len(indices)%3 != 0 {
			t.Fatal("incomplete trap triangles")
		}
		for _, i := range indices {
			if int(i) >= len(m.Vertices)/stride {
				t.Fatal("invalid trap index", i)
			}
		}
	}
	for j := 0; j < len(m.Vertices); j += stride {
		v := m.Vertices[j : j+stride]
		if !(mgl32.Abs(v[0]) <= .5 && v[1] > .45 && v[1] < 1.11 && mgl32.Abs(v[2]) < .41) {
			t.Fatal("outside parcel", v[:3])
		}
		if !(mgl32.Abs(vec(v[3:6]).Len()-1) < 1e-4) {
			t.Fatal("invalid trap normal", v[3:6])
		}
	}
	t.Log("Fish trap triangles, full and distant", len(m.Indices)/3, len(m.LODs[0].Indices)/3)
}

func TestCitrus(t *testing.T) {
	fruit := marketOrange()
	if len(fruit.LODs) != 1 || !(fruit.LODs[0].Error > 0) || 4*len(fruit.LODs[0].Indices) != len(fruit.Indices) {
		t.Fatal(fruit.Label, "missing reduced mesh")
	}
	for i := 0; i < len(fruit.Vertices); i += fruit.Format.Floats() {
		v := fruit.Vertices[i:]
		n, tangent := vec(v[3:6]), vec(v[8:11])
		if !(mgl32.Abs(n.Len()-1) < 1e-4 && mgl32.Abs(tangent.Len()-1) < 1e-4 && mgl32.Abs(n.Dot(tangent)) < 1e-4) {
			t.Fatal(fruit.Label, "bad tangent frame", n, tangent)
		}
	}
	leafy, err := cargoMesh("orange")
	if err != nil {
		t.Fatal(err)
	}
	d, err := leafy.MeshData()
	if err != nil {
		t.Fatal(err)
	}
	if n := len(d.Indices) / 3; n == 0 || n > 1100 || d.Format != gfx.MeshPosNormalUVTangent {
		t.Fatal("invalid imported orange", n, len(d.LODs))
	}
	t.Log("Meshy orange", len(d.Indices)/3, "triangles", len(d.LODs), "coarser levels")
	maps, err := cargoMaps("orange")
	if err != nil {
		t.Fatal(err)
	}
	for _, tex := range []*gfx.TextureData{&maps.Color, &maps.Normal, &maps.Packed} {
		if tex.Width != 256 || tex.Height != 256 || len(tex.Mips) != 9 {
			t.Fatal("wrong orange mip chain", tex.Label)
		}
	}
	s := harbor{orangeMesh: 1, rind: 3, fishBox: 4, leafyOrange: fitFruit("orange", leafy.Bounds)}
	s.leafyOrange.mesh, s.leafyOrange.material = 2, 5
	s.citrus(shipment{})
	base := s.objects[0]
	if base.Mesh != s.fishBox || mgl32.Abs(base.Transform[13]-.323) > .001 {
		t.Fatal("missing fruit support on bed")
	}
	top := base.Transform[13] + base.Transform[5]*crateHeight
	fruits, leaves := 0, 0
	for i, obj := range s.objects {
		if i == 0 {
			continue
		}
		switch obj.Mesh {
		case s.orangeMesh:
			if obj.Material != s.rind {
				t.Fatal("unexpected citrus material")
			}
			fruits++
			tr := obj.Transform
			if tr[13] < .75 {
				bottom := float32(1)
				for j := 0; j < len(fruit.Vertices); j += fruit.Format.Floats() {
					bottom = min(bottom, tr.Mul4x1(vec(fruit.Vertices[j : j+3]).Vec4(1))[1])
				}
				if mgl32.Abs(top-bottom) > .007 {
					t.Fatal("orange misses slats", top, bottom)
				}
			}
			if tr[12] < -.84 || tr[12] > -.31 || tr[13] < .71 || tr[13] > .86 || mgl32.Abs(tr[14]) > .214 {
				t.Fatal("fruit outside crate", tr.Col(3))
			}
		case s.leafyOrange.mesh:
			fruits++
			leaves++
			if obj.Material != s.leafyOrange.material {
				t.Fatal("missing imported peel and leaf material")
			}
			low, high := float32(10), float32(0)
			for j := range int(leafy.VertexCount) {
				v := obj.Transform.Mul4x1(vec(leafy.Position(j)).Vec4(1))
				low, high = min(low, v[1]), max(high, v[1])
				if v[0] < -.90 || v[0] > -.245 || mgl32.Abs(v[2]) > .275 {
					t.Fatal("leafy orange outside tray", v)
				}
			}
			if low < .72 || high > .94 || high-low < .092 {
				t.Fatal("leafy orange not on exposed layer", low, high)
			}
		default:
			t.Fatal("unexpected cargo", obj.Mesh)
		}
	}
	if fruits != 55 || leaves != 7 {
		t.Fatal("unexpected load", fruits, leaves)
	}
}
