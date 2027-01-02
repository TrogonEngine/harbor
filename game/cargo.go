package game

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
)

const (
	cargoStart  = -14 // street end of the loading area, including walking clearance
	crateHeight = .34
	ringBottom  = .075
	ringSize    = .65
)

type shipment struct {
	name            string
	x, z, yaw, size float32
	tint            vec
}

var quayModels = [...]shipment{
	{"cat", 1.465, -16.54, 0, .465, white},
	{"trike", 1.93, -15.83, 1.30, 1.98, vec{1.26, 1.17, 1.04}},
	{"freight", -1.99, -16.04, -1.43, 1.40, vec{.72, 1.13, 1.36}},
	{"bottles", -2.13, -17.10, -.14, 1.13, white},
	{"crabs", -1.486, -17.114, math.Pi / 2, .53, vec{1, .89, .78}},
	{"kegs", -1.97, -14.85, .19, .89, white},
	{"catch", 1.585, -17.13, -1.52, .61, vec{1.19, 1.15, 1.10}},
	{"scale", 2.29, -17.07, 0, .415, vec{1.1, 1.12, 1.12}},
	{"ring", postSpacing, postZ + .245, 0, ringSize, white},
	{"gull", postSpacing, postZ, 1.61, .63, white},
}

type cargoPiece struct {
	shipment
	mesh      gfx.MeshID
	material  gfx.MaterialID
	transform mgl32.Mat4
	half      mgl32.Vec2
	height    float32
	cos, sin  float32
}

// Fit the long side in metres and put the base on its supporting surface.
func (q shipment) fit(b assets.AABB) cargoPiece {
	lo, hi := vec(b.Min), vec(b.Max)
	center := lo.Add(hi).Mul(.5)
	center[1] = lo[1]
	span := hi.Sub(lo)
	scale := q.size / max(span[0], span[1], span[2])
	span = span.Mul(scale)
	rot := mgl32.HomogRotate3DY(q.yaw)
	var base float32
	model := rot
	half := mgl32.Vec2{span[0] / 2, span[2] / 2}
	switch q.name {
	case "lantern":
		base = lanternBase
	case "crabs":
		half = mgl32.Vec2{.272, .251}
		base = 2 * crateHeight
	case "cat", "scale":
		// The boxes stay square with the kerb. Turn the cat and
		// the dial separately to face the customers in the lane.
		turn := float32(-.78)
		if q.name == "cat" {
			turn = -1.92
		}
		model = rot.Mul4(mgl32.HomogRotate3DY(turn))
		half = mgl32.Vec2{.272, .251}
		base = 2 * crateHeight
	case "catch":
		base = 2 * crateHeight
	case "ring":
		base = ringBottom
	case "gull":
		// The feet are 16% of the bird's length forward of its centre.
		// Seat the toes just below the crown of the sloping bronze cap.
		q.x += .16 * q.size * rot[0]
		q.z += .16 * q.size * rot[2]
		base = postTop - .005
	}
	pose := mgl32.Translate3D(q.x, base, q.z).Mul4(model)
	return cargoPiece{
		shipment: q, half: half, height: base + span[1],
		cos: rot[0], sin: rot[8],
		transform: pose.Mul4(mgl32.Scale3D(scale, scale, scale)).Mul4(mgl32.Translate3D(-center[0], -center[1], -center[2])),
	}
}

func cargoMesh(name string) (*assets.Mesh, error) {
	b, err := artwork.ReadFile("art/quay/" + name + ".mesh")
	if err != nil {
		return nil, err
	}
	_, m, err := assets.DecodeMesh(b, assets.DefaultLimits())
	return m, err
}

func cargoMaps(name string) (surfaces.Set, error) {
	var maps surfaces.Set
	for _, channel := range []struct {
		key string
		dst *gfx.TextureData
	}{{"color", &maps.Color}, {"mr", &maps.Packed}, {"normal", &maps.Normal}} {
		label := name + "-" + channel.key
		b, err := artwork.ReadFile("art/quay/" + label + ".tex")
		if err != nil {
			return maps, err
		}
		_, tex, err := assets.DecodeTexture(b, assets.DefaultLimits())
		if err != nil {
			return maps, fmt.Errorf("%s: %w", label, err)
		}
		*channel.dst = tex.TextureData()
		channel.dst.Label = label
	}
	return maps, nil
}

func (s *harbor) loadCargo(r *render.Renderer) error {
	for _, q := range quayModels {
		m, err := cargoMesh(q.name)
		if err != nil {
			return fmt.Errorf("quay %s: %w", q.name, err)
		}
		p := q.fit(m.Bounds)
		visible := s.cargoFits(p)
		shared := p.name == "scale" || p.name == "crabs"
		if !visible && !shared {
			continue
		}
		if err := s.uploadCargo(r, m, &p); err != nil {
			return err
		}
		if shared {
			s.marine.share(p, m)
		}
		if !visible {
			continue
		}
		if p.name == "kegs" {
			lamp, err := cargoMesh("lantern")
			if err != nil {
				return err
			}
			s.kegLamp = p.lantern(lamp.Bounds)
			if err = s.uploadCargo(r, lamp, &s.kegLamp); err != nil {
				return err
			}
		}
		s.cargo = append(s.cargo, p)
	}
	// The stall also sells these oranges when a custom palm hides the trike.
	m, err := cargoMesh("orange")
	if err != nil {
		return err
	}
	s.leafyOrange = fitFruit("orange", m.Bounds)
	return s.uploadCargo(r, m, &s.leafyOrange)
}

func (s *harbor) uploadCargo(r *render.Renderer, m *assets.Mesh, p *cargoPiece) error {
	mesh, err := m.MeshData()
	if err != nil {
		return err
	}
	mesh.Label = p.name
	if p.name == "portada" {
		portalMesh(&mesh)
	}
	if p.name == "limoeiro" {
		rootLemonTree(&mesh, p)
	}
	if p.name == "cormorant" {
		featherWeights(&mesh)
	}
	if p.name == "hortensia" {
		tintHydrangea(&mesh)
		if s.flowerStand.florets, err = r.CreateMesh(hydrangeaFlorets(&mesh)); err != nil {
			return err
		}
	}
	if p.name == "peonias" {
		if s.flowerStand.petals, err = r.CreateMesh(peonyPetals()); err != nil {
			return err
		}
	}
	if p.mesh, err = r.CreateMesh(&mesh); err != nil {
		return err
	}
	set, err := cargoMaps(p.name)
	if err != nil {
		return err
	}
	desc := gfx.MaterialDesc{
		Label: p.name, DoubleSided: true,
		Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Metallic: 1, Roughness: 1, NormalScale: .84},
	}
	if p.name == "lantern" {
		desc.Surface = lanternSurface()
		desc.Params.Emissive = lanternGlow
	}
	if p.name == "crabs" {
		desc.Params.NormalScale = 1.38
		desc.Params.Clearcoat = .065
	}
	if p.name == "scooter" || p.name == "helmet" {
		desc.Params.Clearcoat = .26
	}
	if p.name == "bica" || p.name == "regador" || p.name == "bule" || p.name == "jarra" {
		desc.Params.Clearcoat = .17
	}
	if p.name == "marujo" || p.name == "cormorant" {
		desc.Params.Sheen = .08
	}
	if p.name == "flutuador" || p.name == "escafandro" || p.name == "pargo" {
		desc.Params.Clearcoat = .105
	}
	switch p.name {
	case "limoeiro":
		desc.Wind = gfx.WindBend{Bend: .066}
		desc.Params.NormalScale = .72
	case "sino":
		// Oxidized bronze retains a diffuse lobe under the tower roof.
		desc.Params.Metallic = .66
		desc.Params.Roughness = .83
	case "balcao", "gelosia", "jacaranda", "pilastra", "gradil", "relogio":
		if !s.enhanced {
			for _, tex := range []*gfx.TextureData{&set.Color, &set.Normal, &set.Packed} {
				limitTexture(tex, 512)
			}
		}
		desc.Params.NormalScale = 1.08
		if p.name == "jacaranda" {
			desc.Params.Clearcoat = .065
		}
	case "portada":
		portalFinish(&set, s.enhanced)
		desc.Params.NormalScale = 1.23
	case "gelados":
		desc.Params.Clearcoat = .206
	case "casquinhas":
		desc.Params.NormalScale = 1.26
	case "taca":
		desc.Params.Scatter = vec{.27, .18, .106}
	case "bilha", "travessa", "galo":
		desc.Params.Clearcoat = .235
		desc.Params.NormalScale = .53
	case "uvas":
		desc.Params.Scatter = vec{.28, .081, .22}
		desc.Params.Clearcoat = .074
	case "abacaxi":
		desc.Params.NormalScale = 1.24
	case "bananas":
		desc.Params.Scatter = vec{.19, .12, .02}
	case "falena", "cattleya", "pintada":
		desc.Params.Scatter = vec{.38, .27, .29}
		desc.Params.NormalScale = .62
	case "peonias", "girassois", "margaridas":
		desc.Params.Scatter = vec{.39, .27, .183}
		desc.Params.NormalScale = .58
	}
	if p.name == "orange" {
		desc.Params.NormalScale = 2
		desc.Params.Clearcoat = .09
	}
	if s.enhanced && p.name == "trike" {
		p.material, err = s.trikePages.open(r, set, desc, vec{p.x, p.height * .5, p.z})
	} else {
		desc.Textures, err = set.Upload(r)
		if err == nil {
			p.material, err = r.CreateMaterial(&desc)
		}
	}
	return err
}

func (s *harbor) placeCargo() {
	for _, p := range s.cargo {
		s.objects = append(s.objects, gfx.Instance{Mesh: p.mesh, Material: p.material, Transform: p.transform, Color: p.tint.Vec4(1)})
		switch p.name {
		case "trike":
			s.citrus(p.shipment)
		case "freight":
			s.add(s.trap, s.canvas, white, vec{p.x, 0, p.z}, white, mgl32.HomogRotate3DY(p.yaw))
		case "ring":
			// A bronze J-hook comes out of the post through the opening.
			a := vec{p.x, ringBottom + .75*ringSize, p.z + .032}
			s.rod(vec{p.x, a[1], postZ + .105}, a, .013, s.bronze, brass)
			s.rod(a, a.Add(vec{0, .076, .041}), .013, s.bronze, brass)
		case "kegs":
			s.placeLantern(p)
		case "scale", "catch", "cat", "crabs":
			for i := range 2 {
				s.add(s.fishBox, s.wood, white, vec{p.x, float32(i) * crateHeight, p.z}, white, mgl32.HomogRotate3DY(p.yaw))
			}
		}
	}
}

// Stack two inverted fish boxes. The gaps in the end boards are handholds.
func fishCrate() *gfx.MeshData {
	p := detailMesh{&gfx.MeshData{Label: "slatted fish box", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	teal := vec{.13, .74, .76}
	for _, side := range []float32{-1, 1} {
		for _, end := range []float32{-1, 1} {
			p.block(timber, vec{.225 * side, .157, .205 * end}, vec{.026, .157, .026}, .003)
		}
		for i, tint := range []vec{teal, cream, cream, teal} {
			y := .041 + .078*float32(i)
			p.block(tint, vec{0, y, .241 * side}, vec{.25, .034, .01}, .003)
			if i == 1 {
				for _, end := range []float32{-1, 1} {
					p.block(tint, vec{.261 * side, y, .165 * end}, vec{.011, .034, .086}, .003)
				}
			} else {
				p.block(tint, vec{.261 * side, y, 0}, vec{.011, .034, .251}, .003)
			}
		}
	}
	for i := -2; i <= 2; i++ {
		p.block(cream, vec{0, crateHeight - .013, .1 * float32(i)}, vec{.272, .013, .048}, .003)
	}
	return p.MeshData
}

func (p *cargoPiece) local(x, z float32) mgl32.Vec2 {
	dx, dz := x-p.x, z-p.z
	return mgl32.Vec2{dx*p.cos - dz*p.sin, dx*p.sin + dz*p.cos}
}

// Use the footprint for both movement and a custom stage's palm beds.
func (p *cargoPiece) distance(v mgl32.Vec2) mgl32.Vec2 {
	for i := range v {
		v[i] -= max(-p.half[i], min(p.half[i], v[i]))
	}
	return v
}

func (s *harbor) cargoFits(p cargoPiece) bool {
	for i := range 2 * len(palmRows) {
		at := s.palmBase(i)
		if p.distance(p.local(at[0], at[2])).LenSqr() < bedRadius*bedRadius {
			return false
		}
	}
	return true
}

func (s *harbor) slideCargo(x, z float32) (float32, float32) {
	for i := range s.cargo {
		x, z = s.cargo[i].slide(x, z)
	}
	return x, z
}

func (p *cargoPiece) slide(x, z float32) (float32, float32) {
	v := p.local(x, z)
	d := p.distance(v)
	if d.LenSqr() >= walkRadius*walkRadius {
		return x, z
	}
	if d.LenSqr() == 0 {
		// A position inside the footprint exits through its nearest edge.
		axis := 0
		if p.half[1]-mgl32.Abs(v[1]) < p.half[0]-mgl32.Abs(v[0]) {
			axis = 1
		}
		d[axis] = p.half[axis] + walkRadius
		if v[axis] < 0 {
			d[axis] = -d[axis]
		}
		d[axis] -= v[axis]
	} else {
		d = d.Mul(walkRadius/d.Len() - 1)
	}
	x += d[0]*p.cos + d[1]*p.sin
	z += d[1]*p.cos - d[0]*p.sin
	return x, z
}

func (s *harbor) cargoRain(x, z float32) float32 {
	for i := range s.cargo {
		p := &s.cargo[i]
		v := p.local(x, z)
		if mgl32.Abs(v[0]) > p.half[0] || mgl32.Abs(v[1]) > p.half[1] {
			continue
		}
		if p.name == "kegs" {
			return kegRain(v, p.height)
		}
		if p.name == "trike" {
			if v[0] < -.23 && mgl32.Abs(v[1]) < .30 {
				if mgl32.Abs(v[0]+.575) < .105 && mgl32.Abs(v[1]) < .15 {
					return .905
				}
				return .84
			}
			if mgl32.Abs(v[0]-.55) < .15 && mgl32.Abs(v[1]) < .095 {
				return .86
			}
			return 0
		}
		if p.name == "freight" && mgl32.Abs(v[0]) < trapEnd && mgl32.Abs(v[1]) < trapRadius {
			return trapY + float32(math.Sqrt(float64(trapRadius*trapRadius-v[1]*v[1])))
		}
		if p.name == "ring" {
			// Vertical hoop. The highest point on a rain column follows
			// the circular outside edge, dropping away on both sides.
			const r = ringSize / 2
			x := v[0] / p.half[0]
			return ringBottom + r*(1+float32(math.Sqrt(float64(max(0, 1-x*x)))))
		}
		if p.name == "cat" && v.LenSqr() > .16*.16 {
			return 2 * crateHeight
		}
		if p.name == "scale" && v.LenSqr() > p.size*p.size/4 {
			return 2 * crateHeight
		}
		if p.name == "gull" {
			if v[0] < -.11 && mgl32.Abs(v[1]) < .07 {
				return p.height
			}
			if v[0]*v[0]+4*v[1]*v[1] < .23*.23 {
				return postTop + .33
			}
			return 0
		}
		if p.name == "catch" && v.LenSqr() > p.half[0]*p.half[0] {
			return 2 * crateHeight
		}
		return p.height
	}
	return 0
}
