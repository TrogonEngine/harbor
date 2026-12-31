package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"sort"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

func ramp(x float64) float64 {
	t := max(0., min(1., x))
	return t * t * (3 - 2*t)
}

// The N1 maps have a grey matte between the leaflets. Keep the warm bark,
// copper leaves and green pinnae. Give transparent pixels a dark green
// fringe so a distant mip never samples the grey background.
func coastalMap(m *mesh, d *gltf.Document, palm bool, dir string) ([]byte, error) {
	if len(d.Images) != 1 || d.Images[0].BufferView == nil || len(d.Materials) != 1 {
		return nil, fmt.Errorf("expected one embedded colour atlas")
	}
	raw, err := modeler.ReadBufferView(d, d.BufferViews[*d.Images[0].BufferView])
	if err != nil {
		return nil, err
	}
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	out := image.NewNRGBA(src.Bounds())
	for y := range out.Bounds().Dy() {
		for x := range out.Bounds().Dx() {
			c := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			r, g, b := float64(c.R), float64(c.G), float64(c.B)
			sat := (max(r, g) - b) / max(1, r, g)
			a := ramp((sat - .066) / .20)
			if palm {
				a = ramp((sat - .048) / .21)
				// The light rings on the lower trunk are less saturated.
				if r > g && g > b {
					a = max(a, ramp((r-b-6)/16))
				}
			}
			c.A = uint8(a * 255)
			if c.A < 45 {
				c.R, c.G, c.B = 54, 72, 29
			}
			out.SetNRGBA(x, y, c)
		}
	}
	if palm {
		if err := spreadFronds(m, out); err != nil {
			return nil, err
		}
	} else {
		spreadAlmond(*m)
		if err := almondLeaves(m, out, dir); err != nil {
			return nil, err
		}
	}
	d.Materials[0].DoubleSided = palm
	d.Materials[0].AlphaMode = gltf.AlphaMask
	var data bytes.Buffer
	err = png.Encode(&data, out)
	return data.Bytes(), err
}

// Each stepped branch grows along a different bearing. Spread the paired
// front and rear leaf clusters away from their own branch, leaving the
// original root flare intact. Apply the inverse transpose to the normals.
func spreadAlmond(m mesh) {
	depth := func(x, y, z float64) float64 {
		t := ramp((y - .92) / 1.22)
		bend := x * .36 * math.Sin(2.02*y+.51*math.Abs(x)+.22*x)
		return z + t*(bend+z*(1.83+.64*math.Cos(2.1*x+.8*y)))
	}
	for i, p := range m.positions {
		x, y, z := float64(p[0]), float64(p[1]), float64(p[2])
		newZ := depth(x, y, z)
		const e = .0001
		n := vector(m.normals[i])
		n[2] /= (depth(x, y, z+e) - newZ) / e
		n[0] -= (depth(x+e, y, z) - newZ) / e * n[2]
		n[1] -= (depth(x, y+e, z) - newZ) / e * n[2]
		m.positions[i][2] = float32(newZ)
		m.normals[i] = pointFrom(n.Normalize())
	}
}

func pointFrom(v vec) point { return point{float32(v[0]), float32(v[1]), float32(v[2])} }

// Find continuous fronds outside the coconut bunch. Join coincident
// corners across UV seams for classification only. Keep each leaflet's UVs.
func components(m mesh, hub vec, radius float64) [][]int {
	return connectedParts(m, func(p point) bool { return vector(p).Sub(hub).Len() > radius })
}

func connectedParts(m mesh, keep func(point) bool) [][]int {
	groups := make(map[point]int)
	parent := make([]int, len(m.positions))
	for i, p := range m.positions {
		if !keep(p) {
			parent[i] = -1
			continue
		}
		if _, ok := groups[p]; !ok {
			groups[p] = i
		}
		parent[i] = groups[p]
	}
	find := func(i int) int {
		if parent[i] < 0 {
			return -1
		}
		for i >= 0 && parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for i := 0; i < len(m.indices); i += 3 {
		base := -1
		for _, v := range m.indices[i : i+3] {
			k := find(int(v))
			if k < 0 {
				continue
			}
			if base < 0 {
				base = k
			} else {
				parent[k] = base
			}
		}
	}
	parts := make([][]int, len(parent))
	for i := range parent {
		if root := find(i); root >= 0 {
			parts[root] = append(parts[root], i)
		}
	}
	return parts
}

func spreadFronds(m *mesh, out *image.NRGBA) error {
	hub := vec{-.02, 1.945, 0}
	parts := components(*m, hub, .21)
	type frond struct {
		indices []int
		tip     vec
	}
	var sides [2][]frond
	for _, part := range parts {
		if len(part) < 75 {
			continue
		}
		var tip vec
		for _, i := range part {
			p := vector(m.positions[i]).Sub(hub)
			if p.LenSqr() > tip.LenSqr() {
				tip = p
			}
		}
		if tip[1] < -1.45 {
			continue
		} // trunk
		side := 0
		if tip[0] > 0 {
			side = 1
		}
		sides[side] = append(sides[side], frond{part, tip})
	}
	angles := [2][7]float64{{.82, -.77, .16, -1.28, .57, -.36, 1.23}, {-.48, .84, -.08, -1.07, .29, 1.31, -.31}}
	for side, parts := range sides {
		if len(parts) < 5 || len(parts) > 7 {
			return fmt.Errorf("expected 5 to 7 fronds per side, got %d", len(parts))
		}
		sort.SliceStable(parts, func(i, j int) bool { return parts[i].tip[1] < parts[j].tip[1] })
		for j, f := range parts {
			cutLeaflets(*m, out, hub, f.tip, f.indices)
			// Fill the fore and aft spaces between the larger arching leaves.
			if j == 2 || j == 4 {
				turn := 1.42
				if j == 4 {
					turn = -1.11
				}
				if side == 1 {
					turn -= .36
				}
				extraFrond(m, hub, f.indices, turn)
			}
			for _, i := range f.indices {
				p := vector(m.positions[i]).Sub(hub)
				sn, cs := math.Sincos(angles[side][j] * ramp((p.Len()-.21)/.32))
				rotate := func(a vec) vec { return vec{cs*a[0] + sn*a[2], a[1], -sn*a[0] + cs*a[2]} }
				m.positions[i] = pointFrom(hub.Add(rotate(p)))
				m.normals[i] = pointFrom(rotate(vector(m.normals[i])))
			}
		}
		fmt.Println("palm fronds on side", side, len(parts))
	}
	return nil
}

// Reuse the original frond and its texture, tapering the short cut end
// into the crown. Leave the coconuts and stem untouched.
func extraFrond(m *mesh, hub vec, part []int, yaw float64) {
	sn, cs := math.Sincos(yaw)
	rotate := func(p vec) vec { return vec{p[0]*cs + p[2]*sn, p[1], p[2]*cs - p[0]*sn} }
	remap := make(map[uint32]uint32, len(part))
	for _, j := range part {
		remap[uint32(j)] = uint32(len(m.positions))
		p := vector(m.positions[j]).Sub(hub)
		scale := .48 + .40*ramp((p.Len()-.21)/.25)
		m.positions = append(m.positions, pointFrom(hub.Add(rotate(p).Mul(scale))))
		m.normals = append(m.normals, pointFrom(rotate(vector(m.normals[j]))))
		m.tex = append(m.tex, m.tex[j])
	}
	n := len(m.indices)
	for j := 0; j < n; j += 3 {
		a, ok := remap[m.indices[j]]
		if !ok {
			continue
		}
		b, ok := remap[m.indices[j+1]]
		if !ok {
			continue
		}
		c, ok := remap[m.indices[j+2]]
		if ok {
			m.indices = append(m.indices, a, b, c)
		}
	}
}
