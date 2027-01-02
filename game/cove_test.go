package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestVillageOnLand(t *testing.T) {
	var s harbor
	parts := s.islands()
	for i, shelf := range s.shelves {
		if shelf.step != villageStep {
			continue
		}
		terrain := parts[i]
		// An open edge under a shallow wave exposes the sky behind
		// the last row of bed triangles. Count edges used by one face.
		edges := make(map[[2]uint32]int)
		for j := 0; j < len(terrain.Indices); j += 3 {
			tri := terrain.Indices[j : j+3]
			for k, u := range tri {
				v := tri[(k+1)%3]
				edges[[2]uint32{min(u, v), max(u, v)}]++
			}
		}
		for pair, count := range edges {
			if count != 1 {
				continue
			}
			for _, id := range pair {
				p := terrain.Vertices[int(id)*terrain.Format.Floats():]
				if mgl32.Abs(p[0]) < 28 && p[2]+coastZ < -18 && p[2]+coastZ > -45 && p[1] > seaLevel-2.44 {
					t.Fatalf("exposed seafloor edge at (%.2f, %.2f, %.2f)", p[0], p[1], p[2]+coastZ)
				}
			}
		}
		before := len(terrain.Indices)
		shore := splitStrand(terrain)
		if len(shore.Indices) == 0 || before != len(terrain.Indices)+len(shore.Indices) {
			t.Fatal("lost terrain faces")
		}
		count := len(shore.Indices)
		soft := takeSand(shore, "footprints", true)
		if len(soft.Indices) == 0 || len(soft.Indices)+len(shore.Indices) != count || len(soft.Indices) > 18000 {
			t.Fatal("invalid active sand region", len(soft.Indices)/3)
		}
		t.Log(len(soft.Indices)/3, "deformable base triangles")
		oldCount := len(shore.Indices)
		shelf.tideDebris(shore)
		if added := len(shore.Indices) - oldCount; added <= 0 || added > 24000 || added%18 != 0 {
			t.Fatal("unexpected shell index count", added)
		}
		for _, k := range shore.Indices {
			if int(k) >= len(shore.Vertices)/shore.Format.Floats() {
				t.Fatal("bad strand vertex", k)
			}
		}
	}
	// Both former inlets have to be part of the same dry patch as the
	// market. The paving and shop floors must not be covered by soil.
	for z := float32(-16); z <= 27; z += .25 {
		for x := float32(-22); x <= 22; x += .25 {
			ground := s.seabed(x, z)
			if ground <= seaLevel+.06 {
				t.Fatalf("water behind village at %.2f %.2f: %.3f", x, z, ground)
			}
			if mgl32.Abs(x) < 2.5 && ground >= roadY(x, z)-.025 {
				t.Fatal("soil across street", x, z, ground)
			}
		}
	}
	// Require clearance over the whole moving hull instead of the old
	// artificial channel that extended all the way up to the street.
	for z := float32(skiffZ - 1.22); z <= skiffZ+1.22; z += .14 {
		for x := float32(skiffX - 2); x <= skiffX+2; x += .14 {
			if s.seabed(x, z) > seaLevel-.55 {
				t.Fatal("insufficient draft for skiff", x, z)
			}
		}
	}
	for _, v := range []string{"enseada", "praia", "costa", "canoa", "costao", "recife"} {
		if err := s.selectView(v); err != nil {
			t.Fatal(err)
		}
		eye, aim := s.cameraPose()
		if eye[1] < s.seabed(eye[0], eye[2])+.25 || aim.Len() < 1 {
			t.Fatal("buried camera", v)
		}
	}
}

func TestBeachWalk(t *testing.T) {
	var s harbor
	s.islands()
	for _, q := range quayModels {
		m, err := cargoMesh(q.name)
		if err != nil {
			t.Fatal(err)
		}
		s.cargo = append(s.cargo, q.fit(m.Bounds))
	}
	for _, dir := range []float32{-1, 1} {
		s.x, s.z = 0, startZ
		for range 550 {
			s.move(0, -.054)
		}
		prev, _ := s.cameraPose()
		for range 350 {
			s.move(.054*dir, 0)
			p, _ := s.cameraPose()
			if p.Sub(prev).Len() > .11 || p[1] < s.seabed(p[0], p[2])+1.4 {
				t.Fatal("beach camera discontinuity", prev, p)
			}
			if mgl32.Abs(s.x) > 6.4 && mgl32.Abs(s.rainHeight(s.x, s.z)-s.seabed(s.x, s.z)) > .001 {
				t.Fatal("rain misses the beach", s.x, s.z)
			}
			prev = p
		}
		if dir*s.x != beachEnd {
			t.Fatal("beach inaccessible", dir, s.x, s.z)
		}
		for range 337 {
			s.move(-.054*dir, 0)
		}
		for range 530 {
			s.move(0, .054)
		}
		if s.z < startZ-.2 {
			t.Fatal("cannot get back to square", dir, s.x, s.z)
		}
	}
	if err := s.startWalk("orla"); err != nil {
		t.Fatal(err)
	}
	for tick := 0; tick <= s.auto.ticks; tick++ {
		p := orlaPose(float32(tick) / float32(s.auto.ticks))
		x, z := beachMove(p.x, p.z, 0, 0)
		if x != p.x || z != p.z {
			t.Fatal("tour leaves playable area", p, x, z)
		}
		if nx, nz := s.slideCargo(x, z); mgl32.Abs(nx-x)+mgl32.Abs(nz-z) > .001 {
			t.Fatal("tour intersects cargo", x, z)
		}
	}
}

func TestBeachProps(t *testing.T) {
	var s harbor
	s.islands()
	for _, name := range []string{"canoa", "costao"} {
		m, err := cargoMesh(name)
		if err != nil {
			t.Fatal(err)
		}
		tex, err := quayTexture(name + "-color")
		if err != nil {
			t.Fatal(err)
		}
		if tex.Width != 1024 || tex.Height != 1024 || len(tex.Mips) != 11 || tex.Format != gfx.FormatBC7RGBAUnormSRGB {
			t.Fatal("incomplete texture", name)
		}
		if len(m.LODs) < 2 || m.IndexCount()/3 > 5500 {
			t.Fatal("invalid detail levels", name)
		}
		t.Log(name, m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels", tex.Width, "px")
		if name == "canoa" {
			s.canoe = beachProp{1, 2, beachBasis(m.Bounds)}
			s.beachCanoe()
			if len(s.objects) != 1 {
				t.Fatal("canoe missing")
			}
			tr := s.objects[0].Transform
			if mgl32.Abs(tr.Col(0).Len()*(m.Bounds.Max[0]-m.Bounds.Min[0])-canoeLength) > .001 {
				t.Fatal("incorrect canoe size")
			}
			low := float32(10)
			for i := range int(m.VertexCount) {
				p := tr.Mul4x1(vec(m.Position(i)).Vec4(1))
				low = min(low, p[1]-s.seabed(p[0], p[2]))
			}
			t.Logf("lowest point relative to sand %.3f m", low)
			if low > 0 || low < -.28 {
				t.Fatal("canoe keel off the beach", low)
			}
		}
	}
}

func TestBeachFootprints(t *testing.T) {
	var s harbor
	s.islands()
	s.softBeach = 1
	s.haulMarks()
	initial := s.prints.serial
	if initial <= 12 {
		t.Fatal("no impressions near the canoe")
	}
	if err := s.startWalk("pegadas"); err != nil {
		t.Fatal(err)
	}
	for range 480 {
		s.walk(&core.InputSnapshot{})
	}
	steps := s.prints.history[initial:]
	if len(steps) != 14 {
		t.Fatal("walking contacts", len(steps))
	}
	for i, step := range steps {
		if step.Shape != gfx.TrailFoot || step.From != step.To || step.Depth < .021 || step.Depth > .044 || step.Rim <= 0 || step.From[1] != s.seabed(step.From[0], step.From[2]) {
			t.Fatalf("invalid foot contact %d %+v", i, step)
		}
		if i > 0 {
			d := step.From.Sub(steps[i-1].From)
			if d[0] < .55 || d[0] > .64 || mgl32.Abs(d[2]) < .14 {
				t.Fatal("spacing", i, d)
			}
		}
	}
	t.Logf("%d steps. First press %.1f mm, rim %.1f mm", len(steps), 1000*steps[0].Depth, 1000*steps[0].Rim)
	var p gfx.FramePacket
	s.layTracks(&p)
	for range 45 {
		s.walk(&core.InputSnapshot{})
	}
	if s.prints.serial != uint64(len(p.TrailStamps)) {
		t.Fatal("stationary player added steps")
	}
	s.x, s.z = 0, -17
	for range 55 {
		s.walkSand(-.05, -17)
	}
	s.walkSand(-12, -18)
	if s.prints.serial != uint64(len(p.TrailStamps)) {
		t.Fatal("paving or teleport left a mark")
	}
	for range 280 {
		s.printFoot(-12, -18.41, 0, 1)
	}
	if len(s.prints.history) > 128 {
		t.Fatal("unbounded stamp list")
	}
	for i, v := range s.prints.history {
		if i > 0 && v.Serial != s.prints.history[i-1].Serial+1 {
			t.Fatal("broken contact sequence")
		}
	}
	s.haulMarks()
	if s.prints.reset == p.Trails.Reset || s.prints.serial != initial {
		t.Fatal("marks not cleared on reset")
	}
}

func TestBeachShoals(t *testing.T) {
	var s harbor
	s.islands()
	for _, x := range []float32{-22, -17, -12, 12, 17, 22} {
		line := beachLine(x)
		depth := func(r float32) float32 { return seaLevel - s.seabed(x, line-r) }
		for r := float32(.75); r <= 9; r += .25 {
			if step := depth(r) - depth(r-.25); step > .081 || step < -.023 {
				t.Fatalf("sudden change %.3f m at x %.2f, %.2f m from shore", step, x, r)
			}
		}
		t.Logf("x %.1f, depth at 5 m and 9 m = %.2f and %.2f m", x, depth(5), depth(9))
		if depth(5) < .28 || depth(5) > .73 || depth(9) < .65 || depth(9) > 1.38 {
			t.Error("missing sand shelf", x)
		}
	}
}

func TestBeachReef(t *testing.T) {
	var s harbor
	s.islands()
	for _, name := range []string{"laje", "recife", "salsa", "leque", "clusia"} {
		m, err := cargoMesh(name)
		if err != nil {
			t.Fatal(err)
		}
		maps, err := cargoMaps(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, tex := range []gfx.TextureData{maps.Color, maps.Normal, maps.Packed} {
			if tex.Width != 1024 || tex.Height != 1024 || len(tex.Mips) != 11 {
				t.Fatal("incomplete reef texture", name)
			}
		}
		if len(m.LODs) < 2 || m.IndexCount()/3 > 7000 {
			t.Fatal("invalid reef mesh", name)
		}
		t.Log(name, m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
		switch name {
		case "laje":
			s.ledge = beachProp{1, 1, beachBasis(m.Bounds)}
			s.bakeReef(1, m)
		case "recife":
			s.reef = beachProp{2, 2, beachBasis(m.Bounds)}
			s.bakeReef(2, m)
		default:
			tree := treeModel{mesh: 3, material: 3, base: treeFoot(m), height: m.Bounds.Max[1] - m.Bounds.Min[1]}
			s.plantUnderstory(tree, map[string][]understorySite{"leque": beachFans, "salsa": beachVines, "clusia": beachClusia}[name])
		}
	}
	t.Log(len(s.tropical), "new plants")
	if len(s.tropical) < 20 {
		t.Fatal("missing strand plants")
	}
	s.beachRocks()
	raised := 0
	for j := range s.reefBed.rows {
		for i := range s.reefBed.cols {
			x, z := s.reefBed.x+float32(i)*s.reefBed.step, s.reefBed.z+float32(j)*s.reefBed.step
			sand, bed := s.seabed(x, z), s.waveBed(x, z)
			if bed < sand || (mgl32.Abs(x) < 6.8 && bed != sand) || (bed > sand && bed > seaLevel-.034) {
				t.Fatal("unexpected reef relief", x, z, sand, bed)
			}
			if bed > sand+.08 {
				raised++
			}
		}
	}
	if raised < 500 {
		t.Fatal("reef missing from refraction depth field", raised)
	}
	t.Log(raised, "wave bed samples above the sand")
	submerged, emergent := 0, 0
	for _, name := range []string{"laje", "recife"} {
		m, err := cargoMesh(name)
		if err != nil {
			t.Fatal(err)
		}
		id := s.ledge.mesh
		if name == "recife" {
			id = s.reef.mesh
		}
		for _, obj := range s.objects {
			if obj.Mesh != id {
				continue
			}
			low, top := float32(10), float32(-10)
			for i := range int(m.VertexCount) {
				v := obj.Transform.Mul4x1(vec(m.Position(i)).Vec4(1))
				if mgl32.Abs(v[0]) < 6.8 {
					t.Fatal("rock in channel", v)
				}
				low = min(low, v[1]-s.seabed(v[0], v[2]))
				top = max(top, v[1])
			}
			if low > 0 {
				t.Fatal("floating rock", name, low)
			}
			if top < seaLevel {
				submerged++
			} else {
				emergent++
			}
		}
	}
	t.Log(submerged, "submerged,", emergent, "breaking the surface")
	if submerged < 40 || emergent < 2 || submerged < 2*emergent {
		t.Fatal("unexpected rock distribution")
	}
}

func TestBeachLightAndGrade(t *testing.T) {
	if !tidalSurface().OceanCaustics {
		t.Fatal("sand must receive refracted sunlight")
	}
	var s harbor
	s.islands()
	last := float32(10)
	for i := -12; i <= 100; i++ {
		y := float32(seaLevel) - float32(i)*.01
		c := beachColor(12, y, -22, 1, 0, 0, vec{}).Mul(beachExposure(y))
		if c.Len() > last+.001 {
			t.Fatalf("submerged sand gaining brightness at y %.2f", y)
		}
		last = c.Len()
	}
	for z := float32(-29); z <= -20; z += .25 {
		for x := float32(-12); x <= 12; x += .125 {
			dx := s.seabed(x+.125, z) - s.seabed(x, z)
			if mgl32.Abs(dx) > .057 {
				t.Fatalf("bank cut at %.2f %.2f, delta %.3f", x, z, dx)
			}
		}
	}
}
