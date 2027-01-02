package game

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/scene/landform"
)

const coastCellSize = 16

type shoreStream struct {
	radius int
	source *render.AsyncCells
	stream *render.WorldStream
	stats  render.WorldStreamStats
}

func (s *shoreStream) close() {
	if s.stream != nil {
		s.stream.Close()
	}
	if s.source != nil {
		s.source.Close()
	}
	*s = shoreStream{}
}

func (s *harbor) streamCoast(r *render.Renderer) error {
	// Snapshot handles and the read-only height fields. Worker closures never
	// access a moving camera, a packet or the renderer.
	coast := &harbor{stage: s.stage, shelves: s.shelves, plants: s.plants, branch: s.branch, outcrop: s.outcrop, slate: s.slate}
	src, err := render.NewAsyncCells(4, coast.understory)
	if err != nil {
		return err
	}
	radius := 3
	if s.stage != nil {
		radius = s.stage.ShoreRadius
	}
	side := 1 + 2*radius
	w, err := r.NewWorldStream(render.WorldStreamConfig{Size: coastCellSize, Polls: 12, Capacity: side * side}, src)
	if err != nil {
		src.Close()
		return err
	}
	s.coastDetail = shoreStream{radius: radius, source: src, stream: w}
	return nil
}

func (s *harbor) understory(ctx context.Context, k render.WorldKey) ([]gfx.Instance, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if k.Z > -3 || k.Z < -6 || k.X < -4 || k.X > 3 {
		return nil, nil
	}
	// Shrubs favour sheltered ledges. Lower shores receive tumbled rock
	// instead. Buried roots overlap the terrain even on inclined faces.
	cfg := landform.Scatter{Seed: 7041, Size: coastCellSize, Divisions: 10, MinHeight: seaLevel - .24, MaxHeight: 3.7, MinUp: .61, Density: .69}
	if s.stage != nil {
		cfg.Density = s.stage.Vegetation
		if cfg.Density == 0 {
			return nil, nil
		}
	}
	var parts harbor
	err := cfg.Cell(k.X, k.Z, s.seabed, func(site landform.Site) {
		x, z := site.X+float32(k.X)*coastCellSize, site.Z+float32(k.Z)*coastCellSize
		if x > 14.6 && x < 18.6 && z > -58.6 && z < -54.1 {
			return
		}
		pos := vec{site.X, site.Y - .075, site.Z}
		size := .25 + site.Variation*.43
		if site.Y < seaLevel+.46 || site.Up < .72 {
			parts.add(s.outcrop, s.slate, vec{.39, .37, .336}.Mul(.58+site.Variation*.38), pos, vec{.82, .49, .69}.Mul(size), mgl32.HomogRotate3DY(site.Yaw))
		} else if coastNoise(x*.25, z*.18) > .04 {
			// The distant shoreline keeps its crossed, masked branches.
			for j := range 4 {
				a := site.Yaw + float32(j)*2.4
				rot := mgl32.HomogRotate3DY(a).Mul4(mgl32.HomogRotate3DX(.17*float32(j) - .18))
				parts.add(s.branch, s.plants[1], white.Mul(.83+float32(j)*.11), pos, vec{1.05, .87 + float32(j%2)*.18, 1}.Mul(size), rot)
			}
		}
	})
	if err != nil {
		return nil, err
	}
	return parts.objects, ctx.Err()
}

func (s *shoreStream) append(p *gfx.FramePacket, eye vec, wait bool) error {
	if s.stream == nil {
		return nil
	}
	// The bay is always in front of the promenade. Snap to the focus
	// cell to avoid replanning on every sub-metre camera step.
	snap := func(x float32) float64 { return math.Floor(float64(x)/coastCellSize) * coastCellSize }
	focus := []render.WorldFocus{{Position: [3]float64{snap(eye[0]), 0, snap(eye[2] - 55)}, Radius: s.radius}}
	start := time.Now()
	for {
		stats, err := s.stream.Update(focus, 1)
		if err != nil {
			return err
		}
		s.stats = stats
		if !wait || stats.Pending == 0 {
			break
		}
		if time.Since(start) > 5*time.Second {
			return errors.New("shore cells did not settle")
		}
		time.Sleep(time.Millisecond)
	}
	_, err := s.stream.Append(p, [3]float64{}, nil)
	return err
}
