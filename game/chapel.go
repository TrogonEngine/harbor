package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

type chapelArt struct {
	archLight  int
	door, bell cargoPiece
	window     gfx.MeshID
	glass      gfx.MaterialID
}

// The door sits between the existing jambs. The bell hangs by its crown
// and keeps a circular lip, with clearance above the tower cornice.
func chapelPiece(name string, bounds assets.AABB) cargoPiece {
	lo, hi := vec(bounds.Min), vec(bounds.Max)
	span, mid := hi.Sub(lo), lo.Add(hi).Mul(.5)
	p := cargoPiece{shipment: shipment{name: name, tint: vec{.74, .77, .88}}}
	if name == "portada" {
		p.transform = mgl32.Translate3D(0, .20, -.042).
			Mul4(mgl32.Scale3D(1.696/span[0], 2.54/span[1], .217/span[2])).
			Mul4(mgl32.Translate3D(-mid[0], -lo[1], -mid[2]))
	} else {
		k := min(.85/span[1], .8/max(span[0], span[2]))
		p.tint = white.Mul(1.32)
		p.transform = mgl32.HomogRotate3DY(math.Pi).Mul4(mgl32.Scale3D(k, k, k)).
			Mul4(mgl32.Translate3D(-mid[0], -hi[1], -mid[2]))
	}
	return p
}

// The carved leaves are seen continuously during the climb. Keep the
// gilded mouldings registered with the original silhouette at any distance.
func portalMesh(m *gfx.MeshData) {
	m.LODs = nil
}

// Filter the same atlas for both quality settings. The weathered paint
// scatters light broadly, while the warm inlay and pulls retain a highlight.
func portalFinish(set *surfaces.Set, enhanced bool) {
	if !enhanced {
		for _, tex := range []*gfx.TextureData{&set.Color, &set.Normal, &set.Packed} {
			limitTexture(tex, 512)
		}
	}
	for level, pixels := range set.Packed.Mips {
		src := set.Color.Mips[level]
		for i := 0; i < len(pixels); i += 4 {
			r, b := float32(src[i]), float32(src[i+2])
			gold := ease((r-b-5)/55) * ease((r-75)/70)
			pixels[i+1] = byte(177 + .25*(float32(pixels[i+1])-106) - gold*63)
			pixels[i+2] = byte(max(.84*float32(pixels[i+2]), gold*186))
		}
	}
}

func (s *harbor) loadChapel(r *render.Renderer) error {
	a := &s.sanctuary
	load := func(name string, p *cargoPiece) error {
		m, err := cargoMesh(name)
		if err != nil {
			return err
		}
		*p = chapelPiece(name, m.Bounds)
		return s.uploadCargo(r, m, p)
	}
	if err := load("portada", &a.door); err != nil {
		return err
	}
	if !s.enhanced {
		id, err := r.CreateMesh(towerBell())
		s.bell = id
		return err
	}
	if err := load("sino", &a.bell); err != nil {
		return err
	}
	var err error
	if a.window, err = r.CreateMesh(roseWindow()); err != nil {
		return err
	}
	maps, err := roseGlass()
	if err != nil {
		return err
	}
	tex, err := maps.Upload(r)
	if err != nil {
		return err
	}
	a.glass, err = r.CreateMaterial(&gfx.MaterialDesc{
		Label: "Mariners' rose", Textures: tex, Surface: roseLight(),
		Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Emissive: white, NormalScale: .76, Roughness: 1},
	})
	return err
}

func roseWindow() *gfx.MeshData {
	const sides = 64
	m := &gfx.MeshData{Label: "chapel rose", Format: gfx.MeshPosNormalUVTangent}
	vertex := func(x, y float32) {
		m.Vertices = append(m.Vertices, .422*x, .422*y, 0, 0, 0, 1, .5+.5*x, .5-.5*y, 1, 0, 0, -1)
	}
	vertex(0, 0)
	for i := uint32(0); i < sides; i++ {
		s, c := math.Sincos(float64(i) * 2 * math.Pi / sides)
		vertex(float32(c), float32(s))
		m.Indices = append(m.Indices, 0, i+1, (i+1)%sides+1)
	}
	return m
}

// Use the same clock as the street lanterns. The vertex red channel is
// the dimmer, so restore red from the glass before lighting the surface.
func roseLight() *gfx.SurfaceGraph {
	g := &gfx.SurfaceGraph{Outputs: map[string]int{}, Nodes: []gfx.PixelNode{
		{Op: "vertex_r"}, {Op: "parameter", Value: 1.50}, {Op: "multiply", Inputs: []int{1, 2}},
		{Op: "parameter", Value: .38}, {Op: "add", Inputs: []int{3, 4}},
	}}
	for i, ch := range []string{"red", "green", "blue"} {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: []string{"base_r", "base_g", "base_b"}[i]})
		base := len(g.Nodes)
		g.Outputs[ch] = base
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: "multiply", Inputs: []int{base, 5}})
		g.Outputs["glow."+ch] = len(g.Nodes)
	}
	return g
}

// Compass rose in eight sectors, with sixteen lancets and a string of
// cabochons. Distances are fractions of the glass radius, before the stone lip.
func rosePane(x, y float64) (vec, float64) {
	r, a := math.Hypot(x, y), math.Atan2(y, x)
	sector := func(count int) (float64, float64, int) {
		step := 2 * math.Pi / float64(count)
		idx := math.Round(a / step)
		s, c := math.Sincos(a - idx*step)
		return r * c, r * s, int(idx)
	}
	amber, ivory, ruby := vec{246, 133, 22}, vec{255, 220, 133}, vec{206, 37, 38}
	sea, sky, blue := vec{21, 176, 163}, vec{58, 152, 220}, vec{21, 58, 151}
	u, v, k := sector(8)
	av := math.Abs(v)
	pigment := blue
	lead := func(boundaries ...float64) float64 {
		d := 1.
		for _, b := range boundaries {
			d = min(d, math.Abs(b))
		}
		return d
	}
	switch {
	case r < .104:
		if r < .071 {
			pigment = ruby
		} else {
			pigment = ivory
		}
		return pigment, lead(r-.071, r-.104)
	case r < .478:
		// Two colours on either side of the spine of each compass point.
		tip := .47
		if k%2 != 0 {
			tip = .359
		}
		edge := av - (tip-u)*.065/(tip-.158)
		if edge < 0 {
			pigment = amber
			if v > 0 {
				pigment = ivory
			}
			return pigment, lead(edge, v, r-.104)
		}
		if r > .402 {
			pigment = sea
		} else if v < 0 {
			pigment = vec{38, 95, 191}
		}
		return pigment, lead(edge, u*.414214-av, r-.402, r-.478)
	case r < .548:
		u, v, k = sector(32)
		pigment = amber
		if k%2 == 0 {
			pigment = ivory
		}
		return pigment, lead(r-.478, r-.548, .09849*u-math.Abs(v))
	case r < .838:
		u, v, k = sector(16)
		av = math.Abs(v)
		// Intersect two offset arcs to form a pointed arch.
		arch := math.Hypot(u-.637, av+.13) - .237
		bud := math.Hypot(u-.655, v) - .053
		if arch < 0 {
			pigment = sky
			if k%2 == 0 {
				pigment = sea
			}
			if bud < 0 {
				pigment = ivory
				if k%2 == 0 {
					pigment = ruby
				}
			}
			return pigment, lead(bud, arch, r-.548)
		}
		return blue, lead(arch, u*.198912-av, r-.548, r-.838)
	case r < .898:
		u, v, _ = sector(32)
		gem := math.Hypot(u-.868, v) - .027
		if gem < 0 {
			pigment = ivory
		} else {
			pigment = ruby
		}
		return pigment, lead(gem, r-.838, r-.898)
	default:
		if r < .923 {
			pigment = amber
		}
		return pigment, lead(r-.898, r-.923)
	}
}

func roseGlass() (surfaces.Set, error) {
	const n = 512
	rgba := make([]byte, n*n*4)
	heights := make([]float32, n*n)
	for i := range heights {
		x, y := (float32(i%n)+.5)*2/n-1, 1-(float32(i/n)+.5)*2/n
		pane, d := rosePane(float64(x), float64(y))
		grain := coastNoise(x*83, y*83)
		ripple := coastNoise(18*x+grain*.37, 24*y+coastNoise(x*9, y*13))
		back := .92 + .13*ripple + .084*grain
		// Raised lead is independent of the colour of the adjacent panes.
		metal := min(1, max(0, 2.12-float32(d)*264))
		color := pane.Mul(1 - metal).Add(vec{23, 19, 21}.Mul(metal))
		for ch, v := range color {
			rgba[4*i+ch] = byte(min(255, v*back))
		}
		rgba[4*i+3] = 255
		heights[i] = .58 + .35*metal + .027*grain + .06*ripple
	}
	return embossed("rose glass", n, rgba, heights, 2.2, .19)
}
