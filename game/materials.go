package game

import (
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/surfaces"
)

//go:embed art/*.png art/scans/*.jpg art/quay/*.mesh art/quay/*.tex
var artwork embed.FS

func paintedPanel(r *render.Renderer, name string, size int, glow float32) (gfx.MaterialID, error) {
	f, err := artwork.Open("art/" + name + ".png")
	if err != nil {
		return 0, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return 0, err
	}
	if img.Bounds() != image.Rect(0, 0, size, size) {
		return 0, fmt.Errorf("invalid %s panel %v", name, img.Bounds())
	}
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, img.Bounds(), img, image.Point{}, draw.Src)
	data, err := surfaces.SquareTexture(name, size, rgba.Pix, true)
	if err != nil {
		return 0, err
	}
	id, err := r.UploadTexture(&data)
	if err != nil {
		return 0, err
	}
	return r.CreateMaterial(&gfx.MaterialDesc{Label: name, Textures: gfx.MaterialTextures{BaseColor: id, Emissive: id}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .76, Emissive: white.Mul(glow)}})
}

func atlas(name string) (*image.NRGBA, error) {
	f, err := artwork.Open("art/" + name + ".png")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	b := im.Bounds()
	if b.Dx() != b.Dy() || b.Dx() < 1024 {
		return nil, fmt.Errorf("invalid %s atlas: %v", name, b)
	}
	if rgba, ok := im.(*image.NRGBA); ok {
		return rgba, nil
	}
	rgba := image.NewNRGBA(b)
	draw.Draw(rgba, b, im, b.Min, draw.Src)
	return rgba, nil
}

// Give each shop and sign its own mip chain so neighbouring panels never
// bleed into a distant window. A negative cell selects the entire sheet.
func pixels(im *image.NRGBA, cell int, bottomUp bool) (int, []byte) {
	b := im.Bounds()
	if cell >= 0 {
		w := b.Dx() / 2
		x, y := cell%2*w, cell/2*w
		b = image.Rect(x, y, x+w, y+w).Inset(5)
	}
	n := b.Dx()
	out := make([]byte, n*n*4)
	for y := range n {
		row := b.Min.Y + y
		if bottomUp {
			row = b.Max.Y - 1 - y
		}
		src := im.PixOffset(b.Min.X, row)
		copy(out[4*y*n:4*(y+1)*n], im.Pix[src:src+n*4])
	}
	return n, out
}

// Height from a filtered luminance field separates the wide mortar joints
// from the finer grit. Wrap before filtering to avoid a ridge at UV seams.
func relief(label string, n int, base []byte, strength, rough float32) (surfaces.Set, error) {
	field := make([]float32, n*n)
	for i := range field {
		p := base[4*i:]
		h := (float32(p[0]) + 2*float32(p[1]) + float32(p[2])) / 1020
		if label == "setts" {
			h = min(1, max(0, (h-.12)*3))
		}
		field[i] = h
	}
	return embossed(label, n, base, field, strength, rough)
}

func embossed(label string, n int, base []byte, field []float32, strength, rough float32) (surfaces.Set, error) {
	wrap := func(x, y int) int { return ((y+n)%n)*n + (x+n)%n }
	smooth := make([]float32, n*n)
	for i, h := range field {
		x, y := i%n, i/n
		smooth[i] = (h*4 + field[wrap(x-1, y)] + field[wrap(x+1, y)] + field[wrap(x, y-1)] + field[wrap(x, y+1)]) * .125
	}
	normal, packed := make([]byte, len(base)), make([]byte, len(base))
	for i, h := range smooth {
		x, y := i%n, i/n
		dx := smooth[wrap(x-1, y)] - smooth[wrap(x+1, y)]
		dy := smooth[wrap(x, y-1)] - smooth[wrap(x, y+1)]
		norm := vec{dx * strength, dy * strength, 1}.Normalize()
		for k := range 3 {
			normal[4*i+k] = byte(128 + 127*norm[k])
		}
		normal[4*i+3] = 255
		packed[4*i] = byte(255 * h)
		packed[4*i+1] = byte(min(1, rough+.28*(1-h)) * 255)
		packed[4*i+3] = 255
	}
	var result surfaces.Set
	var err error
	if result.Color, err = surfaces.SquareTexture(label, n, base, true); err != nil {
		return result, err
	}
	if result.Packed, err = surfaces.SquareTexture(label+".height-roughness", n, packed, false); err != nil {
		return result, err
	}
	result.Normal, err = surfaces.SquareTexture(label+".normal", n, normal, false)
	return result, err
}

// Thin leaves retain droplets but do not carry pools of standing water.
func foliageExposure() *gfx.SurfaceGraph {
	return &gfx.SurfaceGraph{Nodes: []gfx.PixelNode{{Op: "parameter", Value: .18}}, Outputs: map[string]int{"weather_exposure": 1}}
}

// Use the world position for drainage so a dry patch crosses tile edges.
// The road drains toward the two kerbs. Small recesses between the stones
// stay damp after the crowns above them begin to lose their sheen.
func pavingSurface() *gfx.SurfaceGraph {
	g := &gfx.SurfaceGraph{UVScale: 1, Parallax: .007, Outputs: make(map[string]int)}
	node := func(op string, inputs ...int) int {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: op, Inputs: inputs})
		return len(g.Nodes)
	}
	value := func(x float32) int {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: "parameter", Value: x})
		return len(g.Nodes)
	}
	mul := func(a, b int) int { return node("multiply", a, b) }
	x, z := node("world_x"), node("world_z")
	edge := node("smoothstep", mul(node("abs", x), value(1/curbX)))
	patch := node("smoothstep", node("noise", mul(x, value(.88)), mul(z, value(.49))))
	low := node("invert", node("height"))
	moisture := node("add", mul(edge, value(.23)), mul(patch, value(.46)))
	moisture = node("add", moisture, node("add", value(.27), mul(low, value(.35))))
	g.Outputs["weather_exposure"] = moisture
	grit := node("add", value(.038), mul(node("invert", patch), value(.12)))
	g.Outputs["roughness"] = node("add", node("roughness_map"), grit)
	// Mineral variation should remain visible with the rain switched off.
	tint := node("add", value(.68), mul(patch, value(.47)))
	for _, ch := range []string{"red", "green", "blue"} {
		g.Outputs[ch] = mul(mul(node("base_"+ch[:1]), node("vertex_"+ch[:1])), tint)
	}
	return g
}

func indoors(g *gfx.SurfaceGraph) *gfx.SurfaceGraph {
	if g == nil {
		g = &gfx.SurfaceGraph{}
	}
	g.Nodes = []gfx.PixelNode{{Op: "parameter", Value: 0}}
	g.Outputs = map[string]int{"weather_exposure": 1}
	return g
}

func (s *harbor) materials(r *render.Renderer) error {
	walls, err := atlas("walls")
	if err != nil {
		return err
	}
	masonry, err := atlas("masonry")
	if err != nil {
		return err
	}
	details, err := atlas("details")
	if err != nil {
		return err
	}
	var paving *image.NRGBA
	if s.painted {
		paving, err = atlas("paving")
		if err != nil {
			return err
		}
	}
	for _, m := range []struct {
		id                       *gfx.MaterialID
		name                     string
		img                      *image.NRGBA
		cell                     int
		relief, roughness, scale float32
	}{
		{&s.weave, "wicker", details, 1, .57, .69, 4.1},
		{&s.zinc, "galvanized steel", walls, 0, .29, .44, 2.53},
		{&s.bronze, "antique brass", details, 2, .28, .37, 1.65},
		{&s.slate, "flagstone", masonry, 0, .78, .61, .65},
		{&s.patina, "painted timber", masonry, 1, .58, .58, .68},
		{&s.bark, "palm bark", masonry, 2, 1.22, .72, 1.06},
		{&s.clay, "terracotta", masonry, 3, .85, .69, 1.41},
		{&s.stone, "setts", paving, -1, .93, .54, 0},
		{&s.wall, "limewash", walls, 0, 1.45, .83, .44},
		{&s.wood, "hardwood", walls, 1, .75, .59, .91},
		{&s.tile, "azulejos", walls, 2, .08, .24, 1.39},
		{&s.roof, "barrel tiles", walls, 3, 1.1, .67, .88},
	} {
		var set surfaces.Set
		switch {
		case !s.painted && m.id == &s.wall:
			set, err = masonryScan("plastered_wall_03")
			m.scale = .25
		case !s.painted && m.id == &s.stone:
			set, err = scan("cobblestone_floor_08")
		case !s.painted && m.id == &s.wood:
			set, err = scan("weathered_planks")
			m.scale = .5
		default:
			n, raw := pixels(m.img, m.cell, false)
			set, err = relief(m.name, n, raw, m.relief, m.roughness)
		}
		if err != nil {
			return err
		}
		maps, err := set.Upload(r)
		if err != nil {
			return err
		}
		g := &gfx.SurfaceGraph{Triplanar: true, UVScale: m.scale}
		params := gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: 1}
		switch {
		case !s.painted && m.id == &s.wall:
			// Match the reflectance of pale limewash before applying the
			// individual facade colours. Only the surface scan drives relief.
			params.BaseColor = vec{2.78, 3.04, 3.34}.Vec4(1)
			params.NormalScale = .78
		case m.id == &s.weave:
			g = indoors(g)
		case m.id == &s.wood:
			// Use the same plank maps with a dry, satin finish on the chapel.
			if s.oak, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "oiled oak", Textures: maps, Params: gfx.MaterialParams{BaseColor: vec{.82, .723, .59}.Vec4(1), Roughness: 1, NormalScale: .61}}); err != nil {
				return err
			}
			if s.brightwork, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "varnished boat timber", Textures: maps, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .74, Clearcoat: .21}}); err != nil {
				return err
			}
		case m.id == &s.zinc:
			params.BaseColor = vec{.495, .574, .644}.Vec4(1)
			params.Metallic = .83
			maps.MetallicRoughness = 0
			params.Roughness = .395
		case m.id == &s.bronze:
			params.Metallic = .74
			maps.MetallicRoughness = 0
			params.Roughness = .47
		case m.scale == 0:
			g = pavingSurface()
		}
		*m.id, err = r.CreateMaterial(&gfx.MaterialDesc{Label: m.name, Textures: maps, Surface: g, Params: params})
		if err != nil {
			return err
		}
	}
	if err := s.townGlaze(r); err != nil {
		return err
	}
	if err := s.stairFinishes(r); err != nil {
		return err
	}
	for _, set := range []struct {
		name string
		ids  *[4]gfx.MaterialID
		glow float32
	}{
		{"shops", &s.shops, 1.43}, {"market", &s.market, 1.67}, {"signs", &s.signs, 0}, {"flora", &s.plants, 0},
	} {
		im, err := atlas(set.name)
		if err != nil {
			return err
		}
		for i := range set.ids {
			// Only the shoreline undergrowth and distant forest use masks.
			if set.ids == &s.plants && i != 1 && i != 2 {
				continue
			}
			label := fmt.Sprintf("%s-%d", set.name, i)
			// The wind shader uses UV.y as the flutter weight. Put the
			// bottom of each plant at v=0 so its root stays still.
			var n int
			var raw []byte
			if set.ids == &s.plants && i == 2 {
				n, raw = grovePixels()
			} else {
				n, raw = pixels(im, i, set.ids == &s.plants)
			}
			t, err := surfaces.SquareTexture(label, n, raw, true)
			if err != nil {
				return err
			}
			if set.ids == &s.plants {
				if err := render.PreserveAlphaCoverage(&t, .43); err != nil {
					return err
				}
			}
			id, err := r.UploadTexture(&t)
			if err != nil {
				return err
			}
			desc := gfx.MaterialDesc{Label: label, Textures: gfx.MaterialTextures{BaseColor: id}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .74}}
			if set.ids == &s.plants {
				desc.Alpha = gfx.AlphaMask
				desc.FixedShadowAlpha = true
				desc.Surface = foliageExposure()
				desc.Params.AlphaCutoff = .43
				desc.Params.Scatter = vec{.15, .32, .092}
				desc.Params.Roughness = .85
				desc.DoubleSided = true
				desc.Wind = gfx.WindBend{Bend: .078, Flutter: .027}
				if i == 2 {
					// The roots of the forest span many elevations. Bend by
					// local leaf weight only, never by height above sea level.
					desc.Wind = gfx.WindBend{Flutter: .059}
					desc.DoubleSided = false
				}
			} else if set.glow > 0 {
				// Window interiors emit. Painted signs rely on their lamps.
				desc.Surface = indoors(nil)
				desc.Params.BaseColor = white.Mul(.174).Vec4(1)
				desc.Params.Roughness = .94
				desc.Textures.Emissive = id
				desc.Params.Emissive = white.Mul(set.glow)
				// Keep the rear of each shop in shade behind the lit stock.
				if set.ids == &s.market && (i == 0 || i == 2 || i == 3) {
					desc.Params.Emissive = white.Mul(.42)
					desc.Params.BaseColor = white.Mul(.092).Vec4(1)
				}
			}
			if set.ids == &s.shops && i == 2 {
				dim := desc
				dim.Label = "room at dusk"
				dim.Params.Emissive = vec{.065, .071, .085}
				s.dimRoom, err = r.CreateMaterial(&dim)
				if err != nil {
					return err
				}
			}
			set.ids[i], err = r.CreateMaterial(&desc)
			if err != nil {
				return err
			}
		}
	}
	n, raw := pixels(details, 3, false)
	board, err := surfaces.SquareTexture("chalkboard", n, raw, true)
	if err != nil {
		return err
	}
	id, err := r.UploadTexture(&board)
	if err != nil {
		return err
	}
	s.menu, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "chalk menu", Textures: gfx.MaterialTextures{BaseColor: id, Emissive: id}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .88, Emissive: white.Mul(.25)}})
	if err != nil {
		return err
	}
	if s.gallery.enamel, err = paintedPanel(r, "mostrador", 1024, .335); err != nil {
		return err
	}
	for i, name := range []string{"louca", "livros"} {
		if s.gallery.fascia[i], err = paintedPanel(r, name, 1024, .195); err != nil {
			return err
		}
	}
	if s.gelato.sign, err = paintedPanel(r, "gelados", 512, .195); err != nil {
		return err
	}
	if s.ceramics.backing, err = paintedPanel(r, "faience", 1024, .245); err != nil {
		return err
	}
	if s.cardInk, err = paintedPanel(r, "produce", 512, .21); err != nil {
		return err
	}
	if s.striped, err = ribbonMaterial(r); err != nil {
		return err
	}
	if s.waxy, err = waxyLeaf(r); err != nil {
		return err
	}
	s.petals, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "cut flowers", Surface: foliageExposure(), DoubleSided: true, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .58, Sheen: .14, Scatter: vec{.37, .21, .18}}})
	if err != nil {
		return err
	}
	s.porcelain, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "bone china", Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .23, Clearcoat: .47}})
	return err
}

func scan(name string) (surfaces.Set, error) {
	return surfaces.Import(artwork, name, surfaces.ScanMaps("art/scans", name, "2k"))
}
