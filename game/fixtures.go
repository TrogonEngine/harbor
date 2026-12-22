package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
)

const (
	awningDepth = 1.08
	stripeWidth = .264
	awningHalf  = 17 * stripeWidth / 2
)

// Project the edges of a 4x4 grid on each face onto the rounded
// corners of an inset box. Adjacent faces share positions and normals.
func roundedBlock(m *gfx.MeshData, center, half vec, radius float32) {
	inner := half.Sub(white.Mul(radius))
	// A square corner lies (sqrt(3)-1) radii beyond the bevel. Keep
	// separate vertices for the flat face normals at the coarser level.
	lod := farLevel(m)
	lod.Error = max(lod.Error, (float32(math.Sqrt(3))-1)*radius)
	for axis := range 3 {
		u, v := (axis+1)%3, (axis+2)%3
		for _, side := range []float32{-1, 1} {
			var dir vec
			dir[u] = side
			var normal vec
			normal[axis] = side
			k := uint32(len(m.Vertices) / m.Format.Floats())
			for _, y := range []float32{-half[v], half[v]} {
				for _, x := range []float32{-half[u], half[u]} {
					p := center
					p[axis] += side * half[axis]
					p[u] += side * x
					p[v] += y
					m.Vertices = append(m.Vertices, p[0], p[1], p[2], normal[0], normal[1], normal[2], x, y, dir[0], dir[1], dir[2], 1)
				}
			}
			lod.Indices = append(lod.Indices, k, k+1, k+3, k, k+3, k+2)
			for j, y := range [...]float32{-half[v], -inner[v], inner[v], half[v]} {
				for i, x := range [...]float32{-half[u], -inner[u], inner[u], half[u]} {
					var p, q vec
					p[axis], p[u], p[v] = side*half[axis], side*x, y
					for a := range 3 {
						q[a] = max(-inner[a], min(inner[a], p[a]))
					}
					n := p.Sub(q).Normalize()
					t := dir.Sub(n.Mul(dir.Dot(n))).Normalize()
					p = center.Add(q).Add(n.Mul(radius))
					k := uint32(len(m.Vertices) / m.Format.Floats())
					m.Vertices = append(m.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], x, y, t[0], t[1], t[2], 1)
					if i > 0 && j > 0 {
						m.Indices = append(m.Indices, k-5, k-4, k, k-5, k, k-1)
					}
				}
			}
		}
	}
}

func kerbStone() *gfx.MeshData {
	m := &gfx.MeshData{Label: "worn kerb", Format: gfx.MeshPosNormalUVTangent}
	roundedBlock(m, vec{}, vec{.116, .057, .37}, .013)
	return m
}

func stormGrate() *gfx.MeshData {
	m := &gfx.MeshData{Label: "cast drain cover", Format: gfx.MeshPosNormalUVTangent}
	for _, side := range []float32{-1, 1} {
		roundedBlock(m, vec{side * .098, .009, 0}, vec{.011, .009, .224}, .004)
		roundedBlock(m, vec{0, .009, side * .212}, vec{.09, .009, .012}, .004)
	}
	roundedBlock(m, vec{0, .006, 0}, vec{.008, .006, .208}, .003)
	for i := -4; i <= 4; i++ {
		roundedBlock(m, vec{0, .009, .043 * float32(i)}, vec{.092, .008, .009}, .003)
	}
	return m
}

func shutterSlats() *gfx.MeshData {
	m := &gfx.MeshData{Label: "painted louvres", Format: gfx.MeshPosNormalUVTangent}
	// The back edge of each slat is buried in the frame. Sweep just
	// the rounded leading lip, the sloped face and the exposed ends.
	type sample struct {
		y, z float32
		n    vec
	}
	profile := [...]sample{
		{-.059, -.004, vec{0, -1, 0}},
		{-.059, .039, vec{0, -1, .38}.Normalize()},
		{-.053, .046, vec{0, -.21, 1}.Normalize()},
		{-.044, .046, vec{0, .45, 1}.Normalize()},
		{.058, -.004, vec{0, .49, 1}.Normalize()},
	}
	for i := range 12 {
		y := -.77 + .14*float32(i)
		start := uint32(len(m.Vertices) / m.Format.Floats())
		for j, q := range profile {
			for _, x := range []float32{-.18, .18} {
				m.Vertices = append(m.Vertices, x, y+q.y, q.z, 0, q.n[1], q.n[2], x, q.y, 1, 0, 0, 1)
			}
			if j > 0 {
				k := start + 2*uint32(j)
				m.Indices = append(m.Indices, k-2, k-1, k, k, k-1, k+1)
			}
		}
		for _, side := range []float32{-1, 1} {
			k := uint32(len(m.Vertices) / m.Format.Floats())
			for j, q := range profile {
				m.Vertices = append(m.Vertices, side*.18, y+q.y, q.z, side, 0, 0, q.y, q.z, 0, 1, 0, side)
				if j >= 2 {
					a, b := k+uint32(j)-1, k+uint32(j)
					if side > 0 {
						a, b = b, a
					}
					m.Indices = append(m.Indices, k, a, b)
				}
			}
		}
	}
	return m
}

// d runs from the roller back to the wall. Rain uses the same sag as
// the canvas, including at the midpoint between the support stays.
func awningHeight(d float32) float32 {
	u := d / awningDepth
	return 2.565 + .334*d - .128*u*(1-u)
}

// Batch alternate stripes together. Keep UVs in cloth space through
// the turn at the roller so the weave follows the scalloped valance.
func awningCanvas(parity int) *gfx.MeshData {
	m := &gfx.MeshData{Label: "market awning", Format: gfx.MeshPosNormalUVTangentUV1Color}
	const steps, spans = 8, 4
	for stripe := parity; stripe < 17; stripe += 2 {
		for j := range spans + 5 {
			for i := range steps + 1 {
				u := float32(i) / steps
				z := (float32(stripe)+u)*stripeWidth - awningHalf
				x := min(float32(j)/spans, 1) * awningDepth
				y := awningHeight(awningDepth - x)
				n := vec{.334 - .128*(2*x/awningDepth-1)/awningDepth, 1, 0}.Normalize()
				v := x * 1.06
				shade := float32(1)
				if j == spans {
					n = vec{1, 1, 0}.Normalize()
				} else if j > spans {
					scallop := 4 * u * (1 - u)
					drop := .146 + .067*scallop
					offset := [...]float32{.019, drop - .018, drop - .012, drop}[j-spans-1]
					shade = [...]float32{.86, 1, .58, .76}[j-spans-1]
					x += .009 + .012*scallop*offset/drop
					y -= offset
					v += offset
					n = vec{1, .063, .18 * (2*u - 1) * offset / drop}.Normalize()
				}
				t := vec{-n[2], 0, n[0]}.Normalize()
				m.Vertices = append(m.Vertices, x, y, z, n[0], n[1], n[2], z*2, v*2, t[0], t[1], t[2], 1, 0, 0, shade, shade, shade, 1)
				if i > 0 && j > 0 {
					k := uint32(len(m.Vertices)/gfx.MeshExtraVertexFloats - 1)
					m.Indices = append(m.Indices, k-steps-2, k-steps-1, k, k-steps-2, k, k-1)
				}
			}
		}
	}
	return m
}

// Six brass ribs meet a retaining ring under the opal glass. Leave the
// centre open so the source can illuminate the threshold.
func lanternGuard() *gfx.MeshData {
	m := turned("lantern cage", 24, ring{.058, -.106}, ring{.077, -.091}, ring{.079, -.081}, ring{.068, -.079})
	for j := range 6 {
		sn, cs := math.Sincos(math.Pi * float64(j) / 3)
		r := vec{float32(cs), 0, float32(sn)}
		appendTube(m, 8, .005, func(u float32) (vec, vec, vec) {
			p := r.Mul(.073 + .054*u - .028*u*u).Add(vec{0, .19*u - .085, 0})
			t := r.Mul(.054 - .056*u).Add(vec{0, .19, 0}).Normalize()
			return p, t, vec{-r[2], 0, r[0]}
		})
	}
	return m
}

func (s *harbor) doorLantern(at facade, sign float32, stop bool) {
	const u = -.82
	p := at(.394, 2.015, u)
	pin := p.Add(vec{0, .186, 0})
	s.box(s.bronze, timber, at(.053, 2.132, u), vec{.03, .167, .073})
	s.rod(at(.067, 2.201, u), pin, .018, s.brass, iron)
	s.rod(at(.067, 2.027, u), at(.229, 2.201, u), .011, s.brass, iron)
	s.add(s.hood, s.bronze, timber, p, white, mgl32.Ident4())
	s.add(s.guard, s.cageMetal, white, p, white, mgl32.Ident4())
	s.add(s.diffuser, s.opal, white, p, white, mgl32.Ident4())
	// Direct the strongest light down the door. Only the three stops
	// need the longer throw to cast shadows across nearby merchandise.
	l := gfx.Light{Type: gfx.LightSpot, Position: p, Direction: vec{.327 * sign, -1, -.66}.Normalize(),
		Color: vec{1, .505, .215}, Intensity: 1.03, Radius: .108, Range: 2.46, Inner: .65, Outer: 1.29, Shadows: stop}
	if stop {
		l.Intensity, l.Range = 1.37, 3.07
	}
	s.lights = append(s.lights, l)
}

// The bentwood back continues into both rear legs. A second, thinner
// loop meets the seat, with a circular stretcher between all four feet.
func bentwood() *gfx.MeshData {
	m := turned("bentwood chair", 40, ring{.205, .414}, ring{.218, .424}, ring{.222, .451}, ring{.218, .462}, ring{.19, .467}, ring{.185, .457}, ring{.185, .422})
	for _, k := range []float32{-1, 1} {
		appendTube(m, 10, .019, func(u float32) (vec, vec, vec) {
			p := vec{k * (.17 - .021*u), .659 * u, .204 - .152*u + .118*u*u}
			t := vec{-.021 * k, .659, -.152 + .236*u}.Normalize()
			return p, t, t.Cross(vec{0, 0, 1}).Normalize()
		})
		appendTube(m, 4, .019, func(u float32) (vec, vec, vec) {
			p := vec{k * (.159 - .019*u), .433 * u, -.171 + .033*u}
			t := vec{-.019 * k, .433, .033}.Normalize()
			return p, t, t.Cross(vec{0, 0, 1}).Normalize()
		})
	}
	for i := range 2 {
		x, y, h, z, r := float32(.149), float32(.659), float32(.258), float32(.17), float32(.019)
		if i == 1 {
			x, y, h, z, r = .106, .45, .331, .152, .013
		}
		appendTube(m, 32, r, func(u float32) (vec, vec, vec) {
			sn, cs := math.Sincos(float64(u) * math.Pi)
			s, c := float32(sn), float32(cs)
			p := vec{x * c, y + h*s, z + .056*s}
			t := vec{-x * s, h * c, .056 * c}.Normalize()
			return p, t, t.Cross(vec{0, 0, 1}).Normalize()
		})
	}
	appendTube(m, 36, .012, func(u float32) (vec, vec, vec) {
		sn, cs := math.Sincos(float64(u) * 2 * math.Pi)
		r := vec{float32(cs), 0, float32(sn)}
		return r.Mul(.216).Add(vec{0, .233, 0}), vec{-r[2], 0, r[0]}, r
	})
	return m
}
