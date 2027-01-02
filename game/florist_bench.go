package game

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

const (
	benchTop     = .426
	flowerPaving = .103
	frontRow     = .506
	// Include the overhanging petals and the entire spout in the height map.
	flowerMapScale = rainCols * rainCell / 2.0
)

type floristBench struct {
	origin          vec
	pieces          [5]cargoPiece
	florets, petals gfx.MeshID
	shelf, paving   rainCover
}

func (b *floristBench) prepare(upload func(*assets.Mesh, *cargoPiece) error) error {
	// Offsets from the middle of the slats. The two lower arrangements
	// reach the paving independently of the height of the bench.
	for i, spec := range [...]struct {
		shipment
		onPaving bool
	}{
		{shipment{"hortensia", .009, .031, 1.66, .709, white}, false},
		{shipment{"regador", .019, -.608, 1.754, .648, vec{.748, .92, .91}}, false},
		{shipment{"girassois", -.009, .687, 1.59, .715, white}, false},
		{shipment{"peonias", frontRow, .683, 1.73, .533, white}, true},
		{shipment{"margaridas", frontRow + .008, .213, 1.405, .363, white}, true},
	} {
		mesh, err := cargoMesh(spec.name)
		if err != nil {
			return fmt.Errorf("florist %s: %w", spec.name, err)
		}
		p := &b.pieces[i]
		*p = spec.fit(mesh.Bounds)
		// Both height maps run along the street. Shift the second one
		// across the slats so its 80 cm depth covers the lower flowers.
		cover, local := &b.shelf, p.transform
		if spec.onPaving {
			cover = &b.paving
			local = mgl32.Translate3D(-frontRow, 0, 0).Mul4(local)
			p.transform = mgl32.Translate3D(0, flowerPaving-benchTop, 0).Mul4(p.transform)
		}
		along := mgl32.Scale3D(flowerMapScale, 1, 1).Mul4(mgl32.HomogRotate3DY(math.Pi / 2))
		cover.cover(mesh, along.Mul4(local), 0)
		if err := upload(mesh, p); err != nil {
			return err
		}
	}
	return nil
}

func (b *floristBench) rain(x, z float32) float32 {
	if b.pieces[0].mesh == 0 {
		return 0
	}
	dx, dz := x-b.origin[0], z-b.origin[2]
	if dx < -.4 || dx > frontRow+.4 || mgl32.Abs(dz) > 1 {
		return 0
	}
	if h := b.shelf.height(flowerMapScale*dz, -dx); h > 0 || mgl32.Abs(dx) < .25 && mgl32.Abs(dz) < .935 {
		return b.origin[1] + h
	}
	if h := b.paving.height(flowerMapScale*dz, frontRow-dx); h > 0 {
		return b.origin[1] + flowerPaving - benchTop + h
	}
	return 0
}

// Keep the cream glaze of the pot while bringing out the blue and
// lilac florets in direct sun. The LODs share these vertices.
func tintHydrangea(m *gfx.MeshData) {
	stride := m.Format.Floats()
	verts := make([]float32, 0, len(m.Vertices)/stride*gfx.MeshExtraVertexFloats)
	for i := 0; i < len(m.Vertices); i += stride {
		v := m.Vertices[i : i+stride]
		bloom := ease((v[1] - .225) / .071)
		shade := blend(vec{.29, .32, .68}, vec{.54, .314, .727}, ease((v[2]+.062)*6))
		tint := blend(white, shade, bloom)
		verts = append(verts, v...)
		verts = append(verts, 0, 0, tint[0], tint[1], tint[2], 1)
	}
	m.Vertices = verts
	m.Format = gfx.MeshPosNormalUVTangentUV1Color
}
