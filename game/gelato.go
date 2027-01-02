package game

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
	"github.com/trogonengine/trogon/graphics/render/lighting/dynamicgi/windfield"
)

const (
	cartLength    = 1.72
	counterY      = .988
	servingY      = 1.013
	poleX         = -.066
	poleZ         = -.258
	parasolRadius = 1.155
	parasolPanels = 12
	parasolTop    = 2.412
	parasolDrop   = .386
)

type gelatoCart struct {
	body, sundae, cones                    cargoPiece
	sign                                   gfx.MaterialID
	canvas, valance, fittings, tray, bulbs gfx.MeshID
	fabricIndex                            int
}

func (s *harbor) loadGelato(upload func(*assets.Mesh, *cargoPiece) error) error {
	c := &s.gelato
	for _, q := range []struct {
		p    *cargoPiece
		name string
		size float32
		base vec
		turn float32
	}{
		{&c.body, "gelados", cartLength, vec{0, -.005, 0}, 0},
		{&c.sundae, "taca", .243, vec{-.436, servingY, .264}, .075},
		{&c.cones, "casquinhas", .288, vec{.39, servingY, .264}, -.131},
	} {
		m, err := cargoMesh(q.name)
		if err != nil {
			return fmt.Errorf("gelato %s: %w", q.name, err)
		}
		p := q.p
		*p = shipment{name: q.name, size: q.size, yaw: q.turn, tint: white}.fit(m.Bounds)
		frame := cartFrame()
		if p == &c.body {
			p.x, p.z, p.yaw = cartX, cartZ, cartYaw
			p.sin, p.cos = frame[8], frame[0]
			// The square is empty in the default stage. Keep custom palm beds clear.
			if !s.vehicleFits(p) {
				return nil
			}
		}
		p.transform = frame.Mul4(mgl32.Translate3D(q.base[0], q.base[1], q.base[2])).Mul4(p.transform)
		if err := upload(m, p); err != nil {
			return fmt.Errorf("gelato %s: %w", q.name, err)
		}
	}
	return nil
}

// A narrow serving ledge clears all four lids. Each end has a brass guard.
func gelatoTray() *gfx.MeshData {
	m := detailMesh{&gfx.MeshData{Label: "gelato serving board", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	m.block(vec{1, .88, .745}, vec{-.056, (counterY + servingY) * .5, .264}, vec{.684, (servingY - counterY) * .5, .103}, .007)
	return m.MeshData
}

func canopyPoint(panel int, u, v float32) vec {
	angle := 2 * math.Pi * (float64(panel) + float64(u)) / parasolPanels
	sn, cs := math.Sincos(angle)
	r := float32(parasolRadius) * v
	sag := 4 * u * (1 - u)
	return vec{poleX + r*float32(cs), parasolTop - parasolDrop*v - .046*sag*v*(1-v), poleZ + r*float32(sn)}
}

func gelatoCanvas(hem bool) *gfx.MeshData {
	m := &gfx.MeshData{Label: "striped parasol", Format: gfx.MeshPosNormalUVTangentUV1Color}
	for i := range parasolPanels {
		tint, edge := vec{.926, .06, .032}, vec{.978, .8, .48}
		if i%2 == 0 {
			tint, edge = vec{1, .857, .633}, vec{.777, .074, .037}
		}
		// Order the corners so that the crown faces up and the valance faces out.
		if !hem {
			coloredPatch(m, 12, 6, func(u, v float32) (vec, vec) {
				return canopyPoint(i, u, .016+.984*v), tint.Mul(.88 + .12*4*u*(1-u))
			})
			continue
		}
		for j := range 2 {
			coloredPatch(m, 12, 2, func(u, v float32) (vec, vec) {
				p := canopyPoint(i, u, 1)
				drop := .115 + .088*4*u*(1-u)
				y, c := v*(drop-.014), tint
				if j == 1 {
					y, c = drop-.014+.014*v, edge
				}
				p[1] -= y
				return p, c
			})
		}
	}
	return m
}

// Keep the enamel parallel to the counter, just clear of the cabinet
// face at z=0.320. The artwork is packed square but painted at 1024:320.
const (
	signWidth  = .88
	signHeight = signWidth * 320 / 1024
	signDepth  = .326
)

func cartSignCenter() vec { return vec{.11, .663, signDepth} }

func gelatoBrass() *gfx.MeshData {
	m := detailMesh{&gfx.MeshData{Label: "cart fittings", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	tint := vec{1, .87, .666}
	// Reconnect the imported handle with a pair of brass standoffs.
	for _, z := range []float32{-.272, .258} {
		m.rod(tint, .016, vec{.681, .894, z}, vec{.842, .894, z})
		m.block(tint, vec{.702, .894, z}, vec{.008, .043, .035}, .006)
	}
	center := cartSignCenter()
	m.block(tint, center.Sub(vec{0, 0, .0055}), vec{signWidth/2 + .005, signHeight/2 + .005, .005}, .004)
	// The fastener marks in the artwork sit 457 pixels off centre.
	for _, side := range []float32{-1, 1} {
		m.dome(tint, center.Add(vec{side * 457 * signWidth / 1024, 0, 0}), vec{.009, .009, .005})
	}
	for _, x := range []float32{-.727, .615} {
		m.rod(tint, .006, vec{x, 1.007, .17}, vec{x, 1.033, .17}, vec{x, 1.033, .357}, vec{x, 1.007, .357})
	}
	m.rod(tint, .022, vec{poleX, counterY, poleZ}, vec{poleX, parasolTop + .015, poleZ})
	for _, y := range []float32{1.01, 1.734, 2.036, 2.379} {
		m.rod(tint, .038, vec{poleX, y - .017, poleZ}, vec{poleX, y + .017, poleZ})
	}
	m.dome(tint, vec{poleX, parasolTop + .034, poleZ}, vec{.052, .053, .052})
	for i := range parasolPanels {
		m.rod(tint, .007, canopyPoint(i, 0, .01).Sub(vec{0, .012, 0}), canopyPoint(i, 0, 1).Sub(vec{0, .012, 0}))
		m.rod(tint, .008, vec{poleX, 1.736, poleZ}, canopyPoint(i, 0, .55).Sub(vec{0, .014, 0}))
		b := canopyPoint(i, 0, .84)
		m.rod(iron, .012, b, b.Sub(vec{0, .19, 0}))
		m.rod(tint, .024, b.Sub(vec{0, .164, 0}), b.Sub(vec{0, .198, 0}))
	}
	return m.MeshData
}

func gelatoLights() *gfx.MeshData {
	m := detailMesh{&gfx.MeshData{Label: "parasol bulbs", Format: gfx.MeshPosNormalUVTangentUV1Color}}
	for i := range parasolPanels {
		b := canopyPoint(i, 0, .84).Sub(vec{0, .222, 0})
		coloredPatch(m.MeshData, 8, 6, func(u, v float32) (vec, vec) {
			sn, cs := math.Sincos(float64(u) * 2 * math.Pi)
			y, r := math.Sincos((float64(v) - .5) * 3.119)
			return b.Add(vec{.034 * float32(cs*r), .038 * float32(y), -.034 * float32(sn*r)}), white
		})
	}
	return m.MeshData
}

func (s *harbor) parkGelato() {
	first, light := len(s.objects), len(s.lights)
	c := &s.gelato
	if c.body.mesh == 0 {
		return
	}
	for _, p := range []*cargoPiece{&c.body, &c.sundae, &c.cones} {
		s.objects = append(s.objects, gfx.Instance{Mesh: p.mesh, Material: p.material, Color: p.tint.Vec4(1), Transform: p.transform})
	}
	frame := cartFrame()
	at := func(x, y, z float32) vec { return frame.Mul4x1(vec{x, y, z}.Vec4(1)).Vec3() }
	rot := frame.Mat3().Mat4()
	s.add(c.tray, s.wood, white, at(0, 0, 0), white, rot)
	s.add(c.fittings, s.bronze, white, at(0, 0, 0), white, rot)
	s.add(s.panel, c.sign, white, frame.Mul4x1(cartSignCenter().Vec4(1)).Vec3(), vec{signWidth / 2, signHeight / 2, 1}, rot)
	s.add(c.bulbs, s.opal, white, at(0, 0, 0), white, rot)
	s.add(c.canvas, s.canvas, white, at(0, 0, 0), white, rot)
	c.fabricIndex = len(s.objects)
	s.add(c.valance, s.canvas, white, at(0, 0, 0), white, rot)
	s.lights = append(s.lights, gfx.Light{Type: gfx.LightRect, Position: at(-.05, 1.861, .315), Direction: vec{0, -1, 0}, Width: 1.53, Height: .38, Intensity: 2.68, Range: 2.175, Color: vec{1, .84, .634}})
	s.liftBlock(first, light, highStreet)
}

// The wind bends only the free hem. Pin the rib ends and leave the pole,
// counter and shade footprint fixed in cart space.
func (c *gelatoCart) breeze(objects []gfx.Instance, w weather.Wind) {
	if c.fabricIndex == 0 {
		return
	}
	fabric := &objects[c.fabricIndex]
	edge := float32(parasolTop - parasolDrop)
	p := fabric.Transform.Mul4x1(vec{poleX, edge, poleZ}.Vec4(1)).Vec3()
	field := windfield.Pack(w)
	load := windfield.Offset(&field, gfx.WindBend{Sway: 1}, p, 0, 0).Sub(p)
	// Express shear as a small offset at the valance relative to its top.
	shear := mgl32.Ident4()
	shear[4] = -.045 * load[0]
	shear[6] = -.045 * load[2]
	edge += fabric.Transform[13]
	shear[12] = -edge * shear[4]
	shear[14] = -edge * shear[6]
	fabric.Transform = shear.Mul4(fabric.Transform)
}

func (c *gelatoCart) rain(x, z float32) float32 {
	if c.body.mesh == 0 || mgl32.Abs(z-cartZ) > 1.5 || mgl32.Abs(x-cartX) > 1.5 {
		return 0
	}
	v := c.body.local(x, z).Sub(mgl32.Vec2{poleX, poleZ})
	if v.LenSqr() > parasolRadius*parasolRadius {
		return 0
	}
	r := v.Len() / parasolRadius
	a := float32(math.Atan2(float64(v[1]), float64(v[0])) * (parasolPanels / (2 * math.Pi)))
	u := a - float32(math.Floor(float64(a)))
	return parasolTop - parasolDrop*r - .046*4*u*(1-u)*r*(1-r)
}
