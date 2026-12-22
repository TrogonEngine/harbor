package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
)

// Fourteen intervals put each of the seven panels on two rows of the
// simulation. The triangular grid fits in a single skinning palette.
const (
	sailDiv   = 14
	sailCount = (sailDiv + 1) * (sailDiv + 2) / 2
)

type sailCut struct {
	width, height float32
	jib           bool
}

var (
	mainCut = sailCut{2.52, 4.91, false}
	jibCut  = sailCut{1.83, 4.94, true}
)

// Each successive row loses one point as it approaches the masthead.
func sailIndex(i, j int) int { return j*(2*sailDiv+3-j)/2 + i }

// x and y are barycentric coordinates measured from the lower inner
// corner. The foot slopes up slightly and the rest of the sail lies flat.
func (cut sailCut) point(x, y float32) vec {
	arc := float32(0)
	if y < 1 {
		arc = (1 - y) * float32(math.Sin(math.Pi*float64(x/(1-y))))
	}
	return vec{cut.width * x, cut.height * (y + .077*x - .026*arc), 0}
}

// Embed a fine render vertex in one triangle of the physical net.
func sailInfluence(x, y float32) gfx.Influence {
	x, y = x*sailDiv, y*sailDiv
	i, j := int(x), int(y)
	x, y = x-float32(i), y-float32(j)
	a := uint16(sailIndex(i, j))
	if i+j >= sailDiv {
		return gfx.Influence{Joints: [4]uint16{a}, Weights: [4]float32{1}}
	}
	b, c := a+1, uint16(sailIndex(i, j+1))
	if i+j < sailDiv-1 && x+y > 1 {
		return gfx.Influence{Joints: [4]uint16{b, c, c + 1}, Weights: [4]float32{1 - y, 1 - x, x + y - 1}}
	}
	return gfx.Influence{Joints: [4]uint16{a, b, c}, Weights: [4]float32{max(0, 1-x-y), x, y}}
}

// Retain the raised seams, hems and UVs on the dense mesh. The palettes
// rotate the tangent basis and the seam relief with the underlying cloth.
func sailcloth(cut sailCut) *gfx.MeshData {
	m := &gfx.MeshData{Label: "canvas mainsail", Format: gfx.MeshPosNormalUVTangentUV1Color}
	if cut.jib {
		m.Label = "canvas jib"
	}
	const n = 32
	type row struct{ v, shade, ridge float32 }
	rows := []row{{0, .53, 0}, {.009, .6, .003}, {.011, 1, 0}}
	for panel := range 7 {
		v := float32(panel+1) / 7
		for i := 5; i > 0; i-- {
			rows = append(rows, row{v - float32(i)/42, 1, 0})
		}
		if panel < 6 {
			rows = append(rows, row{v - .004, 1, 0}, row{v, .62, .004}, row{v + .004, 1, 0})
		}
	}
	rows = append(rows, row{.9998, .72, 0})
	for j, section := range rows {
		v := section.v
		for i := range n + 1 {
			u := float32(i) / n
			x := u * (1 - v)
			p := cut.point(x, v)
			p[2] = section.ridge
			m.Skin = append(m.Skin, sailInfluence(x, v))
			shade := section.shade
			// Dark doubled hems and overlapping corner patches. Tint
			// only the weave so the warm cloth still takes the scene light.
			edge := min(x, 1-v-x) * cut.width
			shade *= .55 + .45*ease(edge/.045)
			corner := min(v*cut.height+edge, (1-v)*cut.height)
			shade *= .81 + .19*ease((corner-.31)/.075)
			shade *= .83 + .17*ease((corner-.145)/.04)
			m.Vertices = append(m.Vertices, p[0], p[1], p[2], 0, 0, 1, x*4, v*8, 1, 0, 0, 1, 0, 0, shade, shade, shade, 1)
			if i*j > 0 {
				k := uint32(j*(n+1) + i)
				a, b, c := k-n-2, k-n-1, k-1
				m.Indices = append(m.Indices, a, b, k, a, k, c)
			}
		}
	}
	return m
}

// The moving hull's rigid transform is applied by the instance. Each
// joint supplies only the change in position and frame relative to it.
func (c *sailCloth) bind(p *gfx.FramePacket, o *gfx.Instance) {
	var joints []mgl32.Mat4
	o.Palette, joints = p.AddPalette(sailCount)
	inv := o.Transform.Inv()
	c.normals()
	for i, rest := range c.rest {
		at := inv.Mul4x1(c.pos[i].Vec4(1)).Vec3()
		n := inv.Mul4x1(c.normal[i].Vec4(0)).Vec3()
		rot := mgl32.QuatBetweenVectors(vec{0, 0, 1}, n).Mat4()
		rot.SetCol(3, at.Sub(rot.Mul4x1(rest.Vec4(0)).Vec3()).Vec4(1))
		joints[i] = rot
	}
}

type rig struct{ main, jib sailCloth }

func (s *harbor) trim(p *gfx.FramePacket, base, boat int) {
	b := s.boats[boat]
	for i := base + b.first; i < base+b.end; i++ {
		o := &p.Instances[i]
		var cloth *sailCloth
		var cut sailCut
		switch o.Mesh {
		case s.pennant:
			flyPennant(p, o)
			continue
		case s.sail:
			cloth, cut = &s.rigs[boat].main, mainCut
		case s.jib:
			cloth, cut = &s.rigs[boat].jib, jibCut
		default:
			continue
		}
		cloth.advance(cut, o.Transform, p.Environment.Wind)
		cloth.bind(p, o)
	}
}
