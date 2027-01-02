package game

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestProduceRack(t *testing.T) {
	rack, cards, cloth := produceRack(), produceCards(), produceRunner()
	if len(rack.Indices) == 0 || len(cloth.LODs) == 0 || len(cards.Indices) != 18 {
		t.Fatal("missing rack or labels")
	}
	var s harbor
	meshes := map[gfx.MeshID]*assets.Mesh{}
	names := map[gfx.MeshID]string{}
	if err := s.stock.load(func(m *assets.Mesh, p *cargoPiece) error {
		p.mesh = gfx.MeshID(len(meshes) + 1)
		meshes[p.mesh] = m
		names[p.mesh] = p.name
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s.produceShelf(func(d, y, u float32) vec { return vec{-d, y, u - .55} })
	count := 0
	for _, obj := range s.objects {
		m := meshes[obj.Mesh]
		if m == nil {
			continue
		}
		low, high := vec{10, 10, 10}, vec{-10, -10, -10}
		for i := 0; i < int(m.VertexCount); i++ {
			pt := obj.Transform.Mul4x1(vec(m.Position(i)).Vec4(1)).Vec3()
			for k := range pt {
				low[k] = min(low[k], pt[k])
				high[k] = max(high[k], pt[k])
			}
		}
		count++
		t.Log(names[obj.Mesh], low, high)
		if mgl32.Abs(low[1]-shelfTop) > .0002 || low[0] < -.39 || high[0] > -.074 || low[2] < -.94 || high[2] > .94 {
			t.Error("fruit outside the shelf", names[obj.Mesh], low, high)
		}
	}
	if count != 8 {
		t.Fatal("expected eight fruit models", count)
	}
}

func TestProduceCamera(t *testing.T) {
	stage := harborstage.Default()
	shift := vec{.21, .29, -.34}
	stage.Shops[7] = vec(stage.Shops[7]).Add(shift)
	var s harbor
	for _, name := range []string{"orchard", "quitanda", "abacaxi", "bananas", "uvas", "safra"} {
		s.stage = nil
		if err := s.selectView(name); err != nil {
			t.Fatal(err)
		}
		eye, aim := s.cameraPose()
		s.stage = &stage
		moved, dir := s.cameraPose()
		if moved.Sub(eye).Sub(shift).Len() > .0001 || dir.Sub(aim).Len() > .0001 {
			t.Fatal("shop shift", name)
		}
	}
	s.stage = nil
	start, dir := s.cameraPose()
	prev := start
	for i := 1; i <= 720; i++ {
		s.seconds = float32(i) / 60
		eye, aim := s.cameraPose()
		if math.IsNaN(float64(aim.Len())) || aim[0] < .50 || eye.Sub(prev).Len() > .013 {
			t.Fatal("discontinuous produce view", i, eye, aim)
		}
		along := eye[2] - (-3 + .55 + fruitOffset)
		if i == 180 && along > -.67 || i == 540 && along < .67 || i == 360 && eye[0] < 4.79 {
			t.Fatal("missed shelf position", i)
		}
		if i == 720 && (eye.Sub(start).Len() > .0001 || aim.Sub(dir).Len() > .0001) {
			t.Fatal("open loop")
		}
		prev = eye
	}
}

func TestProduceLightClearsShelf(t *testing.T) {
	h := harbor{shops: [4]gfx.MaterialID{1, 2, 3, 4}, market: [4]gfx.MaterialID{5, 6, 7, 8}}
	h.populate()
	light := h.lights[h.stops[1].window]
	if light.Type != gfx.LightRect || !light.Shadows || light.Direction[1] >= 0 || light.Position[1]-.5*light.Height-walkLevel(-3, false) < shelfTop+.42 || mgl32.Abs(light.Position[2]-(-3+.55+fruitOffset)) > .001 {
		t.Fatal("fruit inside the window emitter", light)
	}
}
