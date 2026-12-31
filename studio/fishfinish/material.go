package main

import (
	"bytes"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"

	"golang.org/x/image/draw"
)

func clamp(t float64) float64     { return max(0, min(1, t)) }
func sq(x float64) float64        { return x * x }
func mix(a, b vec, t float64) vec { return a.Add(b.Sub(a).Mul(clamp(t))) }
func channel(v float64) byte      { return byte(min(255, max(0, v+.5))) }

// Fixed integer hash for repeatable pigment and facet placement.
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

type material struct {
	albedo                      vec
	roughness, metallic, nx, ny float64
}

func (m material) mapColor(slot int) color.RGBA {
	c := m.albedo
	switch slot {
	case 1:
		c = vec{255, m.roughness, m.metallic}
	case 2:
		c = vec{128 + m.nx, 128 + m.ny, 128 + math.Sqrt(max(0, 127*127-sq(m.nx)-sq(m.ny)))}
	}
	return color.RGBA{channel(c[0]), channel(c[1]), channel(c[2]), 255}
}

func scalePaint(x, y int) material {
	if y < 1024 {
		return material{faceColor(float64(x-512), float64(y-512)), 172, 0, 0, 0}
	}
	if x < 350 {
		return material{vec{224, 162, 78}, 74, 233, 0, 0}
	}
	if x < 720 {
		return material{vec{186, 26, 11}, 63, 12, 0, 0}
	}
	return material{vec{39, 33, 22}, 88, 130, 0, 0}
}

func shell(x, y int) material {
	u := clamp((float64(x)/1024 - .04) / .92)
	v := clamp((float64(y)/1024 - .04) / .92)
	if y >= 1024 {
		v = clamp((float64((y-1024)%256)/256 - .08) / .84)
	}
	fine := noise(173*u, 76*v)
	fleck := noise(82*u, 35*v)
	rust := .24*noise(15*u, 6*v) + .29*noise(43*u, 14*v) + .21*fleck + .26*fine
	mahogany, ochre := vec{91, 21, 13}, vec{226, 87, 35}
	c := mix(mahogany, ochre, 2.03*rust-.45)
	sand := vec{242, 173, 99}
	if y < 1024 {
		// Broken pale lip, paired grooves and lighter patches at the teeth.
		tooth := math.Cos(tau * 22 * u)
		edge := .467 + .025*tooth + .066*(fleck-.5)
		seam := math.Exp(-sq((v - edge) * 62))
		patch := math.Exp(-sq((v - edge + .043) * 23))
		c = mix(c, sand, .56*patch+.73*clamp((v-.54)*7))
		c = c.Mul(1 - .5*seam - .2*math.Exp(-sq((v-.247+.023*math.Cos(8*tau*u))*57)) - .32*clamp((v-.63)*3))
	} else {
		strip := (y - 1024) / 256

		switch strip {
		case 0, 1:
			c = mix(c, sand, .78*clamp(.29-.85*math.Sin(tau*u)+.54*(fleck-.5)))
			if strip == 0 {
				c = c.Mul(.83 - .32*math.Exp(-sq(25*(v-.57))))
			} else {
				c = mix(c, sand, .61*clamp((v-.69)*5))
			}
		case 2:
			c = mix(sand, vec{34, 20, 21}, (v+.4*fine)*5-1.17)
			return material{c, 61 + fine*22, 0, 3 * fleck, 3 * fine}
		case 3:
			if x < 500 {
				return material{vec{23, 11, 6}, 36, 0, 0, 0}
			}
			vein := noise(u*9, 22*v+math.Sin(u*8))
			green := mix(vec{23, 44, 29}, vec{111, 124, 46}, .93*vein+.25*(fleck-.5))
			return material{green, 92 + 32*fine, 0, 52 * (vein - .5), 42 * (fleck - .5)}
		}
	}
	c = mix(c, sand, clamp((fine-.73)*6)*.84)
	c = c.Mul(.88 + .225*grain(x, y))
	return material{c, 78 + 70*fine, 0, 30 * (fine - .5), 33 * (fleck - .5)}
}

// Cellular ridges in the normal and color maps break up the flat areas
// between the faceted chunks at the ends of the tray.
func crushedIce(x, y int) material {
	u, v := float64(x)/16., float64(y)/44.
	u += .17 * noise(3*u, 3*v)
	v += .2 * noise(4*u, 4*v)
	best, next := 10., 10.
	var seed, tilt float64
	for j := int(v) - 1; j <= int(v)+1; j++ {
		for i := int(u) - 1; i <= int(u)+1; i++ {
			d := sq(u-float64(i)-.12-.76*grain(i, j)) + sq(v-float64(j)-.12-.76*grain(j+8, i))
			if d < best {
				best, next = d, best
				seed, tilt = grain(i+52, j), grain(i, j+25)
			} else if d < next {
				next = d
			}
		}
	}
	edge := clamp(1 - 9*(next-best))
	c := mix(vec{144, 185, 195}, vec{250, 254, 252}, .14+.72*seed+.14*grain(x, y))
	c = mix(c, vec{112, 153, 170}, edge*.67)
	return material{c, 58 + tilt*68, 0, 49 * (seed - .5), 58 * (tilt - .5)}
}

func pack(name string, slot int, data []byte) (*bytes.Buffer, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	width, paint := 1024, shell
	switch name {
	case "scale":
		paint = scalePaint
	case "pargo":
		width, paint = 1536, crushedIce
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2048, 2048))
	draw.CatmullRom.Scale(dst, image.Rect(0, 0, width, 2048), src, src.Bounds(), draw.Src, nil)
	for y := 0; y < 2048; y++ {
		for x := width; x < 2048; x++ {
			dst.SetRGBA(x, y, paint(x-width, y).mapColor(slot))
		}
	}
	if name == "scale" && slot == 0 {
		if err := printFace(dst); err != nil {
			return nil, err
		}
	}
	buf := new(bytes.Buffer)
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	return buf, enc.Encode(buf, dst)
}
