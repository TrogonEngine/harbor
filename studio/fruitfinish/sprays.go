package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"math"
	"path/filepath"

	"github.com/qmuntal/gltf/modeler"
)

// Bake eight orthographic views of the *same* shoots used in close-ups.
// Only the outer strip changes. No extra draw or texture for distant trees.
func bakeSprays(atlas *image.NRGBA, left int, srcDir string, mango bool) error {
	name := "florada.glb"
	if mango {
		name = "ramo.glb"
	}
	d, m, err := readMesh(filepath.Join(srcDir, name))
	if err != nil {
		return err
	}
	if mango {
		if err := branchParts(&m, true); err != nil {
			return err
		}
	}
	if len(d.Images) != 3 || d.Images[0].BufferView == nil {
		return fmt.Errorf("expected embedded maps for %s", name)
	}
	buf, err := modeler.ReadBufferView(&d, d.BufferViews[*d.Images[0].BufferView])
	if err != nil {
		return err
	}
	albedo, _, err := image.Decode(bytes.NewReader(buf))
	if err != nil {
		return err
	}
	for k := range 8 {
		dst := atlas.SubImage(image.Rect(left, k*256, left+256, k*256+256)).(*image.NRGBA)
		projectShoot(dst, albedo, m, k, mango)
	}
	return nil
}

func projectShoot(tile *image.NRGBA, albedo image.Image, m mesh, k int, mango bool) {
	origin := tile.Rect.Min
	bg := color.NRGBA{200, 143, 31, 0}
	yaw, pitch := float64(k)*2.39996, .29+.21*float64(k%5)
	if mango {
		bg = color.NRGBA{51, 84, 21, 0}
		yaw, pitch = float64(k%4)*.37-.51, .17*float64(k%3)-.09
		if k >= 4 {
			yaw += math.Pi
		}
	}
	sn, cs := math.Sincos(yaw)
	sp, cp := math.Sincos(pitch)
	right, up, front := vec{cs, 0, -sn}, vec{-sn * sp, cp, -cs * sp}, vec{sn * cp, sp, cs * cp}
	depth := make([]float64, 256*256)
	for i := range depth {
		depth[i] = math.Inf(-1)
		tile.SetNRGBA(origin.X+i%256, origin.Y+i/256, bg)
	}
	pos := make([]vec, len(m.positions))
	lo, hi := vec{100, 100, 100}, vec{-100, -100, -100}
	for i, xyz := range m.positions {
		p := vector(xyz)
		q := vec{p.Dot(right), -p.Dot(up), p.Dot(front)}
		pos[i] = q
		for j := range q {
			lo[j], hi[j] = min(lo[j], q[j]), max(hi[j], q[j])
		}
	}
	scale := 240 / max(hi[0]-lo[0], hi[1]-lo[1])
	center := hi.Add(lo).Mul(.5)
	for i, p := range pos {
		pos[i] = p.Sub(center).Mul(scale).Add(vec{128, 128, 0})
	}
	// Depth-test the overlapping leaves. Keep a little self-shadow in
	// the recesses and let the game's sun and sky light the whole canopy.
	for j := 0; j < len(m.indices); j += 3 {
		ia, ib, ic := m.indices[j], m.indices[j+1], m.indices[j+2]
		a, b, c := pos[ia], pos[ib], pos[ic]
		ab, ac := b.Sub(a), c.Sub(a)
		denom := ab[0]*ac[1] - ab[1]*ac[0]
		if math.Abs(denom) < 1e-7 {
			continue
		}
		for y := int(min(a[1], b[1], c[1])); y <= int(max(a[1], b[1], c[1])); y++ {
			for x := int(min(a[0], b[0], c[0])); x <= int(max(a[0], b[0], c[0])); x++ {
				dx, dy := float64(x)+.5-a[0], float64(y)+.5-a[1]
				u, v := (dx*ac[1]-dy*ac[0])/denom, (dy*ab[0]-dx*ab[1])/denom
				if u < 0 || v < 0 || u+v > 1 {
					continue
				}
				z := a[2] + ab[2]*u + ac[2]*v
				if z <= depth[256*y+x] {
					continue
				}
				depth[256*y+x] = z
				sample := func(axis, n int) int {
					uv := (1-u-v)*float64(m.tex[ia][axis]) + u*float64(m.tex[ib][axis]) + v*float64(m.tex[ic][axis])
					return min(n-1, max(0, int(uv*float64(n))))
				}
				r, g, b, _ := albedo.At(sample(0, albedo.Bounds().Dx()), sample(1, albedo.Bounds().Dy())).RGBA()
				normal := vector(m.normals[ia]).Mul(1 - u - v).Add(vector(m.normals[ib]).Mul(u)).Add(vector(m.normals[ic]).Mul(v))
				l := .85 + .21*normal.Dot(up) + .14*math.Abs(normal.Dot(front)) + .0013*z + .042*float64(k%4)
				channel := func(c uint32) uint8 { return uint8(min(255, max(0, float64(c)*l/257))) }
				tile.SetNRGBA(origin.X+x, origin.Y+y, color.NRGBA{channel(r), channel(g), channel(b), 255})
			}
		}
	}
}
