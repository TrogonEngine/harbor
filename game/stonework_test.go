package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestRiserLayout(t *testing.T) {
	m := stairRisers()
	stride := m.Format.Floats()
	if len(m.LODs) != 1 || len(m.LODs[0].Indices) != steps*tilesAcross*6 {
		t.Fatal("every tile must survive the transition to the flat LOD")
	}
	vertex := func(i uint32) []float32 { return m.Vertices[int(i)*stride:][:stride] }
	for step := range steps {
		for x := range tilesAcross {
			q := m.LODs[0].Indices[(step*tilesAcross+x)*6:]
			a, b := vertex(q[0]), vertex(q[2])
			base := float32(step) * rise
			if step > 0 {
				base += treadTop
			}
			wantTop := float32(step+1)*rise + treadTop - stoneThickness
			if mgl32.Abs(a[1]-wantTop) > .00001 || mgl32.Abs(b[1]-base) > .00001 || mgl32.Abs(a[0]-(float32(x)*tileWidth-stairHalf)) > .00001 || mgl32.Abs(b[0]-a[0]-tileWidth) > .00001 {
				t.Fatal("open joint or cropped tile", step, x)
			}
			band := float32(borderPattern(step, x)) / 4
			if a[7] <= band || b[7] >= band+.25 || b[7]-a[7] < .245 || b[6]-a[6] < .495 {
				t.Fatal("UVs do not cover exactly one ceramic design", step, x)
			}
		}
	}
	for _, indices := range [][]uint32{m.Indices, m.LODs[0].Indices} {
		for i := 0; i < len(indices); i += 3 {
			a, b, c := vec(vertex(indices[i])[:3]), vec(vertex(indices[i+1])[:3]), vec(vertex(indices[i+2])[:3])
			if b.Sub(a).Cross(c.Sub(a))[2] >= 0 {
				t.Fatal("inverted face", i)
			}
		}
	}
}

func TestDressedStoneAndGlaze(t *testing.T) {
	s := harbor{dressed: 1, border: 2, limestone: 3, tile: 4}
	s.stairway()
	if s.objects[0].Material != s.dressed || s.objects[1].Material != s.border {
		t.Fatal("stairs reused the cliff or shop material")
	}
	check := func(m gfx.TextureData, side uint32) {
		t.Helper()
		if m.Width != side || m.Height != side || len(m.Mips) == 0 || len(m.Mips[len(m.Mips)-1]) != 4 {
			t.Fatalf("incorrect map or missing mips %s", m.Label)
		}
	}
	for _, name := range []string{"plastered_wall_03", "scuffed_cement"} {
		set, err := masonryScan(name)
		if err != nil {
			t.Fatal(err)
		}
		check(set.Color, 2048)
		check(set.Normal, 2048)
		check(set.Packed, 512)
	}
	glaze, err := ceramicBorder()
	if err != nil {
		t.Fatal(err)
	}
	check(glaze.Color, borderSize)
	check(glaze.Normal, borderSize)
	check(glaze.Packed, borderSize)
}

func TestPierClearance(t *testing.T) {
	m := wallCoping()
	var high float32
	for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
		v := m.Vertices[i:]
		high = max(high, v[1])
		if mgl32.Abs(v[0]) < stairClearance+walkRadius {
			t.Fatal("coping intersects the walking path")
		}
	}
	if mgl32.Abs(high-2.16) > .0001 {
		t.Fatal("pier cap does not meet the lantern", high)
	}
}
