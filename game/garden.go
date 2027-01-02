package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

type courtyard struct {
	contact                       gfx.MaterialID
	patches                       []gfx.Decal
	faience, earth                treeModel
	anthurium, maranta, heliconia treeModel
}

func (s *harbor) loadPots(r *render.Renderer) error {
	g := &s.garden
	for _, item := range []struct {
		name    string
		dst     *treeModel
		scatter vec
	}{
		{"faial", &g.faience, vec{}}, {"barro", &g.earth, vec{}},
		{"anturio", &g.anthurium, vec{.13, .16, .076}},
		{"maranta", &g.maranta, vec{.11, .14, .052}},
		{"bastao", &g.heliconia, vec{.14, .17, .044}},
	} {
		m, err := hillsideModel(r, item.name, item.scatter)
		if err != nil {
			return err
		}
		*item.dst = m
	}
	return nil
}

// The thickness map shares the albedo UVs, with red left at full
// occlusion visibility. The G and B channels modulate backlighting.
func leafOptics(r *render.Renderer, desc *gfx.MaterialDesc, throughput vec) error {
	data, err := quayTexture(desc.Label + "-leaf")
	if err != nil {
		return err
	}
	id, err := r.UploadTexture(&data)
	if err != nil {
		return err
	}
	desc.Textures.Occlusion = id
	desc.Params.LeafTransmission = throughput
	return nil
}

func gardenFinish(r *render.Renderer, desc *gfx.MaterialDesc) error {
	p := &desc.Params
	switch desc.Label {
	case "faial":
		p.Clearcoat = .32
		p.NormalScale = .48
		p.Roughness = .83
	case "barro":
		p.NormalScale = 1.15
	case "anturio", "maranta", "bastao", "leque", "clusia", "salsa":
		desc.Wind.Bend = .046
		p.NormalScale = .79
		if desc.Label == "anturio" {
			p.Clearcoat = .134
			p.Roughness = .84
		}
		return leafOptics(r, desc, vec{.34, .52, .123})
	}
	return nil
}

// Anchor to the centre of the lowest stems, not the spread of the
// canopy. The pot and the foliage have independent scale and rotation.
func (s *harbor) placePlantPart(m treeModel, base, c vec, height, yaw float32) {
	scale := height / m.height
	width := scale
	if m.mesh == s.garden.anthurium.mesh || m.mesh == s.garden.heliconia.mesh {
		width *= 1.13
	}
	pose := mgl32.HomogRotate3DY(yaw).Mul4(mgl32.Scale3D(width, scale, width)).
		Mul4(mgl32.Translate3D(-m.base[0], -m.base[1], -m.base[2]))
	s.add(m.mesh, m.material, c, base, white, pose)
}

func (s *harbor) gardenPot(at vec, k, angle float32, kind int) {
	g := &s.garden
	// Both scans include soil. Embed the stem ends just below its
	// lowest point, leaving only the foliage free to flex.
	pot, height, soil := g.earth, float32(.46), float32(.924)
	tint := vec{.86, .79, .735}
	if kind == 3 || kind == 5 || kind == 1 && k < .92 {
		pot, height, soil = g.faience, .436, .878
		tint = vec{.9, .925, .97}
	}
	foot := at.Sub(vec{0, .004, 0})
	g.ground(at, k)
	s.placePlantPart(pot, foot, tint, k*height, angle)
	root := foot.Add(vec{0, height * soil * k, 0})
	first := len(s.objects)
	switch kind {
	case 1:
		s.placePlantPart(g.maranta, root, white, .87*k, angle)
		// A low second fan fills the outward side of the rosette.
		s.placePlantPart(g.maranta, root, vec{.88, .95, .83}, .61*k, angle+2.43)
	case 3:
		s.placePlantPart(g.anthurium, root, white, 1.015*k, angle)
	case 5:
		s.placePlantPart(g.heliconia, root, white, 1.075*k, angle)
	default:
		s.shrub(root, k*.926, kind, angle)
	}
	s.registerPlant(first, .54+.64*k, .61)
}

// Only fixed close-ups use a shallow depth of field. Focus follows the
// measured subject distance and the walking camera stays fully sharp.
func (s *harbor) gardenLens(forward vec) gfx.Lens {
	l := gfx.Lens{Vignette: .21}
	if !s.enhanced || s.cinematic || s.followWake {
		return l
	}
	switch s.camera {
	case viewpoints["heliconia"], viewpoints["anturio"], viewpoints["maranta"], viewpoints["faial"]:
		l.FocusDistance = forward.Len() - .11
		l.DefocusPixels = 6
		l.SamplePairs = 6
		if s.camera == viewpoints["faial"] {
			l.FocusDistance -= .1
		}
	}
	return l
}

const facingSquare = float32(math.Pi)

// A narrow, soft contact patch keeps the foot grounded in indirect light.
// It darkens the receiving paving only. Sun and lantern shadows are dynamic.
func (g *courtyard) prepareContact(r *render.Renderer) error {
	const n = 64
	data := make([]byte, n*n*4)
	for i := range n * n {
		x, y := (float32(i%n)+.5)*2/n-1, (float32(i/n)+.5)*2/n-1
		d := float32(math.Sqrt(float64(x*x + y*y)))
		alpha := .72*(1-ease((d-.43)/.27)) + .23*(1-ease((d-.44)/.53))
		copy(data[i*4:], []byte{31, 26, 22, byte(255 * alpha)})
	}
	tex, err := surfaces.SquareTexture("planter contact", n, data, true)
	if err != nil {
		return err
	}
	id, err := r.UploadTexture(&tex)
	if err != nil {
		return err
	}
	g.contact, err = r.CreateMaterial(&gfx.MaterialDesc{Label: tex.Label, Textures: gfx.MaterialTextures{BaseColor: id}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .9}})
	return err
}

func (g *courtyard) ground(p vec, k float32) {
	// Only the square paving and limestone landing receive these marks.
	if g.contact == 0 || (p[1] != terraceY && p[1] != 0) {
		return
	}
	size := .576 * k
	tr := mgl32.Translate3D(p[0], p[1], p[2]).Mul4(mgl32.HomogRotate3DX(-math.Pi / 2)).Mul4(mgl32.Scale3D(size, size, .037))
	g.patches = append(g.patches, gfx.Decal{Material: g.contact, Transform: tr, Color: white.Vec4(.86), MaxAngle: .5})
}
