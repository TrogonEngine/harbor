package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

// The relief and roughness in the two mineral scans vary slowly. Keep the
// filtered 512 px level and below for those channels, leaving the colour
// and tangent normals at 2K. Clear the discarded slices to free their buffers.
func masonryScan(name string) (surfaces.Set, error) {
	set, err := scan(name)
	if err != nil {
		return surfaces.Set{}, err
	}
	limitTexture(&set.Packed, 512)
	return set, nil
}

func limitTexture(p *gfx.TextureData, size uint32) {
	for p.Width > size {
		p.Width, p.Height = p.Width/2, p.Height/2
		p.Mips[0] = nil
		p.Mips = p.Mips[1:]
	}
}

func (s *harbor) stairFinishes(r *render.Renderer) error {
	var stone surfaces.Set
	var err error
	gain := vec{2.39, 3.04, 4.42}
	if s.painted {
		stone, err = surfaces.Generate(surfaces.Plaster, 512)
		gain = vec{.64, .59, .52}
	} else {
		stone, err = masonryScan("scuffed_cement")
	}
	if err != nil {
		return err
	}
	maps, err := stone.Upload(r)
	if err != nil {
		return err
	}
	s.dressed, err = r.CreateMaterial(&gfx.MaterialDesc{
		Label: "dressed stone", Textures: maps,
		Surface: &gfx.SurfaceGraph{UVScale: .625},
		Params:  gfx.MaterialParams{BaseColor: gain.Vec4(1), Roughness: .92, NormalScale: .82},
	})
	if err != nil {
		return err
	}
	tiles, err := ceramicBorder()
	if err != nil {
		return err
	}
	maps, err = tiles.Upload(r)
	if err != nil {
		return err
	}
	s.border, err = r.CreateMaterial(&gfx.MaterialDesc{
		Label: "cobalt stair border", Textures: maps,
		Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: 1, Clearcoat: .16},
	})
	return err
}

// A narrow arris catches the lantern's grazing light, while the plaster
// wraps round the pier at the same world scale as the retaining wall.
func pierShaft() *gfx.MeshData {
	m := &gfx.MeshData{Label: "limewashed pier", Format: gfx.MeshPosNormalUVTangent}
	roundedBlock(m, vec{0, 1.03, 0}, vec{.264, 1.04, .29}, .014)
	return m
}

// Batch the foot, projecting drip moulding and cap of each pier with the
// individual coping stones. The top of the cap is the lantern's foot plane.
func wallCoping() *gfx.MeshData {
	m := &gfx.MeshData{Label: "square plinths and coping", Format: gfx.MeshPosNormalUVTangentUV1Color}
	rng := rand.New(rand.NewPCG(353, 624))
	slab := func(p, half vec, radius, tone float32) {
		tintedBlock(m, p, half, radius, vec{.87, .83, .75}.Mul(tone), mgl32.Vec2{rng.Float32(), rng.Float32()})
	}
	for _, k := range []float32{-1, 1} {
		pier := func(y, h, w, d, r, tone float32) {
			slab(vec{k * 3.377, y, .18}, vec{w, h, d}, r, tone)
		}
		pier(.116, .123, .284, .312, .008, .64)
		pier(.254, .021, .292, .316, .008, .88)
		pier(1.951, .028, .278, .304, .006, .86)
		pier(1.995, .018, .291, .317, .006, .70)
		pier(2.071, .064, .32, .349, .011, .93)
		pier(2.146, .014, .295, .323, .006, 1.0)
		for x := float32(3.67); x < 13.96; {
			end := min(float32(13.96), x+1.03+.28*rng.Float32())
			if 13.96-end < .45 {
				end = 13.96
			}
			c := k * (x + end) / 2
			w := (end-x)/2 - .002
			shade := .91 + .08*rng.Float32()
			slab(vec{c, 1.474, .134}, vec{w, .064, .22}, .009, shade)
			slab(vec{c, 1.391, .091}, vec{w, .022, .138}, .006, shade*.82)
			slab(vec{c, .128, .052}, vec{w, .134, .084}, .006, shade*.68)
			x = end
		}
	}
	return m
}

// Return the skirting into the two pilaster feet and stop at the door
// jambs. No dark strip behind the threshold or stretched cube UVs.
func chapelPlinth() *gfx.MeshData {
	m := &gfx.MeshData{Label: "chapel masonry", Format: gfx.MeshPosNormalUVTangentUV1Color}
	chapelTrim(m)
	block := func(p, h vec, shade float32) {
		tintedBlock(m, p, h, .007, vec{.84, .80, .72}.Mul(shade), mgl32.Vec2{.73 * p[0], .5*p[1] + p[0]})
	}
	for _, k := range []float32{-1, 1} {
		block(vec{k * 2.62, .31, -.08}, vec{.223, .31, .124}, .96)
		block(vec{k * 2.62, .062, -.08}, vec{.238, .062, .143}, .70)
		block(vec{k * 2.62, .623, -.08}, vec{.239, .032, .14}, 1)
		for i := range 2 {
			x := k * (1.32 + .72*float32(i))
			block(vec{x, .194, -.055}, vec{.358, .194, .063}, .72+.054*float32(i))
		}
		block(vec{k * 1.68, .404, -.062}, vec{.72, .026, .076}, .91)
	}
	return m
}

// A projecting course at the springing of the gable and narrower stones
// following the roof pitch. Keep the returns, shadow gaps and capitals in
// the same local frame and stone batch as the plinth.
func chapelTrim(m *gfx.MeshData) {
	honey := vec{.862, .605, .294}
	lay := func(p, h vec, stone vec) {
		tintedBlock(m, p, h, .009, stone, mgl32.Vec2{p[0], p[1]})
	}
	for _, k := range []float32{-1, 1} {
		x := k * 2.62
		for i := -1; i <= 1; i++ {
			lay(vec{x + .103*float32(i), 2.738, -.153}, vec{.036, 2.032, .036}, honey)
		}
		for _, y := range []float32{.679, 4.796} {
			lay(vec{x, y, -.103}, vec{.2, .03, .114}, cream)
		}
		lay(vec{x, 4.86, -.09}, vec{.23, .042, .155}, honey)
		lay(vec{x, 5.017, -.102}, vec{.269, .047, .189}, cream)
		angle := -k * float32(math.Atan(roofPitch))
		rot := mgl32.HomogRotate3DZ(angle).Mat3()
		for j := range 2 {
			f := float32(j)
			run := 2.45 + .18*f
			origin := vec{k * run / 2, 5.22 + (2.78-run/2)*roofPitch - .153 + .088*f, -.063}
			first := len(m.Vertices)
			lay(vec{}, vec{run*.5*float32(math.Hypot(1, roofPitch)) + .016, .036 + .025*f, .1 + .042*f}, blend(cream, honey, f))
			for i := first; i < len(m.Vertices); i += m.Format.Floats() {
				for _, offset := range []int{0, 3, 8} {
					v := m.Vertices[i+offset : i+offset+3]
					q := rot.Mul3x1(vec(v))
					if offset == 0 {
						q = q.Add(origin)
					}
					copy(v, q[:])
				}
			}
		}
	}
	lay(vec{0, 4.862, -.058}, vec{2.435, .027, .067}, honey)
	lay(vec{0, 5.073, -.127}, vec{3.023, .04, .116}, honey)
	lay(vec{0, 5.229, -.13}, vec{3.089, .083, .171}, cream)
	lay(vec{0, 5.321, -.082}, vec{2.819, .027, .118}, honey)
	// The tower stands slightly forward of the nave. Sills under each
	// louvre cast a narrow shadow onto the limewash.
	for _, y := range []float32{2.3, 4.31} {
		lay(vec{-3.776, y - .567, -.715}, vec{.316, .049, .124}, cream)
		lay(vec{-3.776, y + .555, -.692}, vec{.284, .04, .117}, honey)
		lay(vec{-3.776, y + .615, -.703}, vec{.319, .031, .14}, cream)
	}
}
