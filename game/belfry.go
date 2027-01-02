package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func towerBell() *gfx.MeshData {
	return turned("cast bell", 32,
		ring{.01, .45}, ring{.13, .42}, ring{.18, .32}, ring{.206, .16}, ring{.29, .024},
		ring{.32, .002}, ring{.36, .002}, ring{.36, .038}, ring{.298, .078}, ring{.27, .134},
		ring{.235, .246}, ring{.208, .416}, ring{.219, .442}, ring{.205, .46}, ring{.18, .51},
		ring{.08, .54}, ring{.054, .587}, ring{.01, .587})
}

// One side of the open lantern. Each arch has a stone return so that a
// view through the tower sees the thickness of the masonry.
func belfryArch() *gfx.MeshData {
	m := &gfx.MeshData{Label: "belfry arch", Format: gfx.MeshPosNormalUVTangentUV1Color}
	arc := func(u float32) vec {
		s, c := math.Sincos(math.Pi * float64(u))
		// Slightly flatten the spring points. A vertical tangent there
		// would be parallel to the vertical edge of the spandrel.
		return vec{.56 * (.02*(2*u-1) - .98*float32(c)), .56 * float32(s), 0}
	}
	for _, sign := range []float32{-1, 1} {
		coloredPatch(m, 20, 2, func(u, v float32) (vec, vec) {
			p := arc(u)
			return vec{sign * p[0], p[1] + v*(.71-p[1]), sign * .205}, white
		})
	}
	coloredPatch(m, 20, 2, func(u, v float32) (vec, vec) {
		p := arc(u)
		p[2] = .41*v - .205
		return p, white.Mul(.72)
	})
	return m
}

func towerCap() *gfx.MeshData {
	m := &gfx.MeshData{Label: "swept belfry roof", Format: gfx.MeshPosNormalUVTangentUV1Color}
	for i := range 4 {
		turn := mgl32.HomogRotate3DY(float32(i) * math.Pi / 2).Mat3()
		coloredPatch(m, 2, 14, func(u, v float32) (vec, vec) {
			r := .046 + (1-v)*(1.15-.87*v)
			return turn.Mul3x1(vec{(2*u - 1) * r, 1.53 * v, r}), white
		})
	}
	return m
}

func (s *harbor) bellTower(base, lime, trim vec) {
	at := func(x, y, z float32) vec { return base.Add(vec{x, y, z}) }
	s.box(s.wall, lime, at(0, 3.16, 0), vec{.97, 3.16, .97})
	for _, k := range []float32{-1, 1} {
		for _, j := range []float32{-1, 1} {
			s.box(s.wall, trim, at(.883*k, 3.16, .883*j), vec{.127, 3.16, .127})
			s.box(s.wall, lime, at(.765*k, 7.19, .765*j), vec{.205, .89, .205})
			s.box(s.wall, trim, at(.765*k, 7.345, .765*j), vec{.248, .072, .248})
		}
	}
	for i := range 4 {
		rot := mgl32.HomogRotate3DY(float32(i) * math.Pi / 2)
		p := base.Add(rot.Mat3().Mul3x1(vec{0, 7.37, .765}))
		s.add(s.belfryArch, s.wall, lime, p, white, rot)
	}
	for _, y := range []float32{.34, 5.48, 6.26, 8.14} {
		s.box(s.wall, trim, at(0, y, 0), vec{1.069, .098, 1.069})
		s.box(s.wall, lime, at(0, y+.111, 0), vec{1.129, .046, 1.129})
	}
	for _, y := range []float32{2.3, 4.31} {
		s.box(s.wall, trim, at(0, y, -.974), vec{.247, .575, .07})
		s.box(s.paint, iron, at(0, y, -1.048), vec{.156, .465, .012})
		s.add(s.shutter, s.patina, timber, at(0, y, -1.067), vec{.68, .5, .58}, mgl32.HomogRotate3DY(math.Pi))
	}
	s.box(s.wood, timber, at(0, 7.45, 0), vec{.119, .08, .735})
	if b := &s.sanctuary.bell; b.mesh != 0 {
		s.add(b.mesh, b.material, b.tint, at(0, 7.39, 0), white, b.transform)
		s.rod(at(-.185, 7.35, 0), at(.185, 7.35, 0), .024, s.bronze, brass)
		// Diffuse daylight entering the front arch lights the embossed bronze.
		s.lights = append(s.lights, gfx.Light{Type: gfx.LightRect, Position: at(.24, 6.94, -.91),
			Direction: vec{-.28, .07, 1}.Normalize(), Width: .72, Height: 1.02, Color: vec{1, .91, .77}, Intensity: 1.45, Range: 1.48})
		s.sanctuary.archLight = len(s.lights)
	} else {
		s.add(s.bell, s.bronze, cream, at(0, 6.79, 0), white, mgl32.Ident4())
		s.rod(at(0, 6.716, 0), at(0, 6.99, 0), .022, s.brass, iron)
		s.ball(s.bronze, brass, at(0, 6.71, 0), white.Mul(.059))
	}
	s.add(s.spire, s.clay, timber, at(0, 8.29, 0), white, mgl32.Ident4())
	s.rod(at(0, 9.76, 0), at(0, 10.56, 0), .029, s.brass, iron)
	s.ball(s.bronze, cream, at(0, 9.91, 0), white.Mul(.115))
	s.rod(at(-.19, 10.35, 0), at(.19, 10.35, 0), .027, s.brass, iron)
	// A shielded source behind the bell catches the soffit at dusk.
	s.lights = append(s.lights, gfx.Light{Position: at(0, 6.56, .34), Color: filament, Intensity: 1.37, Range: 1.93, Radius: .2})
}

func (s *harbor) chapel(base vec) {
	at := func(x, y, z float32) vec { return base.Add(vec{x, y, z}) }
	lime, trim := vec{.96, .919, .776}, vec{.84, .493, .172}
	s.box(s.wall, lime, at(0, 2.61, 3.8), vec{2.78, 2.61, 3.8})
	s.tiledRoof(at(0, 5.22, 3.8), 2.78, 3.8, lime, true)
	s.bellTower(at(-3.776, 0, .33), lime, trim)
	s.add(s.plinth, s.dressed, white, base, white, mgl32.Ident4())
	s.add(s.frieze, s.border, white, base, white, mgl32.Ident4())
	s.box(s.wall, trim, at(0, 5.14, -.03), vec{2.99, .105, .155})
	s.box(s.wall, lime, at(0, 5.24, -.08), vec{3.052, .051, .151})
	for _, k := range []float32{-1, 1} {
		s.box(s.wall, trim, at(k*2.62, 2.56, -.05), vec{.177, 2.56, .103})
		s.box(s.wall, trim, at(k*2.62, 4.946, -.067), vec{.235, .094, .161})
		s.box(s.wall, trim, at(k*1.187, 1.68, -.071), vec{.112, 1.68, .147})
		x := k * 1.852
		s.box(s.bronze, timber, at(x, 2.32, -.044), vec{.082, .203, .051})
		s.rod(at(x, 2.448, -.064), at(x, 2.448, -.497), .023, s.bronze, iron)
		s.rod(at(x, 2.166, -.064), at(x, 2.448, -.341), .017, s.bronze, iron)
		s.plazaLantern(at(x, 2.212, -.483), 1.32, 2.44)
	}
	s.box(s.wall, trim, at(0, 3.38, -.081), vec{1.395, .094, .217})
	s.box(s.wall, lime, at(0, 3.481, -.09), vec{1.48, .05, .253})
	s.portal(at(0, 0, -.26))
	// Grazing light under the fanlight reaches the carved door and sill.
	s.lights = append(s.lights, gfx.Light{Type: gfx.LightSpot, Position: at(0, 3.13, -.986),
		Direction: vec{0, -1, .4}.Normalize(), Inner: .516, Outer: 1.08,
		Color: vec{1, .79, .55}, Intensity: 5.64, Range: 4.92, Radius: .53})
	s.add(s.oculus, s.wall, trim, at(0, 4.29, -.048), white, mgl32.HomogRotate3DX(-math.Pi/2))
	if a := &s.sanctuary; a.window != 0 {
		s.add(a.window, a.glass, white, at(0, 4.29, -.105), white, mgl32.HomogRotate3DY(math.Pi))
		return
	}
	s.ball(s.frost, vec{.61, 1, 1}, at(0, 4.29, -.038), vec{.423, .423, .056})
	for i := range 4 {
		sn, cs := math.Sincos(float64(i) * math.Pi / 4)
		d := vec{float32(sn) * .421, float32(cs) * .421, 0}
		p := at(0, 4.29, -.104)
		s.rod(p.Sub(d), p.Add(d), .021, s.bronze, iron)
	}
}
