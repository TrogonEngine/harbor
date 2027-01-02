package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
)

func TestSkiffPerch(t *testing.T) {
	var h harbor
	var toes [2]bool
	n := 0
	upload := func(m *assets.Mesh, load *cargoPiece) error {
		n++
		load.mesh = gfx.MeshID(n)
		load.material = gfx.MaterialID(10 + n)
		t.Log(load.name, m.IndexCount()/3, "triangles", len(m.LODs), "coarser levels")
		limit, edge := 12000, 1024
		if load.name == "creel" {
			limit, edge = 5600, 512
		}
		if m.IndexCount()/3 > limit || len(m.LODs) == 0 {
			t.Fatal("mesh budget", load.name)
		}
		maps, err := cargoMaps(load.name)
		if err != nil {
			return err
		}
		for _, tex := range []*gfx.TextureData{&maps.Color, &maps.Packed, &maps.Normal} {
			if int(tex.Width) != edge || tex.Height != tex.Width || tex.Width>>(len(tex.Mips)-1) != 1 {
				t.Fatal("texture budget", tex.Label)
			}
		}
		if load.name != "cormorant" {
			return nil
		}
		data, err := m.MeshData()
		if err != nil {
			return err
		}
		featherWeights(&data)
		var moving [birdJointCount]bool
		for i, skin := range data.Skin {
			v := vec(m.Position(i))
			var sum float32
			for j, w := range skin.Weights {
				if !(skin.Joints[j] < birdJointCount && w >= 0 && w <= 1) {
					t.Fatal("bad skin weight", i, skin)
				}
				sum += w
				if w > .98 {
					moving[skin.Joints[j]] = true
				}
			}
			if mgl32.Abs(sum-1) > 1e-6 {
				t.Fatal("unnormalized weights", i, skin)
			}
			if v[1] < .012 {
				if skin.Joints[1] != feet || skin.Weights[1] < .99 {
					t.Fatal("toes not bound to feet", v, skin)
				}
				q := load.transform.Mul4x1(v.Vec4(1)).Vec3()
				if mgl32.Abs(q[0]+.05) > .128 || q[2] < .08 || q[2] > .63 || q[1] < .345 || q[1] > .36 {
					t.Fatal("missed seat", q)
				}
				side := 0
				if v[0] > 0 {
					side = 1
				}
				toes[side] = true
			}
		}
		for j, weighted := range moving {
			if !weighted {
				t.Fatal("no vertices bound to", j)
			}
		}
		if !toes[0] || !toes[1] {
			t.Fatal("incomplete rig", moving, toes)
		}
		return nil
	}
	if err := h.loadPerch(upload); err != nil {
		t.Fatal(err)
	}
	h.waterfront()
	b := &h.skiff
	if n != 2 || b.end-b.first != skiffParts+5 {
		t.Fatal("missing loads")
	}
	var p gfx.FramePacket
	var rest [birdJointCount]mgl32.Mat4
	var moved [birdJointCount]bool
	var prev vec
	var farthest float32
	const ticks = 60 * flightPeriod
	for i := 0; i <= ticks; i++ {
		p.Reset()
		p.Instances = append(p.Instances, h.objects...)
		p.Lights = append(p.Lights, h.lights...)
		a := skiffAt(weather.Wind{Seconds: float32(i) / 60})
		b.float(&p, 0, 0, a, func(x, z float32) (float32, bool) { return seaLevel + .012*x + .004*z, true })
		first := b.first + skiffParts
		for j, load := range []cargoPiece{b.bird, b.bag} {
			obj := p.Instances[first+j]
			target := p.Instances[b.first].Transform.Mul4(load.transform)
			if !obj.ReflectInWater || obj.MotionID == 0 || obj.Mesh != load.mesh {
				t.Fatal("missing reflection or motion", i, j)
			}
			if j == 0 {
				root := vec{0, .39, .046}.Vec4(1)
				pos := obj.Transform.Mul4x1(root).Vec3()
				farthest = max(farthest, pos.Sub(target.Mul4x1(root).Vec3()).Len())
				if i > 0 && !(pos.Sub(prev).Len() < .16) {
					t.Fatal("flight jumped", i, prev, pos)
				}
				prev = pos
				if a.seconds > liftOff && a.seconds < touchDown {
					if pos[1] < seaLevel+.25 {
						t.Fatal("bird in the water", i, pos)
					}
					eye, dir := flightCamera(a.seconds)
					if pos.Sub(eye).Normalize().Dot(dir.Normalize()) < .97 {
						t.Fatal("camera lost bird", i)
					}
					continue
				}
			}
			if !obj.Transform.ApproxEqualThreshold(target, .00001) {
				t.Fatal("load detached", i, j)
			}
		}
		pal := p.Palettes[p.Instances[first].Palette-1]
		if pal.Count != birdJointCount {
			t.Fatal("joint count", pal.Count)
		}
		for j, pose := range p.Joints[pal.First : pal.First+pal.Count] {
			if i == 0 {
				rest[j] = pose
			}
			if !pose.ApproxEqualThreshold(rest[j], .05) {
				moved[j] = true
			}
			if i == ticks && !pose.ApproxEqualThreshold(rest[j], .00001) {
				t.Fatal("loop discontinuity", j)
			}
		}
	}
	if farthest < 10 || b.bird.size > .85 {
		t.Fatal("flight distance or wingspan", farthest, b.bird.size)
	}
	for j, changed := range moved {
		if changed != (j != chest) {
			t.Fatal("incorrect joint animation", j)
		}
	}
	stage := harborstage.Default()
	stage.Mooring = vec{skiffX, 0, -23}
	other := harbor{stage: &stage}
	if err := other.loadPerch(upload); err != nil || n != 2 {
		t.Fatal("hidden boat still loads props", err, n)
	}
}

// Run several laps because the outer sailboat and the bird have
// independent clocks. Include the camera path in the clearance checks.
func TestFlightRoute(t *testing.T) {
	stage := harborstage.Default()
	h := harbor{stage: &stage}
	h.waterfront()
	h.skiff.bird.mesh = 1
	if err := h.selectView("flight"); err != nil || h.camera != viewpoints["cormorant"] {
		t.Fatal("missing flight alias", err)
	}
	var previous vec
	minimum := float32(3)
	for i := 0; i <= 6*60*flightPeriod; i++ {
		h.seconds = float32(i) / 60
		eye, dir := h.cameraPose()
		pt, v := birdTrack(flightPhase(h.seconds))
		if eye.Add(dir).Sub(pt).Len() > .0001 || (i > 0 && eye.Sub(previous).Len() > .15) {
			t.Fatal("discontinuous camera", h.seconds, eye, pt)
		}
		previous = eye
		if !(v.Len() > 0 && v.Len() < 8) {
			t.Fatal("flight speed", h.seconds, v)
		}
		f := h.fleet(h.wind())
		for _, p := range []vec{eye, pt} {
			d := f.waterline(p[0], p[2])
			minimum = min(minimum, d)
			if d < birdSpan/2+.25 {
				t.Fatal("flight crosses sailboat", h.seconds, p, d)
			}
		}
	}
	t.Log("Minimum horizontal clearance to sailboat waterlines (m)", minimum)
	for _, key := range flightPath {
		p, v := birdTrack(key.t)
		if p.Sub(key.at).Len() > .0001 || v.Sub(key.velocity).Len() > .0001 {
			t.Fatal("waypoint mismatch", key.t, p, v)
		}
	}
}
