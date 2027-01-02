package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

func TestWalkToTerrace(t *testing.T) {
	for _, sign := range []float32{-1, 1} {
		h := harbor{x: walkHalf * sign, z: startZ}
		for range 140 {
			h.move(0, .054)
		}
		if h.z != approachZ || h.x != walkHalf*sign {
			t.Fatal("walked through planter or snapped sideways", h.x, h.z)
		}
		for range 36 {
			h.move(-sign*.054, 0)
		}
		for _, direction := range []float32{1, -1} {
			for range 122 {
				old, _ := h.cameraPose()
				h.move(.054*sign*max(0, direction), .054*direction)
				eye, _ := h.cameraPose()
				if mgl32.Abs(h.x) > stairClearance || mgl32.Abs(old[1]-eye[1]) > .025 {
					t.Fatal("camera stepped off stairs", old, eye)
				}
			}
			eye, _ := h.cameraPose()
			if direction > 0 && (h.z != terraceEnd || mgl32.Abs(eye[1]-1.54-highStreet-terraceY) > .00001) {
				t.Fatal("failed to reach terrace", eye)
			}
			if direction < 0 && (h.z >= approachZ || mgl32.Abs(eye[1]-1.54-highStreet) > .00001) {
				t.Fatal("failed to return to street", eye)
			}
		}
	}
}

func TestTreadHeights(t *testing.T) {
	var h harbor
	for i := range steps {
		z := stairZ + (float32(i)+.5)*tread
		want := highStreet + float32(i+1)*rise
		if mgl32.Abs(pavementHeight(0, z)-want) > .00001 || mgl32.Abs(h.rainHeight(0, z)-want-.005) > .00001 {
			t.Fatal("walking or rain missed step", i)
		}
	}
	if h.rainHeight(3.6, stairZ+.5) < highStreet+terraceY || h.rainHeight(0, landingZ) < highStreet+terraceY || h.rainHeight(3.5, walkEnd+.3) != highStreet {
		t.Fatal("rain misses terrace or ends above cobbles")
	}
}

func TestBelfryAndLanterns(t *testing.T) {
	h := harbor{opal: 1, frost: 2, bell: 3, crown: 4, trunk: 5, sleeve: 6, clock: dayClock{active: true, paused: true}}
	h.populate()
	for _, hour := range []float64{0, 12} {
		h.clock.hour = hour
		var p gfx.FramePacket
		if err := h.frame(&p, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		lanterns, bells, windows, posts := 0, 0, 0, 0
		for _, o := range p.Instances {
			if o.Transform[14] < stairZ {
				continue
			}
			if o.Mesh == h.bell {
				bells++
			}
			if o.Material == h.opal {
				if o.Mesh == h.sleeve {
					posts++
				} else {
					lanterns++
				}
				lit := false
				for _, l := range p.Lights {
					if l.Position == o.Transform.Col(3).Vec3() && l.Intensity > 0 {
						lit = true
					}
				}
				if lit != (hour == 0) {
					t.Fatal("terrace light disagrees with sky", hour)
				}
			} else if o.Material == h.frost {
				windows++
			} else {
				continue
			}
			if (o.Color[0] > 0) != (hour == 0) {
				t.Fatal("fixture disagrees with sky", hour)
			}
		}
		if lanterns != 4 || posts != 6 || bells != 1 || windows < 3 {
			t.Fatal("missing square geometry", lanterns, bells, windows, posts)
		}
	}
}

func TestStairFlight(t *testing.T) {
	h := harbor{flight: 1, risers: 2, handrail: 3}
	h.stairway()
	if len(h.objects) != 4 || h.objects[0].Mesh != h.flight || h.objects[1].Mesh != h.risers {
		t.Fatal("expected a single flight and riser mesh plus the two rails")
	}
	for _, obj := range h.objects[2:] {
		if obj.Mesh != h.handrail {
			t.Fatal("missing handrail")
		}
		m := stairRail()
		for i := 0; i < len(m.Vertices); i += m.Format.Floats() {
			p := obj.Transform.Mul4x1(vec(m.Vertices[i : i+3]).Vec4(1))
			if mgl32.Abs(p[0]) < stairClearance+(clearance-bedRadius)-.0001 {
				t.Fatal("rail inside the player sweep", p)
			}
		}
	}
	m := stairStone()
	for _, indices := range [][]uint32{m.Indices, m.LODs[0].Indices} {
		// At both detail levels the front edge of each nosing should
		// project the same distance past the tiled face.
		for i := range steps {
			top := float32(i+1)*rise + treadTop
			front := float32(10)
			for _, index := range indices {
				j := int(index) * m.Format.Floats()
				p := vec(m.Vertices[j : j+3])
				if p[1] >= top-.014 && p[1] <= top+.0001 {
					front = min(front, p[2])
				}
			}
			if mgl32.Abs(front-(float32(i)*tread-nosing)) > .002 || mgl32.Abs(h.rainHeight(0, stairZ+front+.003)-highStreet-top) > .0001 {
				t.Fatal("rain and mesh disagree at step", i, front, top)
			}
		}
	}
}
