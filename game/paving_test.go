package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render/lighting/environment"
)

func TestPromenadePaving(t *testing.T) {
	h := harbor{walkway: [3]gfx.MeshID{1, 2, 3}, limestone: 1}
	for i := range h.walkway {
		m, err := mosaicWalk(i)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.LODs) != 1 || len(m.LODs[0].Indices)*5 != len(m.Indices) {
			t.Fatal("missing simplified stones", i)
		}
		// The far mesh retains the full footprint. Check its surface
		// stays within two millimetres of the walking plane.
		for _, index := range m.LODs[0].Indices {
			k := int(index) * m.Format.Floats()
			p := vec(m.Vertices[k : k+3])
			if p[0] < 0 || p[0] > walkWidth || mgl32.Abs(p[2]) > waveLength/2 || mgl32.Abs(p[1]+mortarY-.103) > .0022 {
				t.Fatal("stone crosses the pavement boundary", i, p)
			}
		}
	}
	for side, sign := range []float32{-1, 1} {
		h.objects = nil
		h.paveWalk(side, sign)
		count := 0
		edge := walkStart
		flights := 0
		for _, o := range h.objects {
			if o.Material != h.limestone {
				continue
			}
			if flights < len(streetFlights) && mgl32.Abs(edge-streetFlights[flights].start) < .0001 {
				edge = streetFlights[flights].end
				flights++
			}
			if mgl32.Abs(o.Transform[13]-mortarY-4*walkRise*float32(flights)) > .00001 {
				t.Fatal("pavers on wrong landing", count)
			}
			for _, x := range []float32{0, walkWidth} {
				a := o.Transform.Mul4x1(vec{x, 0, -sign * waveLength / 2}.Vec4(1))
				if mgl32.Abs(a[0]-sign*(curbX+.116+x)) > 1e-5 || mgl32.Abs(a[2]-edge) > 1e-5 {
					t.Fatal("gap at section boundary", side, count, a)
				}
			}
			edge = o.Transform.Mul4x1(vec{0, 0, sign * waveLength / 2}.Vec4(1))[2]
			count++
		}
		if flights != len(streetFlights) || mgl32.Abs(edge-walkEnd) > .0001 || count != 11 {
			t.Fatal("incomplete pavement", side, count)
		}
	}
}

func TestPalmBedLighting(t *testing.T) {
	for _, sign := range []float32{-1, 1} {
		h := harbor{jade: 1, lens: 2}
		h.streetPalm(sign, 0, 7, .8)
		var lens vec
		var emitters int
		for _, o := range h.objects {
			if o.Material == h.jade {
				if o.Mesh != h.lens {
					t.Fatal("only the uplight lens should glow")
				}
				emitters++
				lens = o.Transform.Col(3).Vec3()
			}
		}
		var spot, fill int
		for _, l := range h.lights {
			switch l.Type {
			case gfx.LightSpot:
				spot++
				if l.Position != lens || l.Direction[1] <= 0 || !l.Shadows || l.Intensity <= 0 {
					t.Fatal("uplight missed its lens", l)
				}
			case gfx.LightPoint:
				fill++
			default:
				t.Fatal("unexpected planter light", l)
			}
		}
		if emitters != 1 || spot != 1 || fill != 1 {
			t.Fatal("incomplete palm lighting")
		}
		for _, hour := range []float64{0, 12, 17.25} {
			d := environment.At(hour)
			p := gfx.FramePacket{Lights: append([]gfx.Light(nil), h.lights...), Instances: append([]gfx.Instance(nil), h.objects...)}
			h.switchLights(&p, 0, 0, d)
			for j, l := range p.Lights {
				if l.Intensity != h.lights[j].Intensity*d.Lamps {
					t.Fatal("incorrect lamp level", hour, j)
				}
			}
			for _, obj := range p.Instances {
				if obj.Material == h.jade && obj.Color[0] != d.Lamps {
					t.Fatal("lamp and emission disagree", hour)
				}
			}
		}
	}
}
