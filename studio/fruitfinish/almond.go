package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
)

// The almond has one connected trunk and ten shells with very stretched
// UVs. Sample their volume before replacing them with leaf sprays. Use
// eight crops of the original Meshy reference in the last atlas column.
func almondLeaves(m *mesh, atlas *image.NRGBA, dir string) error {
	f, err := os.Open(filepath.Join(dir, "amendoeira.png"))
	if err != nil {
		return err
	}
	defer f.Close()
	ref, err := png.Decode(f)
	if err != nil {
		return err
	}
	if ref.Bounds() != image.Rect(0, 0, 1024, 1024) || atlas.Bounds() != image.Rect(0, 0, 2048, 2048) {
		return fmt.Errorf("expected 1024 px almond reference and 2048 px atlas")
	}
	for y := range 2048 {
		for x := 0; x < 1792; x++ {
			c := atlas.NRGBAAt(x*2048/1792, y)
			c.A = 255
			atlas.SetNRGBA(x, y, c)
		}
	}
	centers := [][2]int{{460, 132}, {720, 172}, {236, 221}, {193, 484}, {773, 447}, {213, 742}, {744, 687}, {552, 99}}
	for j, c := range centers {
		for y := range 256 {
			for x := range 256 {
				u, v := float64(x-128), float64(y-128)
				col := color.NRGBAModel.Convert(ref.At(c[0]+int(u*.59), c[1]+int(v*.53))).(color.NRGBA)
				coverage := ramp((76 - math.Hypot(u, v) + 22*(noise(u*.072, v*.069)-.5)) / 17)
				// Ragged tips follow broad, oval leaves on the outer whorl.
				for k := range 18 {
					sn, cs := math.Sincos(float64(k)*2.4 + float64(j)*.48)
					along := u*cs + v*sn
					across := v*cs - u*sn
					a := (along - 50 - 36*grain(k, j)) / (30 + 11*grain(j+3, k))
					b := across / (10 + 10*grain(k, j+3))
					coverage = max(coverage, ramp((1-a*a-b*b)*6))
				}
				col.A = uint8(float64(col.A) * coverage)
				if col.A < 15 || col.B > col.G {
					col = color.NRGBA{51, 85, 28, 0}
				}
				atlas.SetNRGBA(1792+x, 256*j+y, col)
			}
		}
	}
	wood := make([]bool, len(m.positions))
	for _, part := range components(*m, vec{}, -1) {
		for _, i := range part {
			if m.positions[i][1] > .001 {
				continue
			}
			for _, v := range part {
				wood[v] = true
			}
			break
		}
	}
	var dst mesh
	remap := make([]uint32, len(m.positions))
	type cell struct {
		p vec
		n int
	}
	var cells []cell
	ids := map[[3]int]int{}
	for i, p := range m.positions {
		if wood[i] {
			remap[i] = uint32(len(dst.positions))
			dst.positions = append(dst.positions, p)
			dst.normals = append(dst.normals, m.normals[i])
			dst.tex = append(dst.tex, uv{m.tex[i][0] * .875, m.tex[i][1]})
			continue
		}
		key := [3]int{int(math.Floor(float64(p[0]) / .44)), int(math.Floor(float64(p[1]) / .35)), int(math.Floor(float64(p[2]) / .49))}
		j, ok := ids[key]
		if !ok {
			j = len(cells)
			ids[key] = j
			cells = append(cells, cell{})
		}
		cells[j].p = cells[j].p.Add(vector(p))
		cells[j].n++
	}
	for _, i := range m.indices {
		if wood[i] {
			dst.indices = append(dst.indices, remap[i])
		}
	}
	if len(cells) < 70 || len(dst.indices) < 500 {
		return fmt.Errorf("incomplete almond crown or trunk")
	}
	rng := rand.New(rand.NewPCG(417, 68))
	for _, c := range cells {
		p := c.p.Mul(1 / float64(c.n))
		r := .32 + .19*rng.Float64()
		phase := math.Pi * rng.Float64()
		for k := range 3 {
			sn, cs := math.Sincos(phase + float64(k)*math.Pi*2/3)
			side, front := vec{cs, 0, -sn}, vec{sn, 0, cs}
			tile := float32(rng.IntN(8))
			slope := rng.Float64()*.56 - .28
			base := uint32(len(dst.positions))
			for _, uv0 := range [...]uv{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				x, y := float64(2*uv0[0]-1), float64(2*uv0[1]-1)
				q := p.Add(side.Mul(x * r)).Add(front.Mul(r * (.27 - .22*y)))
				q[1] += r * (.78*y + slope*x)
				norm := front.Add(side.Mul(x * .81)).Add(vec{0, 1.47 + .80*y, 0}).Normalize()
				dst.positions = append(dst.positions, pointFrom(q))
				dst.normals = append(dst.normals, pointFrom(norm))
				dst.tex = append(dst.tex, uv{(7 + uv0[0]) / 8, (tile + 1 - uv0[1]) / 8})
			}
			dst.indices = append(dst.indices, base, base+1, base+2, base+2, base+1, base+3)
		}
	}
	fmt.Println("almond leaf clusters", len(cells))
	*m = dst
	return nil
}
