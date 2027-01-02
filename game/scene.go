package game

import (
	"time"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
	"github.com/trogonengine/trogon/graphics/render"
	"github.com/trogonengine/trogon/graphics/render/lighting/environment"
	"github.com/trogonengine/trogon/graphics/render/scene/shapes"
	"github.com/trogonengine/trogon/graphics/render/scene/surfaces"
	"github.com/trogonengine/trogon/graphics/render/window"
)

type vec = mgl32.Vec3

var white = vec{1, 1, 1}
var rainLook = gfx.ParticleLook{Light: .69, Scatter: .77, Round: .7}

// Stops on the walkable side of the kerb beside the café, fruit stall
// and florist. The interaction is the light on the shop itself.
var stations = [...]vec{{-3.5, 1, 2.8}, {3.5, 1, -2.5}, {-3.5, 1, -7.8}}

type storefront struct {
	bracket, window int
	switched        float32
}

type harbor struct {
	seaSeed                                         uint64
	coveredBulbs, coveredLights                     []int
	gallery                                         galleryParts
	quayLight                                       *gfx.IrradianceVolume
	enhanced                                        bool
	quality                                         render.AdaptiveStats
	refraction                                      *render.WaveRefraction
	trikePages                                      quayPages
	dampStone                                       gfx.MaterialID
	cargo                                           []cargoPiece
	trap, fishBox                                   gfx.MeshID
	waveHits                                        [2]render.WaterImpact
	lastPulse                                       int64
	gpuRipples                                      bool
	groups                                          [20]placement
	graphTick                                       uint64
	stage                                           *harborstage.Stage
	cinematic                                       bool
	followWake                                      bool
	shadowView                                      string
	noGodRays                                       bool
	stems                                           []streetPlant
	painted                                         bool
	voyage                                          passage
	coastDetail                                     shoreStream
	present                                         func() window.Stats
	surface                                         captureProfile
	lastFrame                                       time.Time
	distantStart, distantEnd                        int
	squareBase, landingDeck                         int
	bounce                                          []gfx.Instance
	reference                                       bool
	calm                                            bool
	quiet                                           float32
	camera                                          viewpoint
	cabin                                           gfx.MaterialID
	navigation                                      [2]gfx.MaterialID
	clock                                           dayClock
	title                                           string
	nextTitle                                       float32
	room, frameWood, drapes, drawn, railing, boxRim gfx.MeshID
	front                                           shopfront
	town                                            townParts
	dimRoom                                         gfx.MaterialID
	signFrame, signArm, signBrass, signShade        gfx.MeshID
	bikeHidden                                      bool
	scooter                                         parkedScooter
	gelato                                          gelatoCart
	lemon                                           lemonTree
	tropical                                        []gfx.Instance
	bike                                            [bikeParts]gfx.MeshID
	welt                                            gfx.MeshID
	zinc, petals                                    gfx.MaterialID
	road, kerb, grate, shutter                      gfx.MeshID
	gables, ridge, eave, frieze                     gfx.MeshID
	sanctuary                                       chapelArt
	mouldings, studs, casing                        gfx.MeshID
	flight, risers, handrail, sleeve                gfx.MeshID
	bell, belfryArch, spire, oculus                 gfx.MeshID
	walkway                                         [3]gfx.MeshID
	limestone, dressed, border                      gfx.MaterialID
	capstone, pierBody, plinth                      gfx.MeshID
	chair, cane, tabletop, pedestal, band, saucer   gfx.MeshID
	hood, diffuser, guard, festoon, socket          gfx.MeshID
	canopy                                          [2]gfx.MeshID
	opal, frost, cageMetal                          gfx.MaterialID
	orangeMesh                                      gfx.MeshID
	stock                                           marketStock
	rack, cards, runner                             gfx.MeshID
	cardInk                                         gfx.MaterialID
	kegLamp, leafyOrange                            cargoPiece
	marine                                          marineDisplay
	books                                           bookDisplay
	ceramics                                        ceramics
	orchids                                         orchidWindow
	flowerStand                                     floristBench
	bica, nata, marujo                              cargoPiece
	espresso, grinder, coffeePot, posy              cargoPiece
	posyCover                                       rainCover
	cafeBase                                        vec
	rind                                            gfx.MaterialID
	rim, bed, trunk, fern                           gfx.MeshID
	bezel, lens, litter                             gfx.MeshID
	jade                                            gfx.MaterialID
	stops                                           [len(stations)]storefront
	core.BasePlugin
	skiff                                                          skiffState
	boats                                                          [2]mooring
	rigs                                                           [2]rig
	shelves                                                        []shelf
	reefBed                                                        shelf
	surf                                                           reefSurf
	cliff, sand                                                    gfx.MaterialID
	awnings                                                        []vec
	display, basket, shade                                         gfx.MeshID
	weave, bronze, menu, porcelain                                 gfx.MaterialID
	ocean                                                          *render.Ocean
	frameErr                                                       error
	frames                                                         int
	duration                                                       time.Duration
	gcWindow                                                       gcWindow
	auto                                                           autoWalk
	nursery                                                        [6]gfx.MeshID
	garden                                                         courtyard
	clayPot                                                        [2]gfx.MeshID
	casework, shaft, branch                                        gfx.MeshID
	objects                                                        []gfx.Instance
	lights                                                         []gfx.Light
	probe                                                          gfx.ProbeID
	probeLit                                                       int
	sphere, cube, crown, outcrop                                   gfx.MeshID
	stone, wood, clay, wall, brass, leaf, waxy, striped, lamp, sea gfx.MaterialID
	x, z, yaw, seconds                                             float32
	tilt                                                           float32
	steps                                                          float32
	lit                                                            int
	dry                                                            bool
	prints                                                         sandTracks
	softBeach                                                      gfx.MeshID
	softMaterial                                                   gfx.MaterialID
	strand                                                         gfx.MeshID
	canoe, granite, ledge, reef                                    beachProp
	coast, groves                                                  []gfx.MeshID
	panel, sail, jib, pennant, hull, strake, coil, line, cap       gfx.MeshID
	deck, coachroof                                                gfx.MeshID
	enamel, brightwork, oak                                        gfx.MaterialID
	tile, roof, slate, glass, paint, patina, bark, canvas          gfx.MaterialID
	shops, signs, market, plants                                   [4]gfx.MaterialID
}

func (s *harbor) add(mesh gfx.MeshID, mat gfx.MaterialID, c, pos, half vec, rotation mgl32.Mat4) {
	tr := mgl32.Translate3D(pos[0], pos[1], pos[2]).Mul4(rotation).Mul4(mgl32.Scale3D(half[0], half[1], half[2]))
	s.objects = append(s.objects, gfx.Instance{Mesh: mesh, Material: mat, Color: c.Vec4(1), Transform: tr})
}
func (s *harbor) box(mat gfx.MaterialID, c, pos, half vec) {
	s.add(s.cube, mat, c, pos, half, mgl32.Ident4())
}
func (s *harbor) ball(mat gfx.MaterialID, c, pos, half vec) {
	s.add(s.sphere, mat, c, pos, half, mgl32.Ident4())
}

func (s *harbor) build(r *render.Renderer) error {
	// Give each face orthonormal UV axes over its full extent.
	cube := shapes.CubeMesh()
	src := cube.Vertices
	cube.Vertices = nil
	cube.Format = gfx.MeshPosNormalUVTangent
	for i := 0; i < len(src); i += 6 {
		off := i / 24 * 24
		t := vec(src[off+6 : off+9]).Sub(vec(src[off : off+3])).Normalize()
		uv := [4][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
		q := uv[(i/6)%4]
		cube.Vertices = append(cube.Vertices, src[i:i+6]...)
		cube.Vertices = append(cube.Vertices, q[0], q[1], t[0], t[1], t[2], 1)
	}
	var err error
	if s.cube, err = r.CreateMesh(cube); err != nil {
		return err
	}
	if s.sphere, err = r.CreateMesh(shapes.SphereMesh(10, 16)); err != nil {
		return err
	}
	if err = s.models(r); err != nil {
		return err
	}
	palm, err := render.PalmCrown(437, 21, 47)
	if err != nil {
		return err
	}
	if s.crown, err = r.CreateMesh(tintCrown(palm)); err != nil {
		return err
	}
	for _, v := range []struct {
		id           *gfx.MaterialID
		kind         surfaces.Finish
		scale, rough float32
	}{
		{&s.paint, surfaces.Plaster, .67, 1}, {&s.brass, surfaces.Brass, .75, .7}, {&s.canvas, surfaces.Linen, 1, 1},
	} {
		set, err := surfaces.Generate(v.kind, 256)
		if err != nil {
			return err
		}
		maps, err := set.Upload(r)
		if err != nil {
			return err
		}
		graph := &gfx.SurfaceGraph{UVScale: v.scale, Triplanar: true}
		if v.id == &s.paint {
			// Use the moving hull's own UVs. World projection would slide
			// across the planks with every swell.
			if s.enamel, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "marine enamel", Textures: maps, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .62, NormalScale: .23, Clearcoat: .19}}); err != nil {
				return err
			}
		}
		if v.id == &s.canvas {
			canvas := gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .92, NormalScale: .45, Sheen: .18, Subsurface: vec{.00044, .00033, .00023}}
			// Keep the linen weave attached to the rig as it pitches.
			if s.canvas, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "woven canvas", Textures: maps, DoubleSided: true, Params: canvas}); err != nil {
				return err
			}
			continue
		}
		*v.id, err = r.CreateMaterial(&gfx.MaterialDesc{Label: string(v.kind), Textures: maps, Surface: graph, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Metallic: 1, Roughness: v.rough}})
		if err != nil {
			return err
		}
	}
	if err := s.loadCargo(r); err != nil {
		return err
	}
	if err := s.loadScooter(r); err != nil {
		return err
	}
	upload := func(m *assets.Mesh, p *cargoPiece) error { return s.uploadCargo(r, m, p) }
	if err := s.lemon.prepare(upload); err != nil {
		return err
	}
	if err := s.loadGelato(upload); err != nil {
		return err
	}
	if err := s.loadCafe(upload); err != nil {
		return err
	}
	if err := s.marine.prepare(upload); err != nil {
		return err
	}
	if err := s.ceramics.prepare(upload); err != nil {
		return err
	}
	if err := s.books.prepare(upload); err != nil {
		return err
	}
	if err := s.orchids.prepare(upload); err != nil {
		return err
	}
	if err := s.flowerStand.prepare(upload); err != nil {
		return err
	}
	if s.rind, err = citrusMaterial(r); err != nil {
		return err
	}
	if err := s.materials(r); err != nil {
		return err
	}
	if err = s.coastalMaterial(r); err != nil {
		return err
	}
	if s.glass, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "window glass", Features: []string{"THIN_GLASS"}, Alpha: gfx.AlphaBlend, FixedShadowAlpha: true, NoCastShadows: !s.enhanced, Params: gfx.MaterialParams{BaseColor: vec{.92, .98, 1}.Vec4(.94), Roughness: .105, GlassIOR: 1.52}}); err != nil {
		return err
	}
	if s.leaf, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "fronds", Surface: foliageExposure(), Wind: gfx.WindBend{Flutter: .255}, DoubleSided: true, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .68, Scatter: vec{.45, .77, .17}}}); err != nil {
		return err
	}
	if s.lamp, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "tungsten", Surface: dimmer(vec{47, 17, 3.85}, 1), NoCastShadows: true, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Emissive: vec{47, 17, 3.85}, Roughness: .48}}); err != nil {
		return err
	}
	if s.opal, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "opal lantern glass", Surface: dimmer(vec{6.7, 2.79, .71}, cream[0]), NoCastShadows: true, Params: gfx.MaterialParams{BaseColor: cream.Vec4(1), Emissive: vec{6.7, 2.79, .71}, Roughness: .4}}); err != nil {
		return err
	}
	amber := vec{1.92, .783, .224}
	if s.frost, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "frosted fanlight", Surface: dimmer(amber, .31), Params: gfx.MaterialParams{BaseColor: vec{.31, .184, .079}.Vec4(1), Emissive: amber, Roughness: .49}}); err != nil {
		return err
	}
	// The broad diffuser emits around the ribs. A single shadow map
	// taken inside the cage would project a black ring on the wall.
	if s.cageMetal, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "lantern wire", NoCastShadows: true, Params: gfx.MaterialParams{BaseColor: vec{.12, .069, .033}.Vec4(1), Metallic: .86, Roughness: .38}}); err != nil {
		return err
	}
	if s.jade, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "recessed leaf-green uplight", Surface: dimmer(vec{.224, 2.86, .635}, .018), NoCastShadows: true, Params: gfx.MaterialParams{BaseColor: vec{.018, .18, .042}.Vec4(1), Emissive: vec{.224, 2.86, .635}, Roughness: .31}}); err != nil {
		return err
	}
	if s.cabin, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "cabin glass", Surface: dimmer(vec{3.1, 1.26, .31}, .015), Params: gfx.MaterialParams{BaseColor: vec{.015, .092, .12}.Vec4(1), Roughness: .1, Metallic: .5}}); err != nil {
		return err
	}
	for i, tint := range runningLights {
		glow := tint.Mul(5.6)
		params := gfx.MaterialParams{BaseColor: tint.Mul(.16).Vec4(1), Emissive: glow, Roughness: .28, Clearcoat: .42}
		if s.navigation[i], err = r.CreateMaterial(&gfx.MaterialDesc{Label: []string{"port sidelight", "starboard sidelight"}[i], NoCastShadows: true, Params: params, Surface: dimmer(glow, params.BaseColor[0])}); err != nil {
			return err
		}
	}
	if s.sea, err = r.CreateMaterial(&gfx.MaterialDesc{Label: "lagoon", Params: gfx.MaterialParams{BaseColor: vec{.015, .092, .12}.Vec4(1), Roughness: .1, Metallic: .5}}); err != nil {
		return err
	}
	if s.probe, err = r.CreateProbe("lane"); err != nil {
		return err
	}
	if s.ocean, err = r.NewOcean(s.oceanConfig()); err != nil {
		return err
	}
	if s.enhanced {
		if err = s.prepareQuay(r); err != nil {
			return err
		}
	}
	if (s.stage == nil && s.enhanced || s.stage != nil && s.stage.Ripples) && r.Caps().Backend == gfx.BackendVulkan {
		if err = s.ocean.EnableRipples(render.RippleConfig{Center: [2]float64{0, -36}, Width: 48, Grid: 192}); err != nil {
			return err
		}
		s.gpuRipples = true
	}
	cables := s.populate()
	wires, err := render.CableMesh(cables...)
	if err != nil {
		return err
	}
	wireMesh, err := r.CreateMesh(wires)
	if err != nil {
		return err
	}
	wireMaterial, err := r.CreateCableMaterial(gfx.MaterialParams{BaseColor: iron.Vec4(1), Roughness: .68})
	if err != nil {
		return err
	}
	s.objects = append(s.objects, gfx.Instance{
		Mesh: wireMesh, Material: wireMaterial, Color: white.Vec4(1), Transform: mgl32.Ident4(),
		ReflectInWater: s.stage != nil && s.stage.ReflectBuildings,
	})
	s.bindGroups()

	// Authoring order is stable across visibility changes and camera cuts.
	for i := range s.objects {
		o := &s.objects[i]
		if o.Mesh == s.crown {
			o.MotionID = uint64(i + 1)
		}
	}
	for _, hull := range s.boats {
		for i := hull.first; i < hull.end; i++ {
			s.objects[i].MotionID = uint64(i + 1)
		}
	}
	if r.DynamicGI().Enabled && !s.reference && !r.DynamicGI().AutoProxies {
		s.buildBounceGeometry()
	}
	if err := r.AddParticleShader(sprayName, sprayShader); err != nil {
		return err
	}
	if err := r.PrewarmParticleLooks(rainLook, sprayLook); err != nil {
		return err
	}
	if err := r.PrewarmSkinnedInstances(s.objects); err != nil {
		return err
	}
	look := render.PostProcess{Contrast: .043, Sharpen: .19, Saturation: .012, Shadows: vec{-.095, .04, .166}}
	if s.enhanced {
		// Retain the texture of sunlit limewash and detail in shade.
		look = render.PostProcess{ExposureEV: -.47, Contrast: .073, Sharpen: .167, Saturation: -.066,
			Shadows: vec{-.026, .018, .052}, Highlights: vec{.021, .005, -.028},
			LocalExposure: gfx.LocalExposure{Shadows: .15, Highlights: .43, Detail: .079}}
	}
	if err := r.SetPostProcess(look); err != nil {
		return err
	}
	return s.streamCoast(r)
}

func (s *harbor) frame(p *gfx.FramePacket, w, h uint32, target gfx.ViewTarget) error {
	if s.frameErr != nil {
		return s.frameErr
	}
	s.layTracks(p)
	eye, forward := s.cameraPose()
	wind := s.wind()
	var boats fleet
	if s.ocean != nil {
		boats = s.fleet(wind)
		if s.followWake {
			eye, forward = boats[1].wakeCamera()
		}
	}
	eye, view := s.cameraView(eye, forward)
	if report := s.surface.walk; report != nil && target == gfx.TargetSurface {
		report.eye = eye
	}
	if s.enhanced {
		if err := s.trikePages.update(eye, target == gfx.TargetOffscreen); err != nil {
			return err
		}
	}
	p.Views = append(p.Views, gfx.View{Target: target, Width: w, Height: h, View: view, Proj: gfx.PerspectiveReverseZ(.96, float32(w)/float32(h), .07), Lens: s.gardenLens(forward)})
	p.Sun = gfx.DirectionalLight{Direction: vec{.068, -.193, 1}.Normalize(), Color: vec{1.57, .855, .514}, Shadows: true, Angle: .028, ShadowDistance: 56}
	p.Environment = gfx.Environment{Intensity: .685, Sky: weather.Sky{Zenith: vec{.048, .17, .375}, Horizon: vec{.86, .49, .34}, Ground: vec{.084, .121, .187}}, Daylight: weather.Daylight{SunRadius: .019, Haze: .00222, Start: 23}, AO: gfx.AmbientOcclusion{Horizon: true, Strength: 1.38, Radius: .47, Bias: .009}, Fog: weather.VolumetricFog{Density: .0053, Start: 2.4, BaseHeight: 1.5, Falloff: .13, Color: vec{.145, .202, .263}, Anisotropy: .18, Sun: .031, Distance: 95, Steps: 24}, HalfResolutionAtmosphere: !s.reference, Bloom: .061, Exposure: .746, Wind: wind}
	if s.enhanced {
		p.Environment.AO = gfx.AmbientOcclusion{Horizon: true, Strength: 1.67, Radius: .54, Bias: .007}
	}
	p.Environment.Clouds = weather.CloudLayer{BaseHeight: 88, Thickness: 90, Density: .005, Coverage: .4, Scale: 175, Distance: 1760, Steps: 20, Offset: mgl32.Vec2{s.seconds * 1.5, 0}}
	lane := gfx.ProbePlacement{Probe: s.probe, Position: vec{0, 1.6 + roadLevel(0), 0}, BoxMin: vec{-6.46, -1, -18}, BoxMax: vec{6.46, 8 + highStreet, 13}, Intensity: .98}
	base := len(p.Instances)
	p.Environment.Irradiance = s.quayLight
	p.GIProxies = append(p.GIProxies, s.bounce...)
	p.Instances = append(p.Instances, s.objects...)
	s.bendPlants(p.Instances[base:])
	s.swayCrowns(p.Instances[base:], p.Environment.Wind)
	s.gelato.breeze(p.Instances[base:], p.Environment.Wind)
	s.gallery.setTime(p.Instances[base:], s.clock)
	if err := s.coastDetail.append(p, eye, target == gfx.TargetOffscreen); err != nil {
		return err
	}
	lights := len(p.Lights)
	p.Lights = append(p.Lights, s.lights...)
	s.drawGroups(p.Instances[base:], p.Lights[lights:])

	// Ramp up the actual warm fixtures, then recapture the reflections
	// once they have reached full output. Keep the authored levels intact.
	settled := 0
	for i, stop := range s.stops {
		if i >= s.lit || stop.window == 0 {
			continue
		}
		gain := ease((s.seconds - stop.switched) / .46)
		p.Lights[lights+stop.bracket].Intensity *= 1 + 1.35*gain
		p.Lights[lights+stop.window].Intensity *= 1 + .34*gain
		if gain == 1 {
			settled++
		}
	}
	clear := float32(0)
	if s.lit == len(stations) {
		clear = ease((s.seconds - s.stops[s.lit-1].switched) / 2.7)
		p.Sun.Color = p.Sun.Color.Add(vec{1.31, .84, .34}.Mul(clear))
		p.Environment.Fog.Density -= .0023 * clear
		// Let the sky finish changing before refreshing the last shop.
		if clear < 1 {
			settled = min(settled, s.lit-1)
		}
	}
	rainLevel, wet := float32(.88), float32(1)
	var sky environment.Daylight
	if s.clock.active {
		if s.stage != nil {
			sky = s.stage.Weather.Apply(p, s.clock.hour, clear)
		} else {
			sky = environment.Illuminate(p, s.clock.hour, clear)
		}
		// Separate the far ridge from the foreground headlands in
		// daylight. The first twenty metres of the street stay clear.
		p.Environment.Daylight.Haze += .00245 * sky.Sun * min(1, p.Environment.Fog.Density/.00135)
		if !s.reference && !s.clock.paused {
			p.Environment.SkyRefreshFrames = 4
			lane.RefreshFrames = 11
		}
		rainLevel, wet = sky.Rain, sky.Wet
	}
	if s.probeLit != settled {
		lane.RefreshFrames = 1
		s.probeLit = settled
	}
	p.Probes = append(p.Probes, lane)
	if !s.dry && clear < 1 && wet > 0 {
		// The rain eases before the puddles disappear.
		p.Environment.Climate = weather.Climate{Wetness: wet * .32 * (1 - clear*clear), Rain: rainLevel * (1 - ease(clear*1.64)), Puddles: wet * .536 * (1 - clear*clear), Seconds: s.seconds}
		if s.stage == nil {
			p.Environment.Climate.PuddleReflections = harborstage.DefaultPuddlePercent / 100.0
		} else if s.stage.Quality != "low" {
			p.Environment.Climate.PuddleReflections = s.stage.PuddleReflections
		}
	}
	s.quayDecals(p)
	if p.Environment.Climate.Rain > 0 {
		rain := render.RainField{Min: vec{-5.74, 0, -18.7}, Max: vec{5.74, 7.5, 23.4}, Seed: 58, Count: 3180}
		first := len(p.Billboards)
		if err := rain.Append(p, s.rainHeight); err != nil {
			return err
		}
		// Let the same shadowed lights catch passing drops and splashes.
		p.Looks = append(p.Looks, rainLook)
		for i := first; i < len(p.Billboards); i++ {
			b := &p.Billboards[i]
			b.Look = uint32(len(p.Looks))
			b.Color[3] *= .57
			b.HalfSize[0] *= .76
		}
	}
	if s.ocean != nil {
		skiff := skiffAt(wind)
		var hulls [len(boats) + 1]render.WaterlineHull
		contacts := boats.hulls(hulls[:0])
		if s.skiff.end > 0 {
			contacts = append(contacts, skiff.hull())
		}
		if err := s.ocean.Append(p, render.OceanFrame{Refraction: s.refraction, Impacts: s.waterImpacts(boats[1]), Calm: s.windLoss(), Center: vec{0, seaLevel, -34}, Seconds: float64(s.seconds), Bed: s.waveBed, BedRevision: 1, Hulls: contacts, Wakes: s.voyage.wakes(boats[1].sternWake())}); err != nil {
			return err
		}
		s.skiff.float(p, base, lights, skiff, s.ocean.HeightAt)
		s.spray(p, eye)
		// The same clock drives wave displacement and refracted sunlight.
		p.Environment.Climate.WaterLevel = seaLevel
		p.Environment.Climate.Seconds = s.seconds
		p.Environment.Climate.Caustics = .72
		if len(s.bounce) > 0 && s.skiff.end > 0 {
			hull := p.Instances[base+s.skiff.first]
			hull.Mesh, hull.Material, hull.MotionID = s.cube, 0, 0
			hull.Transform = hull.Transform.Mul4(mgl32.Scale3D(1.65, .33, .58))
			p.GIProxies = append(p.GIProxies, hull)
		}
		var poses [len(boats)]mgl32.Mat4
		for i, b := range boats {
			poses[i] = b.float(p.Instances[base:], s.ocean.HeightAt)
		}
		s.trim(p, base, 0, 1)
		for i, b := range boats {
			pose := poses[i]
			if len(s.bounce) > 0 {
				hull := p.Instances[base+b.first]
				hull.Mesh, hull.Material, hull.MotionID = s.cube, 0, 0
				hull.Transform = hull.Transform.Mul4(mgl32.Translate3D(0, -.185, 0)).Mul4(mgl32.Scale3D(hullHalf, .42, hullBeam))
				p.GIProxies = append(p.GIProxies, hull)
			}
			if s.clock.active {
				b.lightBoat(p, base, s.cabin, s.navigation, sky.Lamps, pose)
			}
			// The last part of each rig is its masthead lamp.
			top := p.Instances[base+b.end-1].Transform.Col(3).Vec3()
			p.Lights = append(p.Lights, gfx.Light{Position: top, Color: filament, Intensity: .56, Range: 1.96, Radius: .047})
		}
	}
	if s.clock.active {
		s.beacon(p)
		s.switchLights(p, base, lights, sky)
	}
	if s.stage != nil {
		for i := lights; i < len(p.Lights); i++ {
			p.Lights[i].Intensity *= s.stage.Lamps
		}
		for i := base; i < len(p.Instances); i++ {
			o := &p.Instances[i]
			if s.streetFixture(o.Material) || o.Material == s.cabin || o.Material == s.navigation[0] || o.Material == s.navigation[1] {
				o.Color[0] *= s.stage.Lamps
			}
		}
	}
	// Fixture indices must stay stable through the stage and daylight fades.
	// Only the finished packet may discard lights with no energy.
	if s.enhanced && !s.reference {
		finishLighting(p, lights)
	}
	isolateShadows(p, s.shadowView)
	s.sunShafts(p)
	return nil
}
func (s *harbor) rainHeight(x, z float32) float32 {
	if mgl32.Abs(x) > 6 && z <= beachBack && len(s.shelves) > 0 {
		return max(seaLevel, s.seabed(x, z))
	}
	for _, edge := range s.awnings {
		d := mgl32.Abs(x) - mgl32.Abs(edge[0])
		if x*edge[0] > 0 && d >= 0 && mgl32.Abs(z-edge[2]) < awningHalf {
			return walkLevel(edge[2], false) + awningHeight(d) + edge[1] - awningHeight(0)
		}
	}
	ax := mgl32.Abs(x)
	for i := range 2 * len(palmRows) {
		p := s.palmBase(i)
		dx, dz := x-p[0], z-p[2]
		switch r2 := dx*dx + dz*dz; {
		case r2 < .14*.14:
			return 7.5 + walkLevel(p[2], false)
		case r2 < .446*.446:
			return walkLevel(p[2], false) + (p[1] + .094)
		case r2 <= bedRadius*bedRadius:
			return walkLevel(p[2], false) + (p[1] + .158)
		}
	}
	if h := s.lemon.rain(x, z); h > 0 {
		return h + highStreet
	}
	if h := s.gelato.rain(x, z); h > 0 {
		return h + highStreet
	}
	if h := s.scooter.rain(x, z); h > 0 {
		return h + walkLevel(scooterZ, false)
	}
	if h := s.flowerStand.rain(x, z); h > 0 {
		return h + walkLevel(s.flowerStand.origin[2], false)
	}
	if h := s.cafeRain(x, z); h > 0 {
		return h + walkLevel(s.cafeBase[2], false)
	}
	if !s.bikeHidden && mgl32.Abs(x-bikeX) < .65 && mgl32.Abs(z-bikeZ) < .98 {
		if h := bikeRain(x, z); h > 0 {
			return h + pavementHeight(bikeX, bikeZ)
		}
	}
	if z < cargoStart {
		if h := s.cargoRain(x, z); h > 0 {
			return h
		}
	}
	if dz := z - postZ; mgl32.Abs(dz) < .136 {
		for _, cx := range []float32{postSpacing, 2 * postSpacing} {
			if dx := ax - cx; dx*dx+dz*dz < .136*.136 {
				return postTop
			}
		}
	}
	if z >= stairZ-nosing {
		if ax > stairHalf || z >= landingZ {
			return highStreet + terraceY + .01
		}
		// Splash on the projecting lip of each tread, independently of
		// the smoothed height used by the walking camera.
		step := min(steps, 1+int((z-stairZ+nosing)/tread))
		return highStreet + float32(step)*rise + treadTop
	}
	if ax > curbX-.116 && z > -17.4 && z < walkEnd {
		return walkLevel(z, false) + .105
	}
	return roadY(x, z)
}

// Preserve light intensities and material detail when comparing visibility.
func isolateShadows(p *gfx.FramePacket, mode string) {
	switch mode {
	case "", "all", "raw":
		return
	}
	p.Environment.NoContactShadows = mode != "sun-contact"
	p.Environment.NoAO = mode != "ao"
	p.Sun.Shadows = mode == "sun" || mode == "sun-contact"
	if mode != "local" {
		for i := range p.Lights {
			p.Lights[i].Shadows = false
		}
	}
}
