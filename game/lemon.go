package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const (
	lemonX      = -5.159
	lemonZ      = 13.618
	lemonHeight = 1.52
	// The lip of the planter sits just below this point in the source GLB.
	lemonSoil = .332
)

type lemonTree struct {
	cargoPiece
	shelter rainCover
}

func (tree *lemonTree) prepare(upload func(*assets.Mesh, *cargoPiece) error) error {
	m, err := cargoMesh("limoeiro")
	if err != nil {
		return err
	}
	span := vec(m.Bounds.Max).Sub(vec(m.Bounds.Min))
	size := lemonHeight * max(span[0], span[1], span[2]) / span[1]
	tree.cargoPiece = shipment{name: "limoeiro", size: size, x: lemonX, z: lemonZ, yaw: 2.08, tint: white}.fit(m.Bounds)
	// Keep the rain grid aligned with the long branches, in metres.
	local := shipment{size: size}.fit(m.Bounds)
	tree.shelter.cover(m, local.transform, 0)
	return upload(m, &tree.cargoPiece)
}

func (tree *lemonTree) rain(x, z float32) float32 {
	if tree.mesh == 0 || mgl32.Abs(x-tree.x) > 1 || mgl32.Abs(z-tree.z) > 1 {
		return 0
	}
	local := tree.local(x, z)
	return tree.shelter.height(local[0], local[1])
}

// Wind bend uses positive local height. Put its origin at the soil line
// without disturbing the pot's world position or the texture coordinates.
func rootLemonTree(mesh *gfx.MeshData, p *cargoPiece) {
	for i := 1; i < len(mesh.Vertices); i += mesh.Format.Floats() {
		mesh.Vertices[i] -= lemonSoil
	}
	shift := func(clusters []gfx.Meshlet) {
		for i := range clusters {
			clusters[i].Center[1] -= lemonSoil
			clusters[i].ConeApex[1] -= lemonSoil
		}
	}
	shift(mesh.Meshlets)
	for _, lod := range mesh.LODs {
		shift(lod.Meshlets)
	}
	p.transform = p.transform.Mul4(mgl32.Translate3D(0, lemonSoil, 0))
}
