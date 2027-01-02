package game

import (
	"math"
	"sync"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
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

// Diagonal puckers spread from the two bottom reinforcements. Their
// amplitude vanishes along the three edges, leaving the boltrope fixed.
// These small folds ride on the physical net's much larger deflections.
func (cut sailCut) gather(x, y float32) float32 {
	a, b, h := cut.width*x, cut.width*(1-y-x), cut.height*y
	mask := ease(a/.12) * ease(b/.13) * ease(h/.14)
	radial := func(across, up float32) float64 {
		f := float64(up + .32)
		phase := float64(across) / (f + .4)
		return math.Exp(-.88*f-.56*float64(across)) * (math.Sin(22*phase+1.7*f) + .46*math.Sin(33*phase-1.3*f))
	}
	return mask * float32(.008*radial(a, h)-.009*radial(b, h))
}

// Retain the raised seams, hems and UVs on the dense mesh. The palettes
// rotate the tangent basis and the seam relief with the underlying cloth.
func sailcloth(cut sailCut) *gfx.MeshData {
	m := &gfx.MeshData{Label: "canvas mainsail", Format: gfx.MeshPosNormalUVTangentUV1Color}
	if cut.jib {
		m.Label = "canvas jib"
	}
	const n = 48
	type row struct{ v, shade, ridge float32 }
	rows := []row{{0, .53, 0}, {.009, .6, .003}, {.011, 1, 0}}
	for panel := range 7 {
		v := float32(panel+1) / 7
		for i := 9; i > 0; i-- {
			rows = append(rows, row{v - float32(i)/70, 1, 0})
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
			p[2] = section.ridge + cut.gather(x, v)
			// Derive the frame in cloth coordinates so the changing
			// spacing near the masthead cannot amplify the folds.
			const step = .001
			dx := (cut.gather(x+step, v) - cut.gather(x-step, v)) / (2 * step * cut.width)
			dy := (cut.gather(x, v+step) - cut.gather(x, v-step)) / (2 * step * cut.height)
			prev, next := rows[max(0, j-1)], rows[min(j+1, len(rows)-1)]
			dy += (next.ridge - prev.ridge) / ((next.v - prev.v) * cut.height)
			tangent := vec{1, 0, dx}.Normalize()
			normal := vec{-dx, -dy, 1}.Normalize()
			m.Skin = append(m.Skin, sailInfluence(x, v))
			shade := section.shade
			// Dark doubled hems and overlapping corner patches. Tint
			// only the weave so the warm cloth still takes the scene light.
			edge := min(x, 1-v-x) * cut.width
			shade *= .55 + .45*ease(edge/.045)
			corner := min(v*cut.height+edge, (1-v)*cut.height)
			shade *= .81 + .19*ease((corner-.31)/.075)
			shade *= .83 + .17*ease((corner-.145)/.04)
			// Cloth from alternating bolts weathers at different rates.
			panel := int(v * 7)
			fade := .87 + .034*float32((panel*3+1)%5) + .073*coastNoise(x*8, v*12)
			stain := 1 - ease(min(edge+.14, v*cut.height)/.41)
			shade *= fade * (1 - .14*stain)
			m.Vertices = append(m.Vertices, p[0], p[1], p[2], normal[0], normal[1], normal[2], x*4, v*8, tangent[0], tangent[1], tangent[2], 1, 0, 0, shade, shade*(1-.055*stain), shade*(1-.2*stain), 1)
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

// Each boat carries one mainsail and at most one jib. Their solvers own
// separate state. Keep the solver steps in order within a sail, then bind
// the palettes in scene order on the frame thread.
func (s *harbor) trim(p *gfx.FramePacket, base int, boats ...int) {
	type job struct {
		cloth    *sailCloth
		cut      sailCut
		instance *gfx.Instance
	}
	var storage [3 * len(s.rigs)]job
	jobs := storage[:0]
	for _, boat := range boats {
		b := s.boats[boat]
		for i := base + b.first; i < base+b.end; i++ {
			o := &p.Instances[i]
			switch o.Mesh {
			case s.pennant:
				jobs = append(jobs, job{instance: o})
			case s.sail:
				jobs = append(jobs, job{&s.rigs[boat].main, mainCut, o})
			case s.jib:
				jobs = append(jobs, job{&s.rigs[boat].jib, jibCut, o})
			}
		}
	}
	wind := p.Environment.Wind
	var group sync.WaitGroup
	var local job
	for _, j := range jobs {
		if j.cloth == nil {
			continue
		}
		if local.cloth == nil {
			local = j
			continue
		}
		group.Go(func() { j.cloth.advance(j.cut, j.instance.Transform, wind) })
	}
	if local.cloth != nil {
		local.cloth.advance(local.cut, local.instance.Transform, wind)
	}
	group.Wait()
	for _, j := range jobs {
		if j.cloth == nil {
			flyPennant(p, j.instance)
		} else {
			j.cloth.bind(p, j.instance)
		}
	}
}
