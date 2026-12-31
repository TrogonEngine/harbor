package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
)

// Metres from the street centreline. The outer passage fits between
// the round beds and the furniture immediately outside the shops.
const (
	startZ     = 10.95
	walkHalf   = 4.33
	setback    = 2.35
	curbX      = 2.7
	palmX      = 3.39
	bedRadius  = .535
	walkRadius = .226
	clearance  = bedRadius + walkRadius
)

var palmRows = [...]float32{6.1, .16, -5.22, -10.47, -15.94}

func pavementHeight(x, z float32) float32 {
	if z >= stairZ-tread/2 {
		// Follow the tread centres with a continuous camera path.
		return min(terraceY, (z-stairZ+tread/2)*(rise/tread))
	}
	return .103 * ease((mgl32.Abs(x)-curbX+.24)/.28) * ease((z+17.57)/.33) * ease((walkEnd+.15-z)/.3)
}

// Slide along the curved rim rather than blocking the entire sidewalk.
func (s *harbor) move(dx, dz float32) {
	x := max(-walkHalf, min(walkHalf, s.x+dx))
	z := max(float32(-17.78), min(terraceEnd, s.z+dz))
	// Slide along the planters until the player is inside the stair
	// opening. Once on the flight keep them between its two cheeks.
	if s.z > approachZ && z > approachZ {
		x = max(-stairClearance, min(stairClearance, x))
	} else if mgl32.Abs(x) > stairClearance {
		z = min(z, approachZ)
	}
	// The clearance around a load can overlap a palm bed or a second
	// load. Resolve adjoining contacts together when walking the quay.
	if z < cargoStart && len(s.cargo) != 0 {
		for range 8 {
			x, z = s.slidePalms(x, z)
			nx, nz := s.slideCargo(x, z)
			if mgl32.Abs(nx-x)+mgl32.Abs(nz-z) < 1e-5 {
				break
			}
			x, z = nx, nz
		}
	} else {
		x, z = s.slidePalms(x, z)
	}
	if s.scooter.body.mesh != 0 && mgl32.Abs(z-scooterZ) < 1.3 {
		x, z = s.scooter.body.slide(x, z)
	}
	if s.gelato.body.mesh != 0 && mgl32.Abs(z-cartZ) < 1.37 {
		x, z = s.gelato.body.slide(x, z)
	}
	s.x, s.z = s.slideBike(x, z)
}

func (s *harbor) slidePalms(x, z float32) (float32, float32) {
	if s.stage != nil || mgl32.Abs(x) > palmX-clearance {
		for i := range 2 * len(palmRows) {
			p := s.palmBase(i)
			cx, cz := p[0], p[2]
			v := mgl32.Vec2{x - cx, z - cz}
			if v.LenSqr() >= clearance*clearance {
				continue
			}
			if v.LenSqr() < 1e-8 {
				v = mgl32.Vec2{1, 0}
				if cx > 0 {
					v[0] = -1
				}
			}
			v = v.Normalize().Mul(clearance)
			x, z = cx+v[0], cz+v[1]
		}
	}
	return x, z
}

// Model the ridges left by shed fronds on a seven-metre trunk. Only
// the local bark and root flare vary around the vertical centreline.
func palmTrunk() *gfx.MeshData {
	profile := []ring{{.21, 0}, {.207, .109}, {.173, .18}, {.155, .31}}
	for y := .4; y < 6.95; y += .208 + .036*math.Sin(11*y) {
		r := float32(.146 - .005*y + .003*math.Cos(2*y))
		h := float32(y)
		profile = append(profile, ring{r, h - .048}, ring{r + .006, h - .017}, ring{r - .003, h}, ring{r, h + .028})
	}
	profile = append(profile, ring{.117, 7})
	return revolved("palm trunk", 24, len(profile), func(i int, angle float64) ring {
		q := profile[i]
		y := float64(q.height)
		q.radius += float32((.002+.018*math.Exp(-6*y))*math.Cos(6*angle+y) + .002*math.Sin(4*angle-y))
		if i > 0 && i < len(profile)-1 {
			q.height += float32(.013*math.Sin(2*angle+y*4) + .005*math.Sin(5*angle-y*2))
		}
		return q
	})
}

// Twelve jointed stones with a shallow bevel where they meet the paving.
func treeSurround() *gfx.MeshData {
	profile := []ring{{.525, -.01}, {.525, .003}, {.533, .014}, {bedRadius, .026},
		{bedRadius, .124}, {.532, .135}, {.518, .15}, {.509, .158},
		{.459, .158}, {.446, .145}, {.446, .064}, {.43, .058}}
	const steps = 288
	m := revolved("tree surround", steps, len(profile), func(i int, angle float64) ring {
		q := profile[i]
		cut := float32(max(0, 1-math.Abs(math.Remainder(angle, math.Pi/6))/.025))
		q.height -= .012 * cut
		q.radius += (.49 - q.radius) * .29 * cut
		return q
	})
	// Give each cap its own mineral tint and darken the recessed joints.
	// Map the scan in metres along the profile, including the horizontal lip.
	vertices := m.Vertices
	m.Format = gfx.MeshPosNormalUVTangentUV1Color
	m.Vertices = make([]float32, 0, (steps+1)*len(profile)*m.Format.Floats())
	var distance float32
	for i, q := range profile {
		if i > 0 {
			last := profile[i-1]
			distance += mgl32.Vec2{q.radius - last.radius, q.height - last.height}.Len()
		}
		for j := 0; j <= steps; j++ {
			v := vertices[:gfx.MeshFullVertexFloats]
			v[6], v[7] = float32(j)*3/steps, -distance
			c := vec{.69, .64, .54}.Mul(.91 + .14*coastNoise(float32(j%steps/(steps/12)), 2))
			// Damp stone at the foot of the surround.
			c = c.Mul(.68 + .32*ease(q.height/.065))
			if j%(steps/12) == 0 {
				c = c.Mul(.27)
			}
			m.Vertices = append(m.Vertices, v...)
			m.Vertices = append(m.Vertices, 0, 0, c[0], c[1], c[2], 1)
			vertices = vertices[gfx.MeshFullVertexFloats:]
		}
	}
	// Keep the vertices on both sides of each joint. Across the smooth
	// part of the cap a 7.5 degree chord misses the arc by under 2 mm.
	const stride = steps + 1
	lod := farLevel(m)
	lod.Error = .003
	knots := [...]int{0, 1, 6, 12, 18, 23, 24}
	for row := 1; row < len(profile); row++ {
		for j := 0; j < steps; j += steps / 12 {
			for k, offset := range knots[:len(knots)-1] {
				a := uint32((row-1)*stride + j + offset)
				b := a + uint32(knots[k+1]-offset)
				lod.Indices = append(lod.Indices, a, a+stride, b, b, a+stride, b+stride)
			}
		}
	}
	return m
}

func (s *harbor) streetPalm(sign, z, height, yaw float32) {
	s.streetPalmAt(sign, vec{sign * palmX, .103, z}, height, yaw)
}
func (s *harbor) streetPalmAt(sign float32, base vec, height, yaw float32) {
	id := mgl32.Ident4()
	s.add(s.rim, s.limestone, white, base, white, id)
	s.add(s.bed, s.paint, white, base, white, mgl32.HomogRotate3DY(yaw))
	s.add(s.litter, s.petals, white, base, white, mgl32.HomogRotate3DY(sign*.23+float32(math.Sin(float64(yaw)))*.14))
	// Leave an open sector for the lamp on the street side.
	for i := range 5 {
		a := 2.1 + .96*float64(i)
		sn, cs := math.Sincos(a)
		p := base.Add(vec{-.324 * sign * float32(cs), .085, .324 * float32(sn)})
		k := .249 + .05*float32(math.Sin(a*4+float64(yaw)))
		first := len(s.objects)
		rot := mgl32.HomogRotate3DY(yaw + float32(a))
		s.add(s.fern, s.leaf, white, p, white.Mul(k), rot)
		s.add(s.fern, s.leaf, vec{.86, .93, .77}, p, vec{.88, 1.1, .88}.Mul(k), rot.Mul4(mgl32.HomogRotate3DY(3.06)))
		s.registerPlant(first, .58+k, .98)
	}
	source := base.Add(vec{-.239 * sign, .106, .261})
	s.add(s.bezel, s.bronze, cream, source, white, id)
	lens := source.Add(vec{0, .025, 0})
	s.add(s.lens, s.jade, white, lens, white, id)
	for i := range 4 {
		sn, cs := math.Sincos(math.Pi/4 + float64(i)*math.Pi/2)
		p := source.Add(vec{.072 * float32(cs), .022, .072 * float32(sn)})
		s.ball(s.zinc, timber, p, vec{.005, .002, .005})
	}
	green := vec{.145, 1, .277}
	s.lights = append(s.lights,
		gfx.Light{Type: gfx.LightSpot, Position: lens, Color: green, Intensity: 1.73, Range: 5.85, Radius: .052,
			Direction: vec{.16 * sign, 1, -.154}.Normalize(), Inner: .19, Outer: .79, Shadows: true},
		// Short local bounce from the lower trunk onto the planted bed.
		gfx.Light{Position: base.Add(vec{-.073 * sign, .33, .086}), Color: vec{.34, 1, .365}, Intensity: .036, Range: .79, Radius: .29})
	top := base.Add(vec{0, height, 0})
	rot := mgl32.HomogRotate3DY(yaw)
	width := .97 + .055*(height-6.32)
	s.add(s.trunk, s.bark, white, base, vec{width, height / 7, width}, rot)
	s.add(s.crown, s.leaf, vec{.182, .327, .083}, top, vec{2.68, 2.87, 2.68}.Mul(width), rot)
}
