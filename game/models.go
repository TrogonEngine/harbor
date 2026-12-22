package game

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/render"
)

// Trace a turned profile from its base upwards. An angular seam separates
// the two ends of the UV strip.
type ring struct{ radius, height float32 }

func turned(name string, steps int, rings ...ring) *gfx.MeshData {
	return revolved(name, steps, len(rings), func(i int, angle float64) ring { return rings[i] })
}

// Vary the section around a common vertical axis. Sample it at the
// tangent offsets too, so ridges and cut joints pick up grazing light.
func revolved(name string, steps, rows int, section func(int, float64) ring) *gfx.MeshData {
	point := func(i int, angle float64) vec {
		q := section(i, angle)
		sn, cs := math.Sincos(angle)
		return vec{q.radius * float32(cs), q.height, q.radius * float32(sn)}
	}
	// Duplicate the seam so the UVs wrap on the last strip.
	m := &gfx.MeshData{Label: name, Format: gfx.MeshPosNormalUVTangent}
	for j := range rows {
		for i := range steps + 1 {
			u := float64(i) / float64(steps)
			a := 2 * math.Pi * u
			p := point(j, a)
			t := point(j, a+.002).Sub(point(j, a-.002)).Normalize()
			n := point(min(rows-1, j+1), a).Sub(point(max(0, j-1), a)).Cross(t).Normalize()
			m.Vertices = append(m.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], float32(u), 1-float32(j)/float32(rows-1), t[0], t[1], t[2], 1)
			if i == 0 || j == 0 {
				continue
			}
			v := uint32(j*(steps+1) + i)
			l := v - uint32(steps) - 1
			m.Indices = append(m.Indices, l-1, v-1, l, l, v-1, v)
		}
	}
	return m
}

func (s *harbor) models(r *render.Renderer) error {
	for i, part := range s.islands() {
		id, err := r.CreateMesh(part)
		if err != nil {
			return err
		}
		s.coast = append(s.coast, id)
		if trees := s.shelves[i].forest(); len(trees.Indices) > 0 {
			id, err = r.CreateMesh(trees)
			if err != nil {
				return err
			}
			s.groves = append(s.groves, id)
		}
	}
	recess, err := render.RecessedDisplay(2.51, 1.828, .56, 2.87)
	if err != nil {
		return err
	}
	room, err := render.RecessedDisplay(1.13, 1.789, .658, 3.45)
	if err != nil {
		return err
	}
	for _, part := range []struct {
		id   *gfx.MeshID
		data *gfx.MeshData
	}{
		{&s.display, recess},
		{&s.room, room},
		{&s.frameWood, windowSash()},
		{&s.drapes, curtains(false)},
		{&s.drawn, curtains(true)},
		{&s.railing, ironwork()},
		{&s.boxRim, trough()},
		{&s.pail, flowerPail()},
		{&s.bunch[0], bouquet(0)},
		{&s.bunch[1], bouquet(1)},
		{&s.bunch[2], bouquet(2)},
		{&s.produce[0], turned("orange", 16, ring{.025, -.91}, ring{.49, -.84}, ring{.81, -.59}, ring{.97, -.27}, ring{1, .05}, ring{.89, .47}, ring{.68, .72}, ring{.32, .89}, ring{.02, .824})},
		{&s.produce[1], turned("lime", 16, ring{.02, -1.15}, ring{.19, -1.02}, ring{.6, -.823}, ring{.884, -.33}, ring{.92, .07}, ring{.79, .52}, ring{.52, .86}, ring{.152, 1.02}, ring{.023, 1.11})},
		{&s.produce[2], marketApple()},
		{&s.canopy[0], awningCanvas(0)},
		{&s.canopy[1], awningCanvas(1)},
		{&s.hood, turned("lantern hood", 24, ring{.026, .083}, ring{.133, .095}, ring{.136, .106}, ring{.114, .118}, ring{.064, .161}, ring{.039, .165}, ring{.039, .179}, ring{.018, .187}, ring{.014, .213}, ring{.002, .215})},
		{&s.diffuser, turned("bell glass", 24, ring{.002, -.12}, ring{.04, -.113}, ring{.072, -.083}, ring{.084, -.035}, ring{.09, .069}, ring{.086, .105})},
		{&s.guard, lanternGuard()},
		{&s.kerb, kerbStone()},
		{&s.grate, stormGrate()},
		{&s.shutter, shutterSlats()},
		{&s.chair, bentwood()},
		{&s.cane, turned("cane seat", 40, ring{.192, .444}, ring{.193, .464}, ring{.177, .471}, ring{.001, .465})},
		{&s.pedestal, turned("cast pedestal", 32, ring{.232, 0}, ring{.241, .012}, ring{.234, .03}, ring{.186, .046}, ring{.103, .054}, ring{.077, .073}, ring{.064, .121}, ring{.073, .134}, ring{.07, .154}, ring{.047, .166}, ring{.039, .603}, ring{.054, .616}, ring{.055, .631}, ring{.102, .685}, ring{.164, .7}, ring{.164, .72})},
		{&s.tabletop, turned("walnut table", 64, ring{.001, .706}, ring{.346, .706}, ring{.368, .712}, ring{.372, .724}, ring{.372, .746}, ring{.368, .755}, ring{.352, .759}, ring{.001, .759})},
		{&s.band, turned("brass rim", 64, ring{.371, .722}, ring{.374, .725}, ring{.374, .737}, ring{.371, .739})},
		{&s.saucer, turned("saucer", 32, ring{.04, 0}, ring{.078, .009}, ring{.085, .015}, ring{.082, .019}, ring{.046, .009}, ring{.001, .008})},
		{&s.sleeve, turned("bottle label", 32, ring{.049, 0}, ring{.049, .104})},
		{&s.outcrop, coastalRock()},
		{&s.coil, lineCoil()},
		{&s.line, hangingLine()},
		{&s.cap, turned("post cap", 24, ring{.136, 0}, ring{.136, .058}, ring{.128, .067}, ring{.031, .082}, ring{.001, .082})},
		{&s.trunk, palmTrunk()},
		{&s.fern, fernSpray()},
		{&s.rim, treeSurround()},
		{&s.strip, turned("green light channel", 96, ring{.51, .018}, ring{.513, .022}, ring{.513, .04}, ring{.51, .044})},
		{&s.bed, turned("mulch", 32, ring{.449, .074}, ring{.426, .087}, ring{.26, .094}, ring{.151, .117}, ring{.084, .122})},
		{&s.loaf, scoredBread(false)},
		{&s.baguette, scoredBread(true)},
		{&s.welt, turned("woven rim", 32, ring{.965, -1}, ring{1, -.9}, ring{1.026, 0}, ring{1, .9}, ring{.965, 1}, ring{.954, 0})},
		{&s.basket, turned("basket", 32, ring{.03, -.97}, ring{.77, -1}, ring{.84, -.92}, ring{.984, .67}, ring{1, .822}, ring{.993, .979}, ring{.932, 1}, ring{.916, .71}, ring{.74, -.77}, ring{.012, -.77})},
		{&s.bottle, turned("bottle", 32, ring{.04, 0}, ring{.87, 0}, ring{1, .025}, ring{1, .632}, ring{.95, .692}, ring{.44, .756}, ring{.36, .809}, ring{.34, .954}, ring{.412, .958}, ring{.427, 1}, ring{.029, 1})},
		{&s.cup, turned("demitasse", 32, ring{.01, 0}, ring{.49, 0}, ring{.57, .09}, ring{.59, .15}, ring{.72, .23}, ring{.88, .48}, ring{1, .968}, ring{.96, 1}, ring{.898, .94}, ring{.868, .76}, ring{.04, .76})},
		{&s.shade, turned("pendant", 32, ring{.12, .73}, ring{.42, .514}, ring{.99, .017}, ring{1, .102}, ring{.77, .24}, ring{.46, .57}, ring{.28, .74}, ring{.17, .76}, ring{.145, 1}, ring{.024, 1})},
		{&s.jar, turned("planter", 32, ring{.52, -1}, ring{.64, -.93}, ring{.91, -.24}, ring{.99, .34}, ring{.79, .62}, ring{.82, .74}, ring{.93, .79}, ring{.94, .97}, ring{.83, 1}, ring{.77, .84}, ring{.01, .7})},
		{&s.casework, turned("lighthouse roof", 32, ring{.98, 0}, ring{1, .08}, ring{.91, .21}, ring{.84, .24}, ring{.78, .42}, ring{.56, .61}, ring{.27, .68}, ring{.24, .89}, ring{.18, 1}, ring{.005, 1})},
		{&s.shaft, turned("reed", 10, ring{1, -1}, ring{.87, 1})},
		{&s.panel, &gfx.MeshData{Label: "panel", Format: gfx.MeshPosNormalUVTangent, Vertices: []float32{
			-1, -1, 0, 0, 0, 1, 0, 1, 1, 0, 0, -1,
			1, -1, 0, 0, 0, 1, 1, 1, 1, 0, 0, -1,
			1, 1, 0, 0, 0, 1, 1, 0, 1, 0, 0, -1,
			-1, 1, 0, 0, 0, 1, 0, 0, 1, 0, 0, -1,
		}, Indices: []uint32{0, 1, 2, 0, 2, 3}}},
		{&s.branch, branchMesh()},
		{&s.sail, sailcloth(mainCut)},
		{&s.jib, sailcloth(jibCut)},
		{&s.pennant, mastPennant()},
		{&s.hull, turned("keel", 32, ring{.33, -1}, ring{.86, -.57}, ring{1, .69}, ring{.96, .83}, ring{.02, .71})},
		{&s.strake, turned("hull stripe", 32, ring{.953, .187}, ring{.96, .194}, ring{.979, .365}, ring{.974, .372})},
	} {
		id, err := r.CreateMesh(part.data)
		if err != nil {
			return err
		}
		*part.id = id
	}
	return nil
}

// Bend each spray around its stem. Crossed branches keep their volume
// when seen from above or from the other end of the pavement.
func branchMesh() *gfx.MeshData {
	m := &gfx.MeshData{Label: "branch", Format: gfx.MeshPosNormalUVTangent}
	for j := range 5 {
		v := float32(j) / 4
		for i := range 7 {
			u := float32(i) / 6
			x := u - .5
			z := .24*v*v - .65*x*x
			n := vec{1.3 * x, -.48 * v, 1}.Normalize()
			t := vec{1, 0, -1.3 * x}.Normalize()
			m.Vertices = append(m.Vertices, x, v, z, n[0], n[1], n[2], u, v, t[0], 0, t[2], 1)
			if i*j != 0 {
				k := uint32(7*j + i)
				m.Indices = append(m.Indices, k-8, k-7, k, k-8, k, k-1)
			}
		}
	}
	return m
}

func (s *harbor) shrub(p vec, k float32, plant int, angle float32) {
	for j := range 4 {
		a := angle + float32(j)*2.4
		rot := mgl32.HomogRotate3DY(a).Mul4(mgl32.HomogRotate3DX(.17*float32(j) - .18))
		mat := s.plants[plant]
		if j == 2 && plant == 0 {
			mat = s.plants[2]
		}
		s.add(s.branch, mat, white.Mul(.83+float32(j)*.11), p, vec{1.05, .87 + float32(j%2)*.18, 1}.Mul(k), rot)
	}
}

func (s *harbor) pot(p vec, k, angle float32, plant int) {
	r := mgl32.HomogRotate3DY(angle)
	s.add(s.jar, s.clay, white, p.Add(vec{0, .246 * k, 0}), vec{.247, .248, .247}.Mul(k), r)
	first := len(s.objects)
	s.shrub(p.Add(vec{0, .422 * k, 0}), k*.926, plant, angle)
	s.registerPlant(first, .54+.64*k, .61)
}
