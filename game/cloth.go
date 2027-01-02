package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
	"github.com/trogonengine/trogon/graphics/render/lighting/dynamicgi/windfield"
	"github.com/trogonengine/trogon/simulation/physics/cloth"
)

const clothHz = 120

// Positions are in world metres. Only the points attached to the rig
// follow it directly. All others retain momentum as the hull pitches.
type sailCloth struct {
	solver                  cloth.Solver
	rest, pos, prev, normal [sailCount]vec
	pinned                  [sailCount]bool
	links                   []cloth.Link
	ties                    []cloth.Tether
	faces                   [][3]int
	jib                     bool
	lastPose                mgl32.Mat4
	tick                    int64
}

func (c *sailCloth) build(cut sailCut) {
	c.jib = cut.jib
	for j := 0; j <= sailDiv; j++ {
		for i := 0; i <= sailDiv-j; i++ {
			k := sailIndex(i, j)
			c.rest[k] = cut.point(float32(i)/sailDiv, float32(j)/sailDiv)
			// Mainsail luff on the mast, jib luff on the forestay.
			// Both ends of the foot are tied down on each sail.
			c.pinned[k] = (!cut.jib && i == 0) || (cut.jib && i+j == sailDiv) || j == 0 && (i == 0 || i == sailDiv)
		}
	}
	link := func(a, b int, stiffness float32) {
		if c.pinned[a] && c.pinned[b] {
			return
		}
		d := c.rest[b].Sub(c.rest[a])
		// The fabric has more fullness across the sail than along
		// the vertical grain. Pressure takes up this slack first.
		d[0] *= 1.046
		d[1] *= 1.002
		c.links = append(c.links, cloth.Link{A: a, B: b, Length: d.Len(), Stiffness: stiffness})

	}
	// A tensile limit from each corner and the matching point on
	// the luff keeps the load from stretching the few links at a pin.
	// A slack tie does nothing, so folds can still travel through it.
	for j := 0; j < sailDiv; j++ {
		luff := sailIndex(0, j)
		if cut.jib {
			luff = sailIndex(sailDiv-j, j)
		}
		for i := 0; i <= sailDiv-j; i++ {
			k := sailIndex(i, j)
			if c.pinned[k] {
				continue
			}
			for index, anchor := range [...]int{0, sailDiv, sailCount - 1, luff} {
				if j == 0 && index == 3 {
					continue
				}
				d := c.rest[k].Sub(c.rest[anchor])
				d[0] *= 1.057
				d[1] *= 1.007
				c.ties = append(c.ties, cloth.Tether{Anchor: anchor, Point: k, Limit: d.Len()})
			}
		}
	}
	for j := 0; j < sailDiv; j++ {
		for i := 0; i < sailDiv-j; i++ {
			a, b, d := sailIndex(i, j), sailIndex(i+1, j), sailIndex(i, j+1)
			c.faces = append(c.faces, [3]int{a, b, d})
			link(a, b, .95)
			link(a, d, .96)
			link(b, d, .82)
			if i+j+2 <= sailDiv {
				e := sailIndex(i+1, j+1)
				c.faces = append(c.faces, [3]int{b, e, d})
				link(a, e, .75) // shear in the opposite diagonal
				// Longer, softer links resist folding back on itself.
				link(a, sailIndex(i+2, j), .14)
				link(a, sailIndex(i, j+2), .17)
				link(sailIndex(i+2, j), sailIndex(i, j+2), .11)
			}
		}
	}
}

func (c *sailCloth) normals() {
	clear(c.normal[:])
	for _, f := range c.faces {
		a, b, d := f[0], f[1], f[2]
		n := c.pos[b].Sub(c.pos[a]).Cross(c.pos[d].Sub(c.pos[a]))
		c.normal[a] = c.normal[a].Add(n)
		c.normal[b] = c.normal[b].Add(n)
		c.normal[d] = c.normal[d].Add(n)
	}
	for i, n := range c.normal {
		if n.LenSqr() < 1e-12 {
			n = c.lastPose.Col(2).Vec3()
		}
		c.normal[i] = n.Normalize()
	}
}

func (c *sailCloth) advance(cut sailCut, pose mgl32.Mat4, w weather.Wind) {
	tick := int64(math.Round(float64(w.Seconds) * clothHz))
	steps := int(tick - c.tick)
	// Bound catch-up after a long suspension or a seek. Settle a new
	// sail in its local wind before the first visible frame.
	if c.links == nil || steps < 0 || steps > clothHz/5 {
		if c.links == nil {
			c.build(cut)
		}
		for i, p := range c.rest {
			q := pose.Mul4x1(p.Vec4(1)).Vec3()
			c.pos[i], c.prev[i] = q, q
		}
		c.lastPose = pose
		steps = clothHz / 2
	}
	for n := 1; n <= steps; n++ {
		at := w
		at.Seconds -= float32(steps-n) / clothHz
		c.step(pose, float32(n)/float32(steps), at)
	}
	c.tick, c.lastPose = tick, pose
}

func (c *sailCloth) step(pose mgl32.Mat4, alpha float32, w weather.Wind) {
	const dt = float32(1.0 / clothHz)
	field := windfield.Pack(w)
	c.normals()
	for i, x := range c.pos {
		if c.pinned[i] {
			p := c.rest[i].Vec4(1)
			from := c.lastPose.Mul4x1(p).Vec3()
			to := pose.Mul4x1(p).Vec3()
			c.prev[i] = x
			c.pos[i] = from.Add(to.Sub(from).Mul(alpha))
			continue
		}
		// Two-sided pressure acts normal to the *current* panel. The
		// apparent wind subtracts the particle's own velocity, including
		// the boat's translation, so a turn can unload and refill cloth.
		flow := windfield.Offset(&field, gfx.WindBend{Sway: 1, Flutter: .25}, x, 0, 1).Sub(x).Mul(13)
		c.pos[i] = cloth.Advect(x, c.prev[i], c.normal[i], flow, vec{0, -9.81, 0}, dt, 1.82, 2.324)
		c.prev[i] = x
	}
	point := func(x, y float32) vec { return pose.Mul4x1(mgl32.Vec4{x, y, 0, 1}).Vec3() }
	rods := [2]cloth.Capsule{
		{A: point(-.1, -.72), B: point(-.1, 5.12), Radius: .051},
		{A: point(-.1, -.06), B: point(2.56, -.06), Radius: .041},
	}
	if c.jib {
		rods[1].Radius = 0
	}
	c.solver.Project(c.pos[:], c.pinned[:], c.links, c.ties, rods[:], c.faces, .022, 6)
}
