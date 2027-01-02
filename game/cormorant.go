package game

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Offsets are in hull space. Support the feet on the middle thwart and
// keep the bag ahead of the lamp, on the quay side of the oars.
var skiffLoads = [...]shipment{
	{"cormorant", -.05, .309, .065, birdSpan, vec{1.63, 1.61, 1.49}},
	{"creel", -1.09, .232, .173, .365, white},
}

func (s *harbor) loadPerch(upload func(*assets.Mesh, *cargoPiece) error) error {
	if !s.skiffFits() {
		return nil
	}
	for i, dst := range []*cargoPiece{&s.skiff.bird, &s.skiff.bag} {
		q := skiffLoads[i]
		mesh, err := cargoMesh(q.name)
		if err != nil {
			return fmt.Errorf("skiff %s: %w", q.name, err)
		}
		*dst = q.fit(mesh.Bounds)
		dst.transform = mgl32.Translate3D(0, .346, 0).Mul4(dst.transform)
		if err := upload(mesh, dst); err != nil {
			return err
		}
	}
	return nil
}

const (
	chest = iota
	neck
	portWing
	starboardWing
	portWrist
	starboardWrist
	feet
	tail
	birdJointCount
)

// Skin the original drying pose in its own metre coordinates. The
// outer primaries flex from the wrist after the shoulder reverses.
func featherWeights(m *gfx.MeshData) {
	stride := m.Format.Floats()
	m.Skin = make([]gfx.Influence, len(m.Vertices)/stride)
	for i := range m.Skin {
		v := vec(m.Vertices[i*stride : i*stride+3])
		x, y, z := mgl32.Abs(v[0]), v[1], v[2]
		var first, second uint16
		var w, f float32
		switch {
		case y < .2 && z > -.052:
			first = feet
			w = ease((.16-y)/.094) * ease((z+.052)/.051)
		case y < .295 && z < -.052:
			first = tail
			w = ease((.26-y)/.142) * ease((-z-.052)/.115)
		case x > .11 && y < .678:
			first, second = portWing, portWrist
			if v[0] > 0 {
				first, second = starboardWing, starboardWrist
			}
			w = ease((x-.11)/.112) * ease((y-.18)/.06)
			f = w * ease((x-.293)/.137)
		default:
			first = neck
			w = ease((y - .507) / .184)
		}
		m.Skin[i] = gfx.Influence{Joints: [4]uint16{chest, first, second}, Weights: [4]float32{1 - w, w - f, f}}
	}
}

func pivotAt(q vec, r mgl32.Mat4) mgl32.Mat4 {
	r.SetCol(3, q.Sub(r.Mat3().Mul3x1(q)).Vec4(1))
	return r
}

func poseBird(j []mgl32.Mat4, t, u, effort, pulse float32) {
	j[chest] = mgl32.Ident4()
	// The source bird faces to one side. Look forward, counter-rotate
	// the head as the breast tips down, and trail the feet behind it.
	look := ease((t-.22)/.82) * ease((flightPeriod-.35-t)/.72)
	head := mgl32.HomogRotate3DX(-1.17 * u).Mul4(mgl32.HomogRotate3DY(.69 * look))
	j[neck] = pivotAt(vec{-.013, .643, .149}, head)
	j[feet] = pivotAt(vec{0, .096, .02}, mgl32.HomogRotate3DX(1.53*u))
	j[tail] = pivotAt(vec{0, .228, -.098}, mgl32.HomogRotate3DX(-.63*u))
	// First raise the wings while planted, flare again just before
	// landing and keep them nearly level during the two glides.
	flare := ease((t-liftOff+.36)/.36) * ease((touchDown+.48-t)/.48)
	lag := float32(math.Cos(float64(t-liftOff)*2*math.Pi*3.75 - .74))
	for i, side := range [...]float32{-1, 1} {
		lift := .68*flare*(1-u) + u*(.09+.61*effort*pulse)
		shoulder := mgl32.HomogRotate3DX(-1.31 * u).Mul4(mgl32.HomogRotate3DZ(side * lift)).Mul4(mgl32.HomogRotate3DX(1.31 * u))
		j[portWing+i] = pivotAt(vec{side * .119, .482, .021}, shoulder)
		bend := .42*effort*(lag-pulse) - .055
		wrist := mgl32.HomogRotate3DY(side * bend * u).Mul4(mgl32.HomogRotate3DZ(side * .18 * u))
		j[portWrist+i] = j[portWing+i].Mul4(pivotAt(vec{side * .343, .471, .026}, wrist))
	}
}
