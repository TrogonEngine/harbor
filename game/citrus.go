package game

import (
	"math"
	"math/rand/v2"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

// A flattened fruit with a shallow dimple at either pole. Keep a narrow
// opening at each pole so even the smallest rings have a tangent frame.
func marketOrange() *gfx.MeshData {
	m := &gfx.MeshData{Label: "orange", Format: gfx.MeshPosNormalUVTangentUV1Color}
	coloredPatch(m, 16, 12, func(u, v float32) (vec, vec) {
		a := float64(u) * 2 * math.Pi
		sn, cs := math.Sincos(a)
		y, r := math.Sincos((float64(v) - .5) * 3.132)
		groove := math.Cos(7*a) * y * y
		dimple := math.Exp(-18 * r * r)
		y *= .96 - .115*dimple
		r *= 1 + .016*groove + .012*math.Sin(3*a)
		p := vec{float32(r * cs), float32(y), -float32(r * sn)}
		blush := float32(.89 + .17*y + .085*cs*r + .045*groove)
		return p, vec{1, blush, .85}.Mul(1 - .34*float32(dimple))
	})
	return m
}

// Fit the imported fruit by its equator. The stem and leaf above it
// must not change the pitch of the surrounding layers.
func fitFruit(name string, b assets.AABB) cargoPiece {
	p := cargoPiece{shipment: shipment{name: name}}
	lo, hi := vec(b.Min), vec(b.Max)
	scale := 2 / max(hi[0]-lo[0], hi[2]-lo[2])
	center := lo.Add(hi).Mul(.5)
	center[1] = lo[1] + .94/scale
	p.transform = mgl32.Scale3D(scale, scale, scale).Mul4(mgl32.Translate3D(-center[0], -center[1], -center[2]))
	return p
}

// Seed the oil glands once per scene, independent of the placement RNG.
// The same small tile supplies roughness and fine relief at the stall and on the trike.
func citrusMaterial(r *render.Renderer) (gfx.MaterialID, error) {
	const n = 128
	pixels := make([]byte, n*n*4)
	rng := rand.New(rand.NewPCG(23, 61))
	for i := range n * n {
		c := byte(245 + rng.IntN(11))
		if rng.IntN(6) == 0 {
			c -= 37
		}
		pixels[4*i], pixels[4*i+1], pixels[4*i+2], pixels[4*i+3] = c, c, c, 255
	}
	set, err := relief("citrus peel", n, pixels, 1.45, .48)
	if err != nil {
		return 0, err
	}
	maps, err := set.Upload(r)
	if err != nil {
		return 0, err
	}
	return r.CreateMaterial(&gfx.MaterialDesc{Label: "citrus", DoubleSided: true, Textures: maps,
		Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: 1, NormalScale: .85, Clearcoat: .09}})
}

func (s *harbor) orange(tint, pos vec, r float32, rot mgl32.Mat4, sprig bool) {
	if sprig {
		s.putStock(&s.leafyOrange, pos, white, rot.Mul4(mgl32.Scale3D(r, r, r)))
		return
	}
	s.add(s.orangeMesh, s.rind, tint, pos, white.Mul(r), rot)
}

// The top five oranges form a small uneven mound above the two packed
// layers. Offsetting each layer by half the pitch gives four contacts.
func (s *harbor) citrus(q shipment) {
	// An inverted slatted box fills the 35 cm below the fruit. Its
	// runners sit on the metal bed and its top boards meet the first row.
	rot := mgl32.HomogRotate3DY(q.yaw)
	world := func(local vec) vec { return rot.Mat3().Mul3x1(local).Add(vec{q.x, 0, q.z}) }
	s.add(s.fishBox, s.wood, white, world(vec{-.575, .323, -.002}), vec{1.20, .348 / crateHeight, 1.09}, rot)
	rng := rand.New(rand.NewPCG(117, 8))
	for layer := range 3 {
		for i := range 6 - layer {
			for j := range 5 - layer {
				if layer == 2 && (i == 0 || i == 3 || (i == 1 && j == 2)) {
					continue
				}
				u, v := float32(i)+.5*float32(layer), float32(j)+.5*float32(layer)
				at := vec{-.835 + .104*u, .716 + .070*float32(layer), -.21 + .104*v}
				for axis := range 3 {
					at[axis] += .004 * (rng.Float32() - .5)
				}
				pos := world(at)
				r := .051 + .003*rng.Float32()
				col := vec{1, .182 + .16*rng.Float32(), .012}
				pose := mgl32.HomogRotate3DY(2 * math.Pi * rng.Float32()).Mul4(mgl32.HomogRotate3DX(.96 * (rng.Float32() - .5)))
				sprig := (i+j)%2 == 0 && (layer == 2 || layer == 1 && (i == 0 || i == 4))
				s.orange(col, pos, r, pose, sprig)
			}
		}
	}
}
