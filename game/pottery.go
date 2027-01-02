package game

import (
	"math"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Wheel-thrown pots share the soil height and the opening at the top.
// Keep the recessed soil with the fixed pot when a player brushes the leaves.
func terracottaPot(fluted bool) *gfx.MeshData {
	profile := []ring{
		{.129, 0}, {.15, .004}, {.154, .022}, {.15, .03},
		{.155, .049}, {.209, .213}, {.22, .311}, {.219, .328},
		{.23, .334}, {.232, .343}, {.226, .35}, {.22, .351},
		{.219, .362}, {.228, .372}, {.224, .38}, {.213, .383},
		{.204, .407},
	}
	if fluted {
		profile = []ring{
			{.135, 0}, {.154, .003}, {.157, .02}, {.149, .032},
			{.155, .05}, {.212, .119}, {.246, .204}, {.25, .281},
			{.247, .315}, {.234, .349}, {.211, .38}, {.199, .396},
			{.199, .405},
		}
	}
	lip := len(profile)
	profile = append(profile, ring{.203, .411}, ring{.217, .414}, ring{.219, .424},
		ring{.216, .432}, ring{.231, .439}, ring{.234, .483}, ring{.23, .49},
		ring{.222, .494}, ring{.2, .493}, ring{.194, .484}, ring{.19, .453},
		ring{.19, .441}, ring{.187, .437}, ring{.123, .447}, ring{.001, .451})
	const steps = 80
	body := revolved("terracotta planter", steps, len(profile), func(i int, angle float64) ring {
		r := profile[i]
		r.radius += .0012 * float32(math.Sin(3*angle+float64(r.height)))
		if fluted && i >= 4 && i < lip-1 {
			relief := math.Sin(math.Pi * float64(i-4) / float64(lip-6))
			r.radius += .006 * float32(relief*math.Cos(16*angle))
		}
		return r
	})
	m := &gfx.MeshData{Label: body.Label, Format: gfx.MeshPosNormalUVTangentUV1Color, Indices: body.Indices}
	for k := 0; k < len(body.Vertices); k += body.Format.Floats() {
		v := body.Vertices[k : k+body.Format.Floats()]
		row := k / body.Format.Floats() / (steps + 1)
		c := vec{1, .92, .83}
		if fluted {
			c = vec{.89, .95, .97}
		}
		switch {
		case row >= lip+12:
			c = vec{.112, .173, .134}
		case row > lip+8:
			c = c.Mul(.54)
		case row == lip+7 || row == lip+8 || row == lip+2:
			c = vec{1, 1, .98}
		case row == lip+4 || row == lip || row == 3:
			c = c.Mul(.62)
		case row < 3:
			c = c.Mul(.77)
		}
		m.Vertices = append(m.Vertices, v...)
		m.Vertices = append(m.Vertices, 0, 0, c[0], c[1], c[2], 1)
	}
	return m
}
