package game

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/graphics/render"
)

// Use the same signed longitudinal parameter as boatBreadth. Both
// polynomials describe the waterline, below the flared topsides.
func (f *fleet) hulls(dst []render.WaterlineHull) []render.WaterlineHull {
	const c = hullBeam * waterScale
	for i := range f {
		b := &f[i]
		dst = append(dst, render.WaterlineHull{
			Center: mgl32.Vec2{b.center[0], b.center[2]}, Along: mgl32.Vec2{b.along[0], b.along[2]},
			HalfLength: hullHalf * waterScale, DistanceScale: 1,
			HalfBeam: c, Clip: hullHalf*waterScale + 3,
			Stern: [4]float32{0, -.39 * c, 0, -.055 * c}, Bow: [4]float32{0, -.70 * c, -.278 * c},
		})
	}
	return dst
}

func (b skiffPose) hull() render.WaterlineHull {
	// Expand skiffBreadth at the resting plane. The skiff has a much
	// narrower band of disturbed water than the two sailing hulls.
	const c = skiffFlare
	width := [4]float32{(.517*.26 - .159) * c, -.517 * c, -.517 * .26 * c}
	return render.WaterlineHull{
		Center: mgl32.Vec2{b.center[0], b.center[2]}, Along: mgl32.Vec2{b.cs, -b.sn},
		HalfLength: skiffHalf * skiffScale, DistanceScale: 2.6,
		HalfBeam: (.043 + .517 + .159) * c, Clip: 5, Stern: width, Bow: width,
	}
}
