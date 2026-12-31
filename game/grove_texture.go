package game

import (
	"math"
	"math/rand/v2"
)

// The first 48 rows of each 512 px tile are reserved for padding and bark.
const leafBase = .09375

// Two upper tiles hold independent sprays. The lower tiles contain
// tussocks with oat heads and wildflowers. The common bark strip occupies
// the foot of this atlas, so wood never picks up wind from a leaf tip.
func grovePixels() (int, []byte) {
	const size = 1024
	atlas := make([]byte, size*size*4)
	for tile := range 2 {
		var crown []byte
		if tile == 0 {
			crown = leafPixels()
		} else {
			crown = firPixels()
		}
		grass := meadowPixels(tile)
		for y := range size / 2 {
			row := y * size * 2
			at := 4 * (y*size + tile*size/2)
			copy(atlas[at:], grass[row:row+size*2])
			copy(atlas[at+size*size*2:], crown[row:row+size*2])
		}
	}
	return size, atlas
}

func leafPixels() []byte {
	const n = 512
	p := make([]byte, 4*n*n)
	for i := 0; i < len(p); i += 4 {
		p[i], p[i+1], p[i+2] = 151, 164, 132
	}
	r := rand.New(rand.NewPCG(93, 37))
	// Build from the shaded interior to the tips. Each shoot carries fans
	// of leaves at different scales, so mipmaps still show the larger tufts.
	for k := range 36 {
		a := float64(k) * 2.39996
		d := math.Sqrt(float64(35-k)/36) * 172
		x, z := 256+d*math.Cos(a), 274+.84*d*math.Sin(a)
		size := 40 + 26*r.Float64()
		light := .64 + .52*r.Float64()
		for range 9 {
			b := r.Float64() * math.Pi * 2
			dist := math.Sqrt(r.Float64()) * size * .91
			cx, cy := x+dist*math.Cos(b), z+.82*dist*math.Sin(b)
			shade := light * (.67 + .49*r.Float64() + .41*(cy-z)/size)
			for range 19 {
				u := r.Float64() * math.Pi * 2
				l := math.Sqrt(r.Float64()) * size * .39
				px, py := cx+l*math.Cos(u), cy+.8*l*math.Sin(u)
				s, c := math.Sincos(u + .8*r.Float64())
				radius := 2.13 + 4.47*r.Float64()
				value := shade * (98 + 126*r.Float64() + 66*(py-cy)/size)
				bound := int(radius) + 1
				for j := max(int(py)-bound, n*leafBase+2); j <= min(int(py)+bound, n-16); j++ {
					for i := max(int(px)-bound, 2); i <= min(int(px)+bound, n-3); i++ {
						dx, dy := float64(i)-px, float64(j)-py
						along, across := (dx*c+dy*s)/radius, (dy*c-dx*s)/radius
						if along*along+3.3*across*across > 1 {
							continue
						}
						v := value * (1 + .19*across + .11*along)
						q := 4 * (j*n + i)
						p[q], p[q+1], p[q+2], p[q+3] = byte(min(v, 255)), byte(min(1.06*v, 255)), byte(min(.87*v, 255)), 255
					}
				}
			}
		}
	}
	return p
}

// Paint successively shorter blades toward the front of the clump.
// Each blade has its own arc, highlight and taper. The denser bases
// read as a continuous patch once mipmaps merge individual blades.
func meadowPixels(tile int) []byte {
	const n = 512
	p := make([]byte, n*n*4)
	for i := 0; i < len(p); i += 4 {
		p[i], p[i+1], p[i+2] = 117, 141, 71
		if i < n*n*4/16 {
			p[i], p[i+1], p[i+2], p[i+3] = 205, 197, 187, 255
		}
	}
	spot := func(x, y, w, h float32, c vec) {
		for j := max(int(y-h), n*leafBase+1); j <= min(int(y+h), n-7); j++ {
			for i := max(int(x-w), 6); i <= min(int(x+w), n-7); i++ {
				u, v := (float32(i)-x)/w, (float32(j)-y)/h
				if u*u+v*v > 1 {
					continue
				}
				k := 4 * (j*n + i)
				l := 1 - .16*u + .085*v
				p[k], p[k+1], p[k+2], p[k+3] = byte(min(255, l*c[0])), byte(min(255, l*c[1])), byte(min(255, l*c[2])), 255
			}
		}
	}
	// Pale peeling bark, with small horizontal scars. A narrow UV range
	// along the foot of the atlas keeps branch movement negligible.
	if tile == 0 {
		r := rand.New(rand.NewPCG(521, 32))
		for i := range n {
			base := float32(176) + r.Float32()*58
			for j := range 32 {
				v := byte(base * (.82 + .18*r.Float32()))
				k := 4 * (j*n + i)
				p[k], p[k+1], p[k+2] = v, v, v
			}
		}
		for range 86 {
			s, t := r.IntN(n), r.IntN(32)
			length, w := 4+r.IntN(12), 1+r.IntN(4)
			v := byte(r.IntN(105) + 13)
			for x := s; x < min(n, s+w); x++ {
				for y := t; y < min(32, t+length); y++ {
					k := 4 * (y*n + x)
					p[k], p[k+1], p[k+2] = v, v, v
				}
			}
		}
	}
	r := rand.New(rand.NewPCG(81, 22+uint64(tile)))
	for k := range 192 {
		side := r.Float32()*2 - 1
		x := 256 + side*122
		lean := side*82 + 70*(r.Float32()-.5)
		height := (199 + 169*r.Float32()) * (1 - .38*side*side) * (1.17 - .56*float32(k)/192)
		width := 2.8 + 4.6*r.Float32()
		head := k < 75 && k%4 == 0
		if head {
			height = min(369, height+66)
			width = 2.8
		}
		c := blend(vec{79, 118, 53}, vec{176, 183, 79}, r.Float32())
		for step := range 116 {
			t := float32(step) / 115
			px := x + lean*t*t
			py := float32(48) + height*t
			spot(px, py, width*(1.12-.93*t), 3.2, c.Mul(.55+.53*t))
		}
		if !head {
			continue
		}
		if tile == 0 {
			for j := range 10 {
				t := float32(j)
				spot(x+lean*(1+.028*t)+float32(j%2*2-1)*3, 48+height+4.5*t, 2.93, 6.2, vec{209, 173, 92}.Mul(.74+.032*t))
			}
		} else {
			for j := range 7 {
				d := groveDir(float64(j) * 2 * math.Pi / 7)
				spot(x+lean+d[0]*10, 48+height+d[2]*10, 6, 5, vec{229, 225, 205})
			}
			spot(x+lean, 48+height, 7, 6, vec{251, 163, 29})
		}
	}
	return p
}

// An evergreen tier has a spine with drooping branchlets on either side.
// The last few needles point up. Painting the larger boughs first preserves
// their uneven outline and the gaps between tiers in the smaller mip levels.
func firPixels() []byte {
	const n = 512
	p := make([]byte, 4*n*n)
	for i := 0; i < len(p); i += 4 {
		p[i], p[i+1], p[i+2] = 105, 129, 101
	}
	pen := func(x, y, w, v float32) {
		for j := max(n*leafBase+5, int(y-w)); j <= min(n-7, int(y+w)); j++ {
			for i := max(6, int(x-w)); i <= min(n-7, int(x+w)); i++ {
				u, t := (float32(i)-x)/w, (float32(j)-y)/w
				if u*u+t*t > 1 {
					continue
				}
				k := 4 * (j*n + i)
				l := v * (1 + .19*t)
				p[k], p[k+1], p[k+2], p[k+3] = byte(min(l, 250)), byte(min(l*1.09, 253)), byte(min(l*.89, 244)), 255
			}
		}
	}
	r := rand.New(rand.NewPCG(6021, 93))
	for row := range 6 {
		f := float32(row) / 5
		for _, sign := range []float32{-1, 1} {
			span := (179 + 54*r.Float32()) * (1 - .56*f*f)
			base := 275 + f*179 + 25*r.Float32()
			bend := 121 + 98*r.Float32()
			for k := range 50 {
				t := float32(k) / 50
				x := 256 + sign*span*t
				y := base - bend*t*(1.52-.52*t) + 38*t*t*t
				pen(x, y, 7-4*t, 112+57*f)
				if k%3 != 0 {
					continue
				}
				length := (41 + 110*r.Float32()) * (1 - .73*t)
				drop := length * (.63 + .72*r.Float32())
				light := (91 + 107*r.Float32()) * (.83 + .23*f + .18*t)
				for j := range 12 {
					v := float32(j) / 12
					bx := x + sign*length*(.24*v+.19*v*v)
					by := y - drop*v
					pen(bx, by, 4.7-v*2.3, light*.78)
					for _, flank := range []float32{-1, 1} {
						d := (5 + 21*r.Float32()) * (1 - .65*v)
						shade := light * (.76 + .42*r.Float32())
						for q := range 8 {
							u := float32(q) / 7
							pen(bx+flank*d*u, by-u*d*(1.23-t)+u*u*7, 3.55-2.36*u, shade*(.82+.32*u))
						}
					}
				}
			}
		}
	}
	return p
}
