package game

import (
	"bytes"
	"testing"

	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/platform"
	"github.com/trogonengine/trogon/graphics/render"
)

func TestWalkLane(t *testing.T) {
	h := harbor{z: startZ}
	a := core.NewApp()
	err := a.AddSystem(core.FixedUpdate, core.System{Name: "walk", ReadsRes: core.Types(core.T[*core.InputSnapshot]()), Run: func(c *core.SystemCtx) { h.walk(c.MustResource[*core.InputSnapshot]()) }})
	if err != nil {
		t.Fatal(err)
	}
	if err = a.Start(); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown()
	key := func(k uint16, down bool) {
		ev := core.InputEvent{Kind: core.InputPress, Device: core.DeviceKeyboard, Code: k}
		if !down {
			ev.Kind = core.InputRelease
		}
		if !a.Input().Push(ev) {
			t.Fatal("input refused")
		}
	}
	step := func() {
		if err := (core.ManualDriver{}).Step(a); err != nil {
			t.Fatal(err)
		}
	}
	key(platform.KeyW, true)
	for i, k := range []uint16{platform.KeyA, platform.KeyD, platform.KeyA} {
		key(k, true)
		for j := 0; j < 210 && h.lit == i; j++ {
			step()
		}
		if h.lit != i+1 {
			t.Fatalf("missed %d at %v %v", i, h.x, h.z)
		}
		key(k, false)
	}
	var p gfx.FramePacket
	if err := h.frame(&p, 640, 360, gfx.TargetOffscreen); err != nil || p.Environment.Climate.Rain == 0 {
		t.Fatal("rain must ease gradually after the third shop", err)
	}
	h.seconds += 3
	p.Reset()
	h.frame(&p, 640, 360, gfx.TargetOffscreen)
	if len(p.Billboards) > 0 || p.Environment.Climate.Wetness != 0 {
		t.Fatal("storm persists")
	}
	key(platform.KeyR, true)
	step()
	if h.lit != 0 || h.z != startZ || h.dry {
		t.Fatal("restart")
	}
}

func TestHarborArtwork(t *testing.T) {
	for _, name := range []string{"shops", "market", "signs", "walls", "masonry", "flora", "details", "paving"} {
		im, err := atlas(name)
		if err != nil {
			t.Fatal(err)
		}
		if name == "paving" {
			n, p := pixels(im, -1, false)
			if n != im.Bounds().Dx() || len(p) != n*n*4 {
				t.Fatal("lost paving detail")
			}
			continue
		}
		for j := range 4 {
			n, p := pixels(im, j, name == "flora")
			if n != im.Bounds().Dx()/2-10 || len(p) != 4*n*n {
				t.Fatalf("bad dimensions for %s, panel %d", name, j)
			}
			if name == "flora" {
				_, source := pixels(im, j, false)
				stride := 4 * n
				for y := range n {
					if !bytes.Equal(p[y*stride:(y+1)*stride], source[(n-y-1)*stride:(n-y)*stride]) {
						t.Fatal("plant texture no longer matches root-to-tip UVs", j, y)
					}
				}
				visible := 0
				for i := 3; i < len(p); i += 4 {
					if p[i] > 109 {
						visible++
					}
				}
				if visible == 0 || visible == n*n {
					t.Fatalf("bad leaf alpha, panel %d", j)
				}
			}
		}
	}
}

func TestHarborRainShelter(t *testing.T) {
	var h harbor
	h.populate()
	if len(h.awnings) != 4 {
		t.Fatalf("expected four awnings, got %d", len(h.awnings))
	}
	for _, edge := range h.awnings {
		sign := float32(1)
		if edge[0] < 0 {
			sign = -1
		}
		// The canvas sags 32 mm below the straight line between the
		// supports. Check the middle of the cloth and the open pavement.
		want := edge[1] + walkLevel(edge[2], false) + .334*awningDepth/2 - .032
		if y := h.rainHeight(edge[0]+sign*awningDepth/2, edge[2]); y < want-.0001 || y > want+.0001 {
			t.Fatalf("rain misses awning %v, got %v, want %v", edge, y, want)
		}
		if y := h.rainHeight(edge[0]-sign*.05, edge[2]); y > .11+walkLevel(edge[2], false) {
			t.Fatalf("shelter extends beyond awning %v, got %v", edge, y)
		}
	}
	for _, side := range []float32{-1, 1} {
		for _, z := range palmRows {
			if h.rainHeight(side*palmX, z) < 7.5+walkLevel(z, false) || h.rainHeight(side*palmX, z+.48) != walkLevel(z, false)+.261 || h.rainHeight(side*palmX, z+.3) != walkLevel(z, false)+.197 {
				t.Fatal("rain passed through a palm bed", side, z)
			}
		}
		if h.rainHeight(side*postSpacing, postZ) != .795 || h.rainHeight(side*2*postSpacing, postZ) != .795 {
			t.Fatal("rain passed through post cap")
		}
	}
	var p gfx.FramePacket
	for _, sec := range []float32{0, 1.5, 5.25} {
		h.seconds = sec
		p.Reset()
		if err := h.frame(&p, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		if h.rainHeight(-5.55, -3) < 2.5+walkLevel(-3, false) || h.rainHeight(5.55, -13) < 2.5 || h.rainHeight(-5.55, 2) > .11+walkLevel(2, false) {
			t.Fatal("awning coverage")
		}
		if len(p.Billboards) < 100 {
			t.Fatal("missing rainfall")
		}
		for _, b := range p.Billboards {
			if b.Look == 0 || int(b.Look) > len(p.Looks) || p.Looks[b.Look-1].Light <= 0 {
				t.Fatal("rain must respond to local light")
			}
			if b.Position[1]-b.Up[1]*b.HalfSize[1]+1e-5 < h.rainHeight(b.Position[0], b.Position[2]) {
				t.Fatal("drop crossed shelter")
			}
		}
	}
}

func TestHarborLampOrigins(t *testing.T) {
	h := harbor{shops: [4]gfx.MaterialID{1, 2, 3, 4}, market: [4]gfx.MaterialID{5, 6, 7, 8}, lamp: 9, opal: 10, festoon: 11, sleeve: 12}
	h.populate()
	lit := make(map[vec]int)
	for _, light := range h.lights {
		if light.Intensity > 0 && light.Range > 0 {
			lit[light.Position]++
		}
	}
	bulbs, lanterns, festoons, posts := 0, 0, 0, 0
	for _, obj := range h.objects {
		pos := obj.Transform.Col(3).Vec3()
		if (obj.Material != h.lamp && obj.Material != h.opal) || pos[2] < -19.5 {
			continue
		}
		if obj.Mesh == h.festoon {
			if lit[pos] != 0 || obj.Material != h.lamp {
				t.Fatal("plaza bulbs must share the central lantern", pos)
			}
			festoons++
			continue
		}
		if lit[pos] != 1 {
			t.Fatalf("expected one source at bulb %v, got %d", pos, lit[pos])
		}
		if obj.Mesh == h.sleeve {
			posts++
		} else if obj.Material == h.opal {
			lanterns++
		} else {
			bulbs++
		}
	}
	if posts != 6 || festoons != 40 {
		t.Fatalf("unexpected rail lights or festoon bulbs: %d, %d", posts, festoons)
	}
	if lanterns != 23 {
		t.Fatalf("expected 10 doorway, 4 side entrance, 4 beach, 4 square and 1 central lantern, got %d", lanterns)
	}
	if bulbs != 4*15+8+7 {
		t.Fatalf("expected 60 string bulbs, 8 sign lamps and 7 downlights, got %d", bulbs)
	}
}

func TestMarketTour(t *testing.T) {
	h := harbor{dry: true, shops: [4]gfx.MaterialID{1, 2, 3, 4}, market: [4]gfx.MaterialID{5, 6, 7, 8}}
	h.populate()
	var p gfx.FramePacket
	refreshes := 0
	for i := 0; i <= 240; i++ {
		h.seconds = 18 * float32(i) / 240
		h.place(marketPose(float32(i) / 240))
		h.relight()
		p.Reset()
		if err := h.frame(&p, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		if p.Probes[0].RefreshFrames == 1 {
			refreshes++
		}
		if len(p.Lights) != len(h.lights) || len(p.Instances) != len(h.objects) {
			t.Fatal("route should only change existing storefronts")
		}
		for j, stop := range h.stops {
			for _, k := range []int{stop.bracket, stop.window} {
				l := p.Lights[k]
				if !l.Shadows || l.Color[0] <= l.Color[2] || l.Position[0]*stations[j][0] <= 0 {
					t.Fatal("wrong storefront", j, l)
				}
				if j >= h.lit && l.Intensity != h.lights[k].Intensity || j < h.lit && h.seconds-stop.switched > .46 && l.Intensity <= h.lights[k].Intensity {
					t.Fatal("shop lighting out of sync", i, j)
				}
			}
		}
	}
	if h.lit != len(stations) || refreshes != len(stations) {
		t.Fatalf("tour reached %d shops and refreshed %d times", h.lit, refreshes)
	}
}

// The eight sign spots and ten green uplights each need a shadow face.
func TestHarborShadowCoverage(t *testing.T) {
	h := harbor{shops: [4]gfx.MaterialID{1, 2, 3, 4}, market: [4]gfx.MaterialID{5, 6, 7, 8}}
	h.populate()
	for lit := 0; lit <= len(stations); lit++ {
		h.lit = lit
		var p gfx.FramePacket
		if err := h.frame(&p, 1280, 720, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		if !p.Sun.Shadows || p.Environment.NoContactShadows || p.Environment.NoAO {
			t.Fatal("missing sun or screen shadows")
		}
		windows, strings, pendants, signs, palms, lanterns, faces := 0, 0, 0, 0, 0, 0, 0
		for _, l := range p.Lights {
			if !l.Shadows {
				continue
			}
			switch l.Type {
			case gfx.LightRect:
				windows++
				faces++
				if l.TwoSided {
					faces++
				}
			case gfx.LightSpot:
				switch {
				case l.Direction[1] > 0:
					if l.Color[1] <= l.Color[2] || l.Color[1] <= l.Color[0] || l.Position[1]-walkLevel(l.Position[2], false) > .3 {
						t.Fatalf("invalid palm uplight %+v", l)
					}
					palms++
				case l.Direction[0] != 0 && l.Direction[2] < 0:
					lanterns++
				case l.Direction[2] != 0:
					signs++
				case l.Position[1]-walkLevel(l.Position[2], false) > 3:
					strings++
				default:
					pendants++
				}
				faces++
			case gfx.LightPoint:
				t.Fatal("unexpected shadowed point light in street")
			}
		}
		if windows != 10 || strings != 4 || pendants != 7 || signs != 8 || palms != 2*len(palmRows) || lanterns != len(stations) || faces > 4*graphicsConfig("", 8, false, false).LocalShadowLayers {
			t.Fatalf("%d lit: %d windows, %d strings, %d downlights, %d signs, %d palms, %d lanterns, %d faces", lit, windows, strings, pendants, signs, palms, lanterns, faces)
		}
	}
}

func TestPalmPromenade(t *testing.T) {
	for _, side := range []float32{-1, 1} {
		for _, z := range palmRows {
			h := harbor{z: z, bark: 1, jade: 2, rim: 3, bed: 4, trunk: 5}
			h.streetPalm(side, z, 7, 1)
			parts := map[gfx.MeshID]bool{}
			for _, obj := range h.objects {
				switch obj.Mesh {
				case h.trunk, h.rim, h.bed:
					pos := obj.Transform.Col(3)
					if pos[0] != side*palmX || pos[2] != z || obj.Transform[4] != 0 || obj.Transform[6] != 0 {
						t.Fatal("off-centre planter or leaning trunk", pos)
					}
					parts[obj.Mesh] = true
				}
			}
			if len(parts) != 3 {
				t.Fatal("incomplete palm bed")
			}
			for range 100 {
				h.move(side*.054, 0)
			}
			if d := palmX - side*h.x; d < clearance-.001 || d > clearance+.001 {
				t.Fatal("walked into tree bed", d)
			}
		}
		// Reach the widened outer pavement, passing every tree on its
		// shop side, and step down onto the flat quay.
		h := harbor{z: startZ}
		for range 100 {
			h.move(side*.054, 0)
		}
		if h.x != side*walkHalf || pavementHeight(h.x, h.z) < .1 {
			t.Fatal("sidewalk unreachable")
		}
		for range 540 {
			h.move(0, -.054)
		}
		if h.z > -17.7 || pavementHeight(h.x, h.z) != 0 {
			t.Fatal("quay blocked", h.z)
		}
	}
}

func TestUpstairsSpill(t *testing.T) {
	h := harbor{room: 1, dimRoom: 11, shops: [4]gfx.MaterialID{1, 2, 3, 4}, market: [4]gfx.MaterialID{5, 6, 7, 8}}
	h.populate()
	lit, dark := 0, 0
	for _, obj := range h.objects {
		if obj.Mesh != h.room {
			continue
		}
		p := obj.Transform.Col(3).Vec3()
		count := 0
		for _, l := range h.lights {
			if l.Type == gfx.LightPoint && l.Intensity > 0 && l.Range > 0 && l.Position.Sub(p).Len() < .31 {
				if l.Shadows || l.Color[0] <= l.Color[2] || l.Position[0]*l.Position[0] >= p[0]*p[0] {
					t.Fatal("invalid light at window", p, l)
				}
				count++
			}
		}
		switch obj.Material {
		case h.dimRoom:
			dark++
			if count != 0 {
				t.Fatal("light left on in dark room", p)
			}
		case h.shops[2]:
			lit++
			if count != 1 {
				t.Fatal("expected one source just outside window", p, count)
			}
		default:
			t.Fatal("unknown room material")
		}
	}
	if lit != 10 || dark != 10 {
		t.Fatal("unexpected upstairs windows", lit, dark)
	}
}

func TestShadowIsolation(t *testing.T) {
	for _, mode := range []string{"all", "raw", "sun", "sun-contact", "local", "ao", "none"} {
		p := gfx.FramePacket{Sun: gfx.DirectionalLight{Shadows: true}, Lights: []gfx.Light{{Shadows: true, Intensity: 3}, {Intensity: 4}}}
		isolateShadows(&p, mode)
		all := mode == "all" || mode == "raw"
		if p.Sun.Shadows != (all || mode == "sun" || mode == "sun-contact") ||
			p.Lights[0].Shadows != (all || mode == "local") ||
			p.Lights[1].Shadows || p.Lights[0].Intensity != 3 ||
			!p.Environment.NoAO != (all || mode == "ao") ||
			!p.Environment.NoContactShadows != (all || mode == "sun-contact") {
			t.Fatal(mode)
		}
	}
	cfg := graphicsConfig("", 8, false, false)
	if cfg.Preset != "Default" || cfg.AntiAliasing != render.AATemporal || cfg.ResolutionScale != 1 {
		t.Fatal("missing game filters or native resolution")
	}
}
