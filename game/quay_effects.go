package game

import (
	"image"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/resources/virtualtexture"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

// Stream all three tricycle channels together. The cat is small enough
// to keep its 1K maps resident for the eye-level close-up.
type quayPages struct {
	cache         *virtualtexture.Cache
	binding       *virtualtexture.Binding
	center        vec
	mip, resident int
	ready         bool
}

func (q *quayPages) open(r *render.Renderer, set surfaces.Set, desc gfx.MaterialDesc, center vec) (gfx.MaterialID, error) {
	// 64 fine pages, 16 half-resolution pages and the pinned fallback.
	cache, err := virtualtexture.FromMaterial(&set.Color, &set.Normal, &set.Packed, 128, 9, true)
	if err != nil {
		return 0, err
	}
	cache.SetFiltering(true, 0)
	b, err := cache.BindPBR(r, desc)
	if err != nil {
		return 0, err
	}
	*q = quayPages{cache: cache, binding: b, center: center}
	return b.Material(), nil
}

var trikeRect = image.Rect(0, 0, 1024, 1024)

func (q *quayPages) pageLevel(eye vec) int {
	d := eye.Sub(q.center).Len()
	level := 0
	switch {
	case d > 19:
		level = 3
	case d > 10:
		level = 2
	case d > 5:
		level = 1
	}
	return level
}

func (q *quayPages) update(eye vec, still bool) error {
	if q.binding == nil {
		return nil
	}
	level := q.pageLevel(eye)
	if q.ready && q.mip == level {
		return nil
	}
	budget := 8
	if still {
		budget = 64
	}
	stats, err := q.request(level, budget)
	if err != nil {
		return err
	}
	if err = q.binding.Sync(); err != nil {
		return err
	}
	q.ready, q.mip, q.resident = stats.Pending == 0, level, stats.Resident
	return nil
}

func (q *quayPages) request(level, budget int) (virtualtexture.Stats, error) {
	// From the promenade the first approach replaces the pinned tile
	// with four pages at 19 m. Decode these during the initial upload.
	// Select the actual viewing level again before publishing the table.
	// Close-up starts keep their original slot order and read budget.
	if q.resident == 0 && level == 3 {
		if _, err := q.cache.Update(trikeRect, 2, 4); err != nil {
			return virtualtexture.Stats{}, err
		}
	}
	return q.cache.Update(trikeRect, level, budget)
}

// Keep the existing swell solver and hull sampling. The phase delay is
// determined once from the same eroded shelves the player sees.
func (s *harbor) bayDepths() (*render.Catchment, error) {
	const n, step = 321, .5
	origin := mgl32.Vec2{-80, -128}
	cells := make([]render.WaterCell, n*n)
	for j := range n {
		for i := range n {
			y := s.waveBed(origin[0]+float32(i)*step, origin[1]+float32(j)*step)
			cells[j*n+i] = render.WaterCell{Bed: y, Depth: max(0, seaLevel-y)}
		}
	}
	s.breakwaters(origin, step, n, cells)
	return render.NewCatchment(origin, step, n, cells)
}

func (s *harbor) prepareQuay(r *render.Renderer) error {
	basin, err := s.bayDepths()
	if err != nil {
		return err
	}
	if s.refraction, err = s.ocean.Refract(basin); err != nil {
		return err
	}
	stain, err := surfaces.SquareTexture("quay runoff", 128, runoffPixels(), true)
	if err != nil {
		return err
	}
	tex, err := r.UploadTexture(&stain)
	if err != nil {
		return err
	}
	id, err := r.CreateMaterial(&gfx.MaterialDesc{Label: "quay runoff", Textures: gfx.MaterialTextures{BaseColor: tex}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .225}})
	if err != nil {
		return err
	}
	s.dampStone = id
	if err := s.garden.prepareContact(r); err != nil {
		return err
	}
	contact := s.garden.contact
	if err = r.SetDecalChannels(func(d gfx.Decal) render.DecalChannels {
		if d.Material == contact {
			return render.DecalBaseColor
		}
		if d.Material == id {
			return render.DecalBaseColor | render.DecalRoughness
		}
		return render.DecalAll
	}); err != nil {
		return err
	}
	// Only the road and landing accept these marks. In particular avoid
	// compiling a decal variant for every shop, plant and ship material.
	stone, road, flight := s.stone, s.road, s.flight
	paving := func(d gfx.Decal) bool { return d.Material == id || d.Material == contact }
	if err = r.SetDecalFilter(render.DecalFilter{
		Projector: paving,
		Receiver:  func(_ int, o gfx.Instance) bool { return o.Mesh == road && o.Material == stone || o.Mesh == flight },
	}); err != nil {
		return err
	}
	return r.SetSurfaceDecals(paving)
}

// A wet core with irregular margins and a trail of separate droplets.
// Opacity keeps the texture of the cobbles visible under the darker film.
func runoffPixels() []byte {
	const n = 128
	px := make([]byte, n*n*4)
	for i := range n * n {
		x, z := (float64(i%n)+.5)/64-1, (float64(i/n)+.5)/64-1
		r := math.Hypot(x, z)
		edge := .57 + .095*math.Sin(11*x+7*z) + .07*math.Cos(15*z-3*x) + .036*math.Cos(37*x+23*z)
		a := min(1., max(0., (edge-r)*11))
		for _, drop := range [][3]float64{{.49, .56, .078}, {.48, .72, .037}, {-.45, -.61, .045}, {.17, -.83, .07}, {-.32, .72, .10}, {-.48, .77, .031}, {-.76, .36, .03}, {.74, -.14, .075}} {
			a = max(a, min(1., max(0., (drop[2]-math.Hypot(x-drop[0], z-drop[1]))*54)))
		}
		p := px[4*i:]
		p[0], p[1], p[2], p[3] = 66, 84, 88, byte(a*218)
	}
	return px
}

func (s *harbor) quayDecals(p *gfx.FramePacket) {
	for _, patch := range s.garden.patches {
		patch.Transform[13] += streetLift(patch.Transform[12], patch.Transform[14], false)
		p.Decals = append(p.Decals, patch)
	}
	if s.dampStone == 0 {
		return
	}
	project := func(x, z, yaw, width, length, alpha float32) {
		pose := mgl32.Translate3D(x, streetLift(x, z, false)+.002, z).Mul4(mgl32.HomogRotate3DY(yaw)).Mul4(mgl32.HomogRotate3DX(-math.Pi / 2)).Mul4(mgl32.Scale3D(width, length, .045))
		p.Decals = append(p.Decals, gfx.Decal{Transform: pose, Material: s.dampStone, Color: white.Vec4(alpha), MaxAngle: .68})
	}
	for _, obj := range s.cargo {
		// Runoff below the fresh catch persists in dry weather. Never leave
		// marks behind when a custom palm has displaced the display.
		if obj.name == "catch" {
			project(obj.x-.28, obj.z+.04, .47, .70, 1.10, .46)
			project(obj.x-.54, obj.z+.22, -.48, .42, .74, .39)
		}
	}
	if wet := p.Environment.Climate.Wetness; wet > 0 {
		for i := range 5 {
			z := float32(i)*5 - 12
			project(-2.99, z, .11*float32(i), .72, 2.28, wet*1.5)
			project(2.99, z+.96, -.28, 1.06, 1.80, wet*1.2)
		}
	}
}
