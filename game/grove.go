package game

import (
	"math"
	"math/rand/v2"

	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
)

// Batch leafy shoots and trunks together in each spatial cell. Positions
// stay in the same local coordinate system as the eroded shelf.
type grove struct {
	mesh    *gfx.MeshData
	r       *rand.Rand
	distant bool
	silver  bool
}

func groveDir(a float64) vec {
	s, c := math.Sincos(a)
	return vec{float32(s), 0, float32(c)}
}

func (g grove) vertex(p, n, t vec, u, v float32, color vec) {
	g.mesh.Vertices = append(g.mesh.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], u, v, t[0], t[1], t[2], 1, 0, 0, color[0], color[1], color[2], 1)
}

func (g grove) quad(i, j uint32) {
	g.mesh.Indices = append(g.mesh.Indices, i, j, i+1, i+1, j, j+1)
}

const stemSides = 4

func (g grove) stem(root, tip vec, r0, r1 float32) {
	up := tip.Sub(root).Normalize()
	x := up.Cross(vec{0, 0, 1}).Normalize()
	z := x.Cross(up)
	first := uint32(len(g.mesh.Vertices) / gfx.MeshExtraVertexFloats)
	bark := vec{.232, .148, .094}
	startU, endU := float32(.5), float32(.5)
	if g.silver {
		bark = vec{.654, .607, .50}
		startU, endU = .023, .47
	}
	for k := range stemSides {
		d := groveDir(float64(k) * 2 * math.Pi / stemSides)
		n := x.Mul(d[0]).Add(z.Mul(d[2]))
		t := up.Cross(n)
		v := float32(0)
		if g.silver {
			v = .005 + float32(k)*.007
		}
		g.vertex(root.Add(n.Mul(r0)), n, t, startU, v, bark.Mul(.76))
		g.vertex(tip.Add(n.Mul(r1)), n, t, endU, v, bark)
		g.quad(first+uint32(k*2), first+uint32((k+1)%stemSides*2))
	}
}

// The sprays face out around the axis of a shoot. Their corners share
// the rounded lighting of the lobe, even where they overlap. In particular
// the far side must not reverse the sky-facing normals on the near side.
func (g grove) tuft(center vec, width, height float32, tint vec) {
	g.sprays(center, width, height, tint, true)
}

// Small shoots share the rounded lighting profile but omit the middle
// vertex of each spray, halving their triangle count.
func (g grove) sprig(center vec, width, height float32, tint vec) {
	g.sprays(center, width/1.15, height/1.19, tint, false)
}

func (g grove) sprays(center vec, width, height float32, tint vec, curved bool) {
	uvs := [...][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {.5, .5}}
	count := 4
	if curved {
		count++
	}
	phase := g.r.Float64() * 2 * math.Pi
	sectors := 3
	if g.silver && curved {
		// Birch crowns seen against the sky need a fourth overlapping
		// face so an edge-on shoot cannot hang out of the silhouette.
		sectors = 4
	}
	for i := range sectors {
		out := groveDir(phase + float64(i)*2*math.Pi/float64(sectors))
		side := vec{out[2], 0, -out[0]}
		start := uint32(len(g.mesh.Vertices) / gfx.MeshExtraVertexFloats)
		slouch := float32(0)
		if i < 3 {
			slouch = (g.r.Float32() - .5) * .77
		}
		if g.silver {
			slouch *= .71
		}
		for k, uv := range uvs[:count] {
			edge, lift := uv[0]*2-1, uv[1]*2-1
			radius := float32(.17) - lift*.24
			if !curved {
				radius = .19 - lift*.44
			}
			if k == 4 {
				radius = .59
			}
			if g.silver {
				radius *= .63
			}
			p := center.Add(side.Mul((edge*1.15 - lift*slouch) * width)).Add(out.Mul(width * radius))
			p[1] += height * (1.19*lift + edge*slouch)
			n := out.Mul(.38 + radius).Add(side.Mul(edge * 1.03)).Add(vec{0, 1.02 + lift*1.16, 0}).Normalize()
			t := side.Sub(n.Mul(n.Dot(side))).Normalize()
			c := tint.Mul(.524 + .408*lift)
			g.vertex(p, n, t, uv[0]*.5, .5+.5*(leafBase+(1-leafBase)*uv[1]), c)
		}
		if !curved {
			g.mesh.Indices = append(g.mesh.Indices, start, start+1, start+2, start, start+2, start+3)
			continue
		}
		for k := range uint32(4) {
			g.mesh.Indices = append(g.mesh.Indices, start+k, start+(k+1)%4, start+4)
		}
	}
}

func (g grove) birch(root vec, h float32) {
	if g.distant {
		h *= 1.11
	} else {
		h *= 1.345
	}
	a := g.r.Float64() * math.Pi * 2
	fork := root.Add(groveDir(a).Mul((g.r.Float32() - .5) * h * .24))
	fork[1] += h * (.215 + .106*g.r.Float32())
	birch := g
	birch.silver = true
	birch.stem(root, fork, h*.026, h*.016)
	leader := fork.Add(groveDir(a + 1.63).Mul(.074 * h))
	leader[1] += h * .244
	birch.stem(fork, leader, h*.016, h*.011)
	c := blend(vec{.084, .169, .068}, vec{.356, .237, .048}, g.r.Float32())
	spread := .159 + .121*g.r.Float32()
	for i := range 4 {
		d := groveDir(a + float64(i)*2.4)
		f := float32(i) / 3
		joint := blend(fork, leader, f)
		elbow := joint.Add(d.Mul(h * spread * (.21 + .36*g.r.Float32())))
		elbow[1] += h * (.102 + .05*f)
		birch.stem(joint, elbow, h*(.009+.003*f), h*.006)
		tip := joint.Add(d.Mul(h * spread * (1.12 - .84*f*f)))
		tip[1] = root[1] + h*(.48+.356*f+.107*g.r.Float32())
		g.stem(elbow, tip, h*.007, h*.003)
		birch.tuft(tip, h*(.181+.071*g.r.Float32()), h*(.129+.054*g.r.Float32()), c.Mul(.69+.4*f))
		offshoot := blend(elbow, tip, .57).Add(vec{d[2], .44, -d[0]}.Mul(h * .088))
		if g.distant {
			g.sprig(offshoot, h*.219, h*.208, c.Mul(.52+.39*f))
		} else {
			birch.tuft(offshoot, h*.154, h*.127, c.Mul(.52+.39*f))
			// Fine outer shoots trail beyond the heavier branches.
			fringe := tip.Add(vec{-d[2], -.42, d[0]}.Mul(.109 * h))
			small := birch
			small.r = rand.New(rand.NewPCG(184, uint64(math.Float32bits(tip[0]))))
			small.tuft(fringe, .131*h, .103*h, c.Mul(.75+.33*f))
		}
	}
}

// Rounded broadleaf crowns cover the humid slopes above the roofs.
// Three tufts lean out from a low fork and a fourth catches the sun.
// The stem remains visible through gaps, even on the downhill side.
func (g grove) canopy(root vec, h float32) {
	h *= 1 - .82*lowBank(root[0], root[2]+coastZ)
	a := g.r.Float64() * 2 * math.Pi
	top := root.Add(groveDir(a).Mul(h * .105))
	top[1] += h * .68
	g.stem(root, top, h*.031, h*.008)
	tint := blend(vec{.052, .145, .097}, vec{.223, .273, .083}, g.r.Float32())
	for i := range 4 {
		pos := top
		if i < 3 {
			pos = pos.Add(groveDir(a + float64(i)*2.094).Mul(h * (.215 + .095*g.r.Float32())))
			pos[1] -= h * (.025 + .143*g.r.Float32())
		} else {
			pos[1] += .135 * h
		}
		size := h * (.27 + .112*g.r.Float32())
		g.sprig(pos, size*1.34, size, tint.Mul(.71+.115*float32(i)))
	}
}

// Build a tapered, wind-shaped trunk. Stagger the tiers, with the
// lowest boughs swept down and the leading shoots held close at the tip.
func (g grove) fir(root vec, h float32) {
	levels := 11
	h *= 1.60
	if g.distant {
		h *= .734
		levels = 7
	}
	phase := g.r.Float64() * 2 * math.Pi
	lean := groveDir(phase).Mul(.049 * h).Add(vec{0, 0, .053 * h})
	top := root.Add(lean)
	top[1] += h * .964
	g.stem(root, top, h*.018, h*.0027)
	c := blend(vec{.042, .081, .069}, vec{.117, .138, .077}, g.r.Float32())
	rad := h * (.154 + .081*g.r.Float32())
	skirt := .304 + .237*g.r.Float32()
	if !g.distant {
		// Stubs below the living crown catch light on the shaded trunk.
		for k := range 3 {
			point := blend(root, top, skirt*(.43+.14*float32(k)))
			end := point.Add(groveDir(phase + float64(k)*2.3).Mul(h * (.102 - .018*float32(k))))
			end[1] += h * (.014*float32(k) - .016)
			g.stem(point, end, h*.0056, h*.0013)
		}
	}
	for j := range levels {
		f := float32(j) / float32(levels-1)
		whorl := skirt + (.985-skirt)*f
		center := blend(root, top, whorl)
		for k := range 4 {
			out := groveDir(phase + float64(j)*2.41 + float64(k)*math.Pi/2)
			side := vec{out[2], 0, -out[0]}
			w := rad * (1 - .854*f) * (.675 + .72*g.r.Float32())
			length := h * (.25 - .131*f) * (.795 + .47*g.r.Float32())
			slope := (g.r.Float32() - .5) * .41
			base := uint32(len(g.mesh.Vertices) / gfx.MeshExtraVertexFloats)
			for _, edge := range [...]float32{-1, 1} {
				for _, v := range [...]float32{0, 1} {
					p := center.Add(side.Mul(edge * w)).Add(out.Mul(w * (.63 - .62*v)))
					p[1] += length * (v - .82 + edge*slope)
					n := out.Mul(.84).Add(side.Mul(edge * 1.35)).Add(vec{0, .69 + v*.9, 0}).Normalize()
					t := side.Sub(n.Mul(n.Dot(side))).Normalize()
					tint := c.Mul((.52 + .39*f + .15*v) * (.62 + .73*g.r.Float32()))
					g.vertex(p, n, t, .75+edge*.25, .5+.5*(leafBase+(1-leafBase)*v), tint)
				}
			}
			g.quad(base, base+2)
		}
	}
}

func (g grove) scrub(root vec, h float32) {
	h *= understoryCover(root[0], root[2]+coastZ) * (1 - .76*lowBank(root[0], root[2]+coastZ))
	x, z := root[0], root[2]+coastZ
	warm := ease(.17 + .62*g.r.Float32() + .42*coastNoise(x*.28, z*.29))
	c := blend(vec{.097, .188, .119}, vec{.31, .335, .076}, warm)
	a := g.r.Float64() * 2 * math.Pi
	axis := groveDir(a)
	// Two overlapping lobes break up the profile of each bush. Across the
	// bay these project to just a few pixels, so omit the centre vertices.
	for k := range 2 {
		center := root.Add(axis.Mul((.45 - .9*float32(k)) * h))
		center[1] += h * (.29 + .22*float32(k))
		width := h * (.92 + .33*g.r.Float32())
		color := c.Mul(.67 + .34*float32(k))
		if g.distant {
			g.sprig(center, width*1.22, h*.95, color)
		} else {
			g.tuft(center, width, h*.77, color)
		}
	}
	// Flowering tips follow broad patches instead of a uniform sprinkle.
	if g.distant || z > 33 {
		return
	}
	bloom := coastNoise(x*.33+2, z*.34)
	if bloom > -.405 && bloom < .47 {
		return
	}
	petals := vec{.965, .62, .095}
	if bloom < 0 || coastNoise(x*.66+2, z*.73) > .19 {
		petals = vec{.675, .299, .784}
	}
	for k := range 3 {
		offset := groveDir(a + float64(k)*2.31)
		p := root.Add(offset.Mul(h * .33)).Sub(axis.Mul(h * .41))
		p[1] += h * (1.011 + .142*g.r.Float32())
		g.sprig(p, h*(.161+.152*g.r.Float32()), h*.147, petals)
	}
}

// A whole hillside can straddle the street and the camera frustum.
// Bin by root so views, reflections and shadow passes can skip the other
// side of town. Each tree stays intact even when it spans a cell boundary.
const groveCellSize = 32

func (a shelf) acrossBay() bool { return a.step != villageStep && a.z < -32 }

// Keep the original planting origin and seed independent of offshore work.
func (a shelf) upland() shelf {
	if a.step == villageStep && a.z < -32 {
		a.rows -= seabedRows
		a.z = -14 - 64*villageStep
		a.heights = a.heights[seabedRows*a.cols:]
		a.sky = a.sky[seabedRows*a.cols:]
	}
	return a
}

func (a shelf) forest() []*gfx.MeshData {
	a = a.upland()
	if a.step > .3 {
		return nil
	}
	var parts []*gfx.MeshData
	cells := make(map[[2]int]*gfx.MeshData)
	r := rand.New(rand.NewPCG(704, uint64(a.rows)))
	at := func(root vec) grove {
		cell := [2]int{int(math.Floor(float64(root[0]) / groveCellSize)), int(math.Floor(float64(root[2]+coastZ) / groveCellSize))}
		m := cells[cell]
		if m == nil {
			m = &gfx.MeshData{Label: "coastal forest", Format: gfx.MeshPosNormalUVTangentUV1Color}
			cells[cell] = m
			parts = append(parts, m)
		}
		return grove{mesh: m, r: r, distant: a.acrossBay() || root[2]+coastZ >= 38 || root[0]*root[0] > 42*42}
	}
	a.plantSites(
		func(p vec, h float32) {
			g := at(p)
			if !a.acrossBay() && p[2]+coastZ < 4 {
				g.canopy(p, h*1.37)
			} else {
				g.birch(p, h)
			}
		},
		func(p vec, h float32) {
			g := at(p)
			z := p[2] + coastZ
			height := h * ridgeCover(p[0], z)
			if g.distant || p[1] > 5.3 || z < 4 {
				g.canopy(p, height*1.19)
			} else {
				g.fir(p, height)
			}
		},
		func(p vec, h float32) {
			g := at(p)
			if p[2]+coastZ < 4 {
				g.distant = true
			}
			g.scrub(p, h)
		},
	)
	a.groundCover(at)
	a.verge(at)
	return parts
}

// Keep placement independent of the random choices inside each crown.
func (a shelf) plantSites(birch, fir, scrub func(vec, float32)) {
	a = a.upland()
	r := rand.New(rand.NewPCG(392, uint64(a.cols)))
	// Sample trees and low brush independently. Use larger specimens on
	// the hill behind the square than on the little islands across the bay.
	scale := float32(1)
	if a.acrossBay() {
		scale = .70
	}
	for _, trees := range []bool{true, false} {
		gap := float32(1.17)
		if trees {
			gap = 3.45
		}
		span := int(math.Round(float64(gap * scale / a.step)))
		const reach = 5
		for j := reach; j < a.rows-span-reach; j += span {
			for i := reach; i < a.cols-span-reach; i += span {
				col, row := i+r.IntN(span), j+r.IntN(span)
				x, z := a.x+float32(col)*a.step, a.z+float32(row)*a.step
				k := row*a.cols + col
				y := a.heights[k]
				if y < .06 || (x-16.8)*(x-16.8)+(z+56.2)*(z+56.2) < 10 || (z > 18 && z < 48 && x > -21 && x < 21) {
					continue
				}
				if !a.acrossBay() {
					clearance := float32(.2)
					if trees {
						clearance = 1.3
					}
					if !gardenSite(x, z, y, clearance) {
						continue
					}
				}
				dx := a.heights[k-reach] - a.heights[k+reach]
				dz := a.heights[k-reach*a.cols] - a.heights[k+reach*a.cols]
				up := vec{dx, 2 * a.step * reach, dz}.Normalize()[1]
				cover := coverFraction(x, y, z, up)
				if !trees && !a.acrossBay() {
					// Additional low growth in the sheltered strip under the mangoes.
					cover *= 1 + .46*ease((x+40)/5)*ease((-16-x)/3)*ease((z-2)/4)*ease((26-z)/5)
				}
				patch := coastNoise(x*.19+4, z*.21)
				root := vec{x, y - .15, z - coastZ}
				if trees {
					if y < .65 || r.Float32() >= cover*(.74+.52*patch) {
						continue
					}
					h := (1.86 + 1.86*r.Float32()) * scale
					if coastNoise(x*.13, z*.17)+.56*r.Float32() > .21 {
						fir(root, h*1.14)
					} else {
						birch(root, h)
					}
				} else if r.Float32() < cover*(.736-.29*patch) {
					size := r.Float32()
					// Small stands of younger firs grow among the scrub.
					// Use the same site and random draw to keep other roots fixed.
					if !a.acrossBay() && y > .9 && coastNoise(x*.23+2, z*.265-3) > .53 && coastNoise(x*3.6, z*2.4) > .01 {
						fir(root, 1.73+size*1.74)
					} else {
						scrub(root, scale*(.365+.536*size)*(1-.24*patch))
					}
				}
			}
		}
	}
}

// The footprint of a clump is buried below its blades. Fan the tops
// outward and lift the shading normals toward the sky.
func (g grove) grass(terrain shelf, root vec, h float32, flower bool) {
	u := float32(0)
	if flower {
		u = .5
	}
	a := g.r.Float64() * 2 * math.Pi
	tint := blend(vec{.24, .332, .21}, vec{.63, .52, .314}, g.r.Float32())
	if flower {
		tint = vec{.488, .52, .457}
	}
	for i := range 3 {
		out := groveDir(a + float64(i)*2*math.Pi/3)
		side := vec{out[2], 0, -out[0]}
		start := uint32(len(g.mesh.Vertices) / gfx.MeshExtraVertexFloats)
		width := h * (1.07 + .38*g.r.Float32())
		top := h * (1.05 + .53*g.r.Float32())
		for _, edge := range [...]float32{-1, 1} {
			base := root.Add(side.Mul(width * edge)).Add(out.Mul(h * .23))
			surface := terrain.heightAt(base[0], base[2]+coastZ)
			// Let the downhill side reach the slope while the tips
			// rise from the centre, not from the lower end of a cliff.
			base[1] = min(root[1], surface-.062)
			for _, v := range [...]float32{0, 1} {
				p := base.Sub(out.Mul(h * .34 * v))
				p[1] += (root[1] + top - base[1]) * v
				n := out.Mul(.61).Add(side.Mul(edge * .51)).Add(vec{0, .59 + 1.36*v, 0}).Normalize()
				t := side.Sub(n.Mul(n.Dot(side))).Normalize()
				g.vertex(p, n, t, u+(1+edge)*.25, .5*(leafBase+v*(1-leafBase)), tint.Mul(.24+.84*v))
			}
		}
		g.quad(start, start+2)
	}
}

// Tussocks and patches of wildflowers break up the bare granite near
// the promenade. Farther away these merge with the terrain's colour.
func (a shelf) groundCover(at func(vec) grove) {
	if a.acrossBay() {
		return
	}
	r := rand.New(rand.NewPCG(435, 82))
	for j := 2; j < a.rows-2; j += 2 {
		for i := 2; i < a.cols-2; i += 2 {
			col, row := i+r.IntN(2), j+r.IntN(2)
			x, z := a.x+float32(col)*a.step, a.z+float32(row)*a.step
			// Reserve fine grass for the promenade. The new headlands
			// use wider, more widely spaced clumps under the palms.
			if z < 4 && (i%4 != 2 || j%4 != 2) {
				continue
			}
			if z > 38 || (z > 18 && x > -21 && x < 21) || x*x > 42*42 {
				continue
			}
			k := row*a.cols + col
			y := a.heights[k]
			if y < .085 || !gardenSite(x, z, y, 0) {
				continue
			}
			dx := a.heights[k-1] - a.heights[k+1]
			dz := a.heights[k-a.cols] - a.heights[k+a.cols]
			n := vec{dx, 2 * a.step, dz}.Normalize()
			mass := coastNoise(x*.49+4, z*.51)
			if r.Float32() > .928+.33*mass || n[1] < .445 {
				continue
			}
			h := (.238 + .224*r.Float32()) * (1 + .23*mass)
			if x > -21.8 && x < -17 && z > 9 && z < 18 {
				h *= .42 + .33*understoryCover(x, z)
			}
			root := vec{x, y - .087, z - coastZ}
			g := at(root)
			flower := mass > .15 && r.Float32() < .54
			g.grass(a, root, h*(1-.64*lowBank(x, z)), flower)
			if z >= 4 && (y < 2.15 || mass > .265) {
				p := root.Add(groveDir(r.Float64() * 2 * math.Pi).Mul(.245))
				p[1] = a.heightAt(p[0], p[2]+coastZ) - .064
				if p[1] > .025 {
					g.grass(a, p, h*.84, !flower && r.Float32() < .52)
				}
			}
		}
	}
}
