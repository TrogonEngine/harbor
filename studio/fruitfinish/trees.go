package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

// The two Meshy N1 exports pack the crown against a grey matte. Recover its
// coverage, keeping the bark and fruit. Reserve the last eighth of the map
// for eight different edge sprays, so the whole tree stays one draw.
func finishTree(m *mesh, doc *gltf.Document, srcDir string, mango, closeCrown bool) ([]byte, error) {
	if len(doc.Images) != 1 || doc.Images[0].BufferView == nil || len(doc.Materials) != 1 {
		return nil, fmt.Errorf("expected a tree with one embedded base colour")
	}
	buf, err := modeler.ReadBufferView(doc, doc.BufferViews[*doc.Images[0].BufferView])
	if err != nil {
		return nil, err
	}
	src, err := png.Decode(bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}
	const n = 2048
	if src.Bounds() != image.Rect(0, 0, n, n) {
		return nil, fmt.Errorf("expected 2048 px tree map")
	}
	atlas := image.NewNRGBA(src.Bounds())
	const body = 7 * n / 8
	for y := range n {
		for x := range body {
			c := color.NRGBAModel.Convert(src.At(x*n/body, y)).(color.NRGBA)
			r, g, b := float64(c.R), float64(c.G), float64(c.B)
			high := max(r, g, b)
			chroma := (high - min(r, g, b)) / max(high, 1)
			c.A = byte(255 * min(1, max(0, (chroma-.113)*5.8)))
			if c.A < 95 {
				c.R, c.G, c.B = 77, 82, 47
			}
			// The mango export projects an extra orange patch onto
			// two leaf tips at the bottom border of its UV map.
			if mango && x < 116 && y > 1990 && r > g*1.08 && b < 30 {
				c.A = 0
				c.R, c.G, c.B = 54, 79, 16
			}
			if mango && c.A > 94 && r >= g && g > b && r-b < 102 {
				c = weatherBark(x, y, c)
			}
			atlas.SetNRGBA(x, y, c)
		}
	}
	for i := range m.tex {
		m.tex[i][0] *= 7. / 8
	}
	rng := rand.New(rand.NewPCG(55, 142))
	if err := bakeSprays(atlas, body, srcDir, mango); err != nil {
		return nil, err
	}
	// Keep the branching structure. Use the location of the painted fans
	// and blooms to break up the angular outer planes of the original mesh.
	type cell struct {
		sum   vec
		count int
	}
	var groups []cell
	ids := map[[3]int]int{}
	var keep []uint32
	for i := 0; i < len(m.indices); i += 3 {
		tri := m.indices[i : i+3]
		var center vec
		var u, v float32
		for _, j := range tri {
			center = center.Add(vector(m.positions[j]).Mul(1. / 3))
			u += m.tex[j][0] / 3
			v += m.tex[j][1] / 3
		}
		c := atlas.NRGBAAt(int(n*u), int(n*v))
		r, g, b := int(c.R), int(c.G), int(c.B)
		target := r > 125 && g > 83 && r-b > 72 && g-b > 45 && r >= g-14
		spacing := .338
		if mango {
			target = g > r+3 && g > b+23 && g > 56
			spacing = .397
		}
		if center[1] < 1.31 || !target || c.A < 130 {
			keep = append(keep, tri...)
			continue
		}
		// Mango fans cover a solid leafy interior. The ipê petals replace
		// the flat yellow patches rather than layering colour over them.
		if mango {
			keep = append(keep, tri...)
		}
		var key [3]int
		for axis := range key {
			key[axis] = int(math.Floor(center[axis] / spacing))
		}
		id, ok := ids[key]
		if !ok {
			id = len(groups)
			ids[key] = id
			groups = append(groups, cell{})
		}
		groups[id].sum = groups[id].sum.Add(center)
		groups[id].count++
	}
	if len(groups) < 75 {
		return nil, fmt.Errorf("only %d crown clusters", len(groups))
	}
	// Discard corners that belonged only to replaced flower patches.
	remap := make([]uint32, len(m.positions))
	for _, idx := range keep {
		remap[idx] = 1
	}
	first := 0
	for i, used := range remap {
		if used == 0 {
			continue
		}
		m.positions[first], m.normals[first], m.tex[first] = m.positions[i], m.normals[i], m.tex[i]
		remap[i] = uint32(first)
		first++
	}
	m.positions, m.normals, m.tex = m.positions[:first], m.normals[:first], m.tex[:first]
	for i, idx := range keep {
		keep[i] = remap[idx]
	}
	m.indices = keep
	for _, g := range groups {
		p := g.sum.Mul(1 / float64(g.count))
		radius := .269 + .133*rng.Float64()
		if mango {
			radius *= .89
		}
		// The lower face of the near crown already has individual
		// mango leaves. Keep the upper and rear sprays for the silhouette.
		hide := closeCrown && p[1] < 2.84 && p[2] > 0
		angle := rng.Float64() * 2 * math.Pi
		for k := range 3 {
			a := angle + float64(k)*2*math.Pi/3
			sn, cs := math.Sincos(a)
			side := vec{cs, 0, -sn}
			out := vec{sn, 0, cs}
			slant := rng.Float64() - .5
			tilt := .09 + .47*rng.Float64()
			tile := float32(rng.IntN(8))
			if hide {
				continue
			}
			base := uint32(len(m.positions))
			for _, uv0 := range [...]uv{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				x, y := float64(uv0[0]*2-1), float64(uv0[1]*2-1)
				pos := p.Add(side.Mul(radius * (x - slant*y))).Add(out.Mul(radius * (.26 - tilt*y)))
				pos[1] += radius * (.89*y + slant*x)
				normal := side.Mul(x * .91).Add(vec{0, 1.07 + .88*y, 0}).Add(out.Mul(.56)).Normalize()
				m.positions = append(m.positions, point{float32(pos[0]), float32(pos[1]), float32(pos[2])})
				m.normals = append(m.normals, point{float32(normal[0]), float32(normal[1]), float32(normal[2])})
				m.tex = append(m.tex, uv{(7 + uv0[0]) / 8, (tile + 1 - uv0[1]) / 8})
			}
			m.indices = append(m.indices, base, base+1, base+2, base+2, base+1, base+3)
		}
	}
	fmt.Println(len(groups), "crown sprays")
	doc.Materials[0].DoubleSided = false
	doc.Materials[0].AlphaMode = gltf.AlphaMask
	doc.Materials[0].AlphaCutoff = gltf.Float(.46)
	var result bytes.Buffer
	err = png.Encode(&result, atlas)
	return result.Bytes(), err
}

// Vary the bark where the export contains smooth brown patches. Fine
// cracks follow a warped grain and fade into the original green foliage.
func weatherBark(x, y int, c color.NRGBA) color.NRGBA {
	r, g, b := float64(c.R), float64(c.G), float64(c.B)
	weight := min(1, (r-g+2)/13) * min(1, (g-b)/12)
	u, v := float64(x), float64(y)
	u += 10*noise(u*.037, v*.025) + 3*noise(u*.112, v*.089)
	groove := math.Abs(noise(u*.15, v*.041) - .47)
	crack := math.Max(0, 1-7*groove)
	value := .98 - .49*crack + .27*(noise(.4*u, .19*v)-.5) + .21*(grain(x, y)-.5)
	shade := 1 + weight*(value-1)
	c.R, c.G, c.B = byte(min(255, r*shade)), byte(min(255, g*shade)), byte(min(255, b*shade))
	return c
}

// Fixed integer hash for repeatable bark grain.
func grain(i, j int) float64 {
	a := uint32(i)*0x19ab4713 + uint32(j)*0xe20d32ad
	a = (a ^ (a >> 16)) * 0x7feb352d
	a = (a ^ (a >> 15)) * 0x846ca68b
	return float64(a^(a>>16)) / 4294967296.
}
func noise(x, y float64) float64 {
	i, j := int(math.Floor(x)), int(math.Floor(y))
	u, v := x-float64(i), y-float64(j)
	u, v = u*u*(3-2*u), v*v*(3-2*v)
	return (1-v)*((1-u)*grain(i, j)+u*grain(i+1, j)) + v*((1-u)*grain(i, j+1)+u*grain(i+1, j+1))
}
