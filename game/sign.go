package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// The bracket projects along local +X from the wall. Both paint panels
// keep their own upright texture coordinates, facing along world ±Z.
const (
	boardReach  = 1.04
	boardFace   = .046
	boardRail   = .823
	shadeOffset = .566
	shadeLift   = .616
	shadeTilt   = .664
)

func boardFrame() *gfx.MeshData {
	m := detailMesh{&gfx.MeshData{Label: "oak shop sign", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	m.block(timber, vec{}, vec{.508, .507, .041}, .008)
	for _, side := range []float32{-1, 1} {
		m.block(white, vec{0, side * .532, 0}, vec{.558, .032, .065}, .009)
		m.block(vec{.87, .79, .68}, vec{side * .528, 0, 0}, vec{.028, .503, .064}, .009)
	}
	return m.MeshData
}

func boardBulb(side float32) (vec, mgl32.Mat4) {
	return vec{0, shadeLift, shadeOffset * side}, mgl32.HomogRotate3DX(side * shadeTilt)
}

func boardBracket() *gfx.MeshData {
	m := detailMesh{&gfx.MeshData{Label: "wrought iron shop bracket", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	dark := vec{.19, .17, .145}
	// Take the load on the masonry belt below the upper windows.
	// The upright stands clear of the sill's 293 mm projection.
	m.block(dark, vec{-.87, .328, 0}, vec{.028, .14, .115}, .008)
	m.block(dark, vec{-.755, .325, 0}, vec{.107, .03, .035}, .007)
	m.block(dark, vec{-.691, .783, 0}, vec{.026, .506, .027}, .007)
	m.block(dark, vec{-.018, boardRail, 0}, vec{.677, .022, .024}, .006)
	m.rod(dark, .014, vec{-.855, .423, 0}, vec{-.691, .588, 0})
	var scroll []vec
	for i := range 39 {
		a := float64(i) / 38
		s, c := math.Sincos(2 * math.Pi * (.735 + 1.065*a))
		r := float32(.196 - .164*a)
		scroll = append(scroll, vec{-.462 + r*float32(c), 1.046 + r*float32(s), 0})
	}
	m.sweep(dark, .015, 8, false, scroll...)
	m.rod(dark, .017, vec{-.691, 1.233, 0}, vec{-.531, 1.241, 0}, vec{-.405, 1.21, 0}, vec{-.296, 1.145, 0}, vec{-.194, 1.034, 0}, vec{-.121, .915, 0}, vec{-.052, boardRail, 0})
	m.rod(dark, .014, vec{-.691, .652, 0}, vec{-.524, boardRail, 0})
	for _, side := range []float32{-1, 1} {
		// Rigid straps with forged eyes. The artwork never receives wind.
		x := side * .36
		m.block(dark, vec{x, .669, 0}, vec{.019, .126, .014}, .005)
		m.hoop(dark, vec{x, .748, 0}, .056, .01, 20, 8)
		m.block(dark, vec{x, boardRail, 0}, vec{.032, .034, .034}, .006)
		// Mirror the shepherd's crook over the board. Tangency at the socket
		// follows the same axis as the reflector and its light cone.
		p, rotation := boardBulb(side)
		axis := rotation.Col(1).Vec3()
		start := vec{0, boardRail, 0}
		a := start.Add(vec{0, .266, side * .169})
		end := p.Add(axis.Mul(.146))
		b := end.Add(axis.Mul(.283))
		arm := make([]vec, 21)
		for i := range arm {
			t := float32(i) / 20
			v := 1 - t
			arm[i] = start.Mul(v * v * v).Add(a.Mul(3 * v * v * t)).Add(b.Mul(3 * v * t * t)).Add(end.Mul(t * t * t))
		}
		m.rod(dark, .016, arm...)
	}
	return m.MeshData
}

func boardFittings() *gfx.MeshData {
	m := detailMesh{&gfx.MeshData{Label: "brass corner plates and finial", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	m.dome(white, vec{-.691, 1.292, 0}, vec{.042, .036, .042})
	for _, y := range []float32{.24, .415} {
		for _, z := range []float32{-.076, .076} {
			m.dome(white, vec{-.84, y, z}, vec{.009, .014, .014})
		}
	}
	m.dome(white, vec{.692, boardRail, 0}, vec{.052, .052, .052})
	m.rod(white, .034, vec{.598, boardRail, 0}, vec{.655, boardRail, 0})
	for _, k := range []float32{-1, 1} {
		m.block(white, vec{0, .568 * k, 0}, vec{.57, .009, .074}, .006)
		m.block(white, vec{k * .36, .575, 0}, vec{.054, .014, .045}, .005)
		for _, face := range []float32{-1, 1} {
			z := face * .066
			m.rod(white, .005, vec{-.509, k * .507, z}, vec{.509, k * .507, z})
			m.rod(white, .005, vec{k * .507, -.509, z}, vec{k * .507, .509, z})
			m.dome(white, vec{k * .36, boardRail, face * .034}, vec{.016, .016, .007})
			for _, j := range []float32{-1, 1} {
				m.block(white, vec{k * .503, j * .532, z}, vec{.053, .019, .006}, .004)
				m.block(white, vec{k * .528, j * .484, z}, vec{.018, .032, .006}, .003)
				for _, pt := range []vec{{k * .478, j * .531, z}, {k * .526, j * .471, z}} {
					m.dome(brass, pt.Add(vec{0, 0, .006 * face}), vec{.008, .008, .005})
				}
			}
		}
	}
	return m.MeshData
}

// Rolled lip, flared reflector and socket. Lathe from the inside out to
// keep the reflector visible from street level without two-sided shading.
func boardShade() *gfx.MeshData {
	return turned("spun sign reflector", 40, ring{.03, .076}, ring{.058, .051}, ring{.11, .016}, ring{.158, -.012},
		ring{.174, -.014}, ring{.178, -.01}, ring{.178, -.004}, ring{.173, 0}, ring{.159, .002},
		ring{.106, .031}, ring{.075, .063}, ring{.065, .087}, ring{.043, .095}, ring{.043, .103},
		ring{.047, .107}, ring{.045, .117}, ring{.035, .12}, ring{.028, .158}, ring{.012, .16})
}

func (s *harbor) hangingSign(at facade, index int, u, y float32) {
	center := at(boardReach, y, u)
	face := mgl32.Ident4()
	if at(0, y, u)[0] > center[0] {
		face = mgl32.HomogRotate3DY(math.Pi)
	}
	s.add(s.signFrame, s.oak, white, center, white, face)
	s.add(s.signArm, s.zinc, white, center, white, face)
	s.add(s.signBrass, s.bronze, white, center, white, face)
	for _, k := range []float32{-1, 1} {
		s.add(s.panel, s.signs[index], white, at(boardReach, y, u+k*boardFace), vec{.502, .502, 1}, mgl32.HomogRotate3DY((1-k)*math.Pi/2))
		offset, rotation := boardBulb(k)
		pos := center.Add(offset)
		s.add(s.signShade, s.bronze, white, pos, white, rotation)
		s.add(s.sphere, s.lamp, white, pos, vec{.043, .063, .043}, rotation)
		s.lights = append(s.lights, gfx.Light{Type: gfx.LightSpot, Position: pos, Direction: rotation.Col(1).Vec3().Mul(-1),
			Color: filament, Intensity: .76, Range: 1.85, Radius: .065, Inner: .592, Outer: 1.08, Shadows: true})
	}
}
