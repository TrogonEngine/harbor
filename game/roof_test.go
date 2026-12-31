package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

// Both rows use the same gable. The slab underside must meet its rising
// edges even though the local façade coordinates run in opposite directions.
func TestShopRoofPitch(t *testing.T) {
	for side, sign := range []float32{-1, 1} {
		h := harbor{cube: 1, gables: 2, ridge: 3, roof: 4}
		at := func(d, y, z float32) vec { return vec{sign * (6 - d), y, z - 13} }
		h.tiledRoof(at(-2, 6, 0), 2, 2.5, cream, true)
		var slopes [2]bool
		for _, obj := range h.objects {
			if obj.Material != h.roof {
				continue
			}
			m := obj.Transform
			dx := m[12] - sign*8
			dir := float32(1)
			if dx < 0 {
				dir = -1
				slopes[0] = true
			} else {
				slopes[1] = true
			}
			for _, x := range []float32{.05, 1, 2} {
				local := (dir*x - dx + m[4]) / m[0]
				y := m[13] + local*m[1] - m[5]
				if mgl32.Abs(local) > 1 || mgl32.Abs(y-(6+(2-x)*roofPitch)) > 1e-5 {
					t.Fatalf("shop side %d roof at %.2f misses gable, y=%v", side, dir*x, y)
				}
			}
		}
		if !slopes[0] || !slopes[1] {
			t.Fatal("missing roof slope", side)
		}
	}
}

// Check the gable itself, including the end of the longer chapel roof.
// Errors here show up as daylight between the plaster and the tiles.
func TestTiledRoofSpans(t *testing.T) {
	for _, span := range []vec{{2, 0, 2.5}, {2.78, 0, 3.8}, {2.395, 0, 2.4}} {
		h := harbor{cube: 1, gables: 2, roof: 3, ridge: 4}
		origin := vec{.66, 6.66, 28.1}
		h.tiledRoof(origin, span[0], span[2], cream, true)
		for _, instance := range h.objects {
			if instance.Material != h.roof {
				continue
			}
			m := instance.Transform
			dir := float32(1)
			if m[12] < origin[0] {
				dir = -1
			}
			for _, edge := range []float32{-1, 1} {
				for _, x := range []float32{0, span[0]} {
					p := origin.Add(vec{dir * x, (span[0] - x) * roofPitch, span[2] * edge})
					local := m.Inv().Mul4x1(p.Vec4(1))
					if !(mgl32.Abs(local[0]) <= 1 && mgl32.Abs(local[1]+1) < .0001 && mgl32.Abs(local[2]) <= 1) {
						t.Fatalf("span %v misses wall at %v, local point %v", span, p, local)
					}
				}
			}
		}
	}
}

func TestEaveBudget(t *testing.T) {
	m := eaveTiles()
	if len(m.Indices)/3 > 1000 || len(m.LODs) != 1 || len(m.LODs[0].Indices)*2 != len(m.Indices) || m.LODs[0].Error <= 0 {
		t.Fatal("tile strip exceeds its near or far triangle budget")
	}
	for _, i := range m.LODs[0].Indices {
		if int(i) >= len(m.Vertices)/m.Format.Floats() {
			t.Fatal("invalid tile index", i)
		}
	}
	for _, near := range []bool{true, false} {
		h := harbor{eave: 21}
		h.tiledRoof(vec{}, 2, 2.5, cream, near)
		n := 0
		for _, o := range h.objects {
			if o.Mesh == h.eave {
				n++
			}
		}
		if near && n != 2 || !near && n != 0 {
			t.Fatal("wrong eave count", near, n)
		}
	}
}
