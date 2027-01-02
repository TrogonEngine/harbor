package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
)

// Normalise the longest horizontal dimension to a metre and put the
// origin under the middle of the mesh. Ledges run along Z in the GLB.
type beachProp struct {
	mesh gfx.MeshID
	mat  gfx.MaterialID
	unit mgl32.Mat4
}

func beachBasis(b assets.AABB) mgl32.Mat4 {
	lo, hi := vec(b.Min), vec(b.Max)
	mid := lo.Add(hi).Mul(.5)
	size := hi.Sub(lo)
	inv := 1 / max(size[0], size[2])
	unit := mgl32.Scale3D(inv, inv, inv).Mul4(mgl32.Translate3D(-mid[0], -lo[1], -mid[2]))
	if size[2] > size[0] {
		unit = mgl32.HomogRotate3DY(math.Pi / 2).Mul4(unit)
	}
	return unit
}

func (s *harbor) loadBeachProps(r *render.Renderer) error {
	rock, err := scan("seaside_rock")
	if err != nil {
		return err
	}
	limitTexture(&rock.Packed, 1024)
	limitTexture(&rock.Color, 1024)
	shoreline, err := rock.Upload(r)
	if err != nil {
		return err
	}
	for _, spec := range []struct {
		name  string
		rough float32
		dst   *beachProp
	}{{"canoa", .71, &s.canoe}, {"costao", .88, &s.granite}, {"laje", 1, &s.ledge}, {"recife", .98, &s.reef}} {
		src, err := cargoMesh(spec.name)
		if err != nil {
			return err
		}
		data, err := src.MeshData()
		if err != nil {
			return err
		}
		data.Label = spec.name
		id, err := r.CreateMesh(&data)
		if err != nil {
			return err
		}
		desc := gfx.MaterialDesc{Label: spec.name, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: spec.rough}}
		if spec.dst != &s.canoe {
			// A shared world-space scan keeps individual grains at the
			// same scale on the cliff, broken slabs and smaller fragments.
			desc.Textures = shoreline
			desc.Surface = marineStone()
			desc.Params.NormalScale = .93
			desc.Params.Roughness = 1
		} else {
			tex, err := quayTexture(spec.name + "-color")
			if err != nil {
				return err
			}
			desc.Textures.BaseColor, err = r.UploadTexture(&tex)
			if err != nil {
				return err
			}
		}
		mat, err := r.CreateMaterial(&desc)
		if err != nil {
			return err
		}
		*spec.dst = beachProp{id, mat, beachBasis(src.Bounds)}
		if spec.dst == &s.ledge || spec.dst == &s.reef {
			s.bakeReef(id, src)
		}
	}
	s.locateBreakers()
	return nil
}

const (
	canoeX      = -13.47
	canoeZ      = -19.99
	canoeLength = 4.2
	canoeYaw    = -.124
)

// A hauled-out canoe rests on the slope, unlike the floating skiff.
// Sample both ends of the keel so the pitched hull meets the sand even
// where the interior of the beach has been sculpted in Studio.
func (s *harbor) beachCanoe() {
	if len(s.shelves) == 0 {
		return
	}
	sn, cs := math.Sincos(canoeYaw)
	const half = 1.36
	dx, dz := half*float32(cs), -half*float32(sn)
	lo := s.seabed(canoeX-dx, canoeZ-dz)
	hi := s.seabed(canoeX+dx, canoeZ+dz)
	y := s.seabed(canoeX, canoeZ)
	if y < seaLevel {
		return
	}
	pitch := float32(math.Atan2(float64(hi-lo), 2*half))
	rot := mgl32.HomogRotate3DY(canoeYaw).Mul4(mgl32.HomogRotate3DZ(pitch)).Mul4(mgl32.HomogRotate3DX(-.15))
	s.add(s.canoe.mesh, s.canoe.mat, white, vec{canoeX, y - .092, canoeZ}, white.Mul(canoeLength), rot.Mul4(s.canoe.unit))
}

// Project the tops of the dense rock meshes once, while their vertices
// are still available. Store relief above the sand, not absolute depth,
// so the gaps and the edges interpolate back to the original beach.
func (s *harbor) bakeReef(id gfx.MeshID, src *assets.Mesh) {
	a := &s.reefBed
	if a.cols == 0 {
		*a = shelf{x: -30, z: -40, step: .125, cols: 481, rows: 169}
		a.heights = make([]float32, a.rows*a.cols)
	}
	s.inshoreRocks(func(piece beachProp, pos, _ vec, model mgl32.Mat4) {
		if piece.mesh != id {
			return
		}
		for i := range int(src.VertexCount) {
			p := model.Mul4x1(vec(src.Position(i)).Vec4(1)).Vec3().Add(pos)
			x, z := int((p[0]-a.x)/a.step+.5), int((p[2]-a.z)/a.step+.5)
			if x < 0 || x >= a.cols || z < 0 || z >= a.rows {
				continue
			}
			k := z*a.cols + x
			floor := s.seabed(a.x+float32(x)*a.step, a.z+float32(z)*a.step)
			a.heights[k] = max(a.heights[k], p[1]-floor)
		}
	})
}

func (s *harbor) waveBed(x, z float32) float32 {
	bed := s.seabed(x, z)
	// The separate solid mask blocks phase propagation. Keep the
	// visible mesh continuous up to the actual triangle intersection.
	if s.reefBed.cols > 0 {
		bed += min(max(0, seaLevel-.035-bed), max(0, s.reefBed.heightAt(x, z)))
	}
	return bed
}

// A wet margin catches the sun where spray drains from the ledges.
// Below the waterline the specular interface belongs to the sea.
func marineStone() *gfx.SurfaceGraph {
	g := &gfx.SurfaceGraph{Triplanar: true, UVScale: .59, OceanCaustics: true, Outputs: make(map[string]int)}
	op := func(name string, args ...int) int {
		g.Nodes = append(g.Nodes, gfx.PixelNode{Op: name, Inputs: args})
		return len(g.Nodes)
	}
	k := func(v float32) int { i := op("parameter"); g.Nodes[i-1].Value = v; return i }
	mul := func(a, b int) int { return op("multiply", a, b) }
	add := func(a, b int) int { return op("add", a, b) }
	x, y, z := op("world_x"), op("world_y"), op("world_z")
	stain := op("noise", mul(x, k(3.13)), mul(z, k(4.72)))
	level := add(add(y, k(-seaLevel-.043)), mul(stain, k(.087)))
	dry := op("smoothstep", mul(level, k(3.9)))
	under := op("smoothstep", mul(level, k(-9)))
	g.Outputs["roughness"] = mul(op("roughness_map"), add(k(.57), add(mul(dry, k(.41)), mul(under, k(.62)))))
	fleck := op("noise", mul(x, k(17)), mul(z, k(23)))
	moss := mul(under, mul(stain, fleck))
	brightness := add(k(.66), add(mul(dry, k(.46)), mul(fleck, k(.31))))
	for i, c := range []string{"red", "green", "blue"} {
		pigment := add(k(vec{1.37, 1.4, 1.47}[i]), mul(moss, k(vec{-.46, .29, -.24}[i])))
		g.Outputs[c] = mul(mul(op("base_"+c[:1]), pigment), brightness)
	}
	return g
}
