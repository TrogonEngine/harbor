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
func mix(a, b vec, t float64) vec { return a.Add(b.Sub(a).Mul(clamp(t))) }
func sq(x float64) float64        { return x * x }

// Small burgundy freckles, denser towards the throat of the yellow flowers.
func freckles(u, t float64) float64 {
	x, y := u*11, t*(3+4*math.Sin(math.Pi*u))
	i, j := math.Floor(x), math.Floor(y)
	if math.Sin(43*i+31*j) < -.55 {
		return 0
	}
	dx := x - i - .5 + .173*math.Sin(19*i+11*j)
	dy := y - j - .5 + .167*math.Cos(5*i-47*j)
	r := (.208 + .072*math.Cos(8*i+13*j)) * (1.23 - .47*u)
	return clamp((r-math.Hypot(dx, dy))*16) * clamp((.935-u)*8)
}

func pattern(name string, tile int, u, t float64) vec {
	mini, cattleya := name == "pintada", name == "cattleya"
	switch tile {
	case 3:
		return mix(vec{53, 76, 15}, vec{145, 157, 39}, .49+.31*math.Cos(3*math.Pi*t)+.2*u)
	case 2:
		c := mix(vec{214, 67, 103}, vec{229, 184, 190}, (u-.33)*2.3)
		return mix(c, vec{234, 210, 179}, clamp((u-.71)*4))
	case 1:
		edge := math.Abs(t)
		yellow := vec{250, 163, 18}
		rim := vec{152, 24, 81}
		if mini {
			rim = vec{135, 4, 37}
		}
		if cattleya {
			rim = vec{164, 21, 116}
		}
		throat := clamp((.689 - u - .39*edge + .087*math.Cos(21*t)) * 9)
		flame := math.Pow(.5+.5*math.Cos(31*t+1.1*math.Sin(5*u)), 6)
		if cattleya {
			throat = clamp((.57 - u - .33*edge + .04*math.Cos(27*t)) * 12)
			rim = mix(rim, vec{250, 121, 185}, sq(edge)*.37+.68*clamp((u-.79)*5))
		}
		col := mix(rim, yellow, throat)
		col = mix(col, vec{84, 9, 51}, .45*flame*clamp((u-.16)*6)*clamp((.87-u)*4))
		if !mini && !cattleya {
			col = mix(col, vec{239, 139, 165}, .68*edge+.32*clamp((u-.7)*4))
			col = mix(col, vec{143, 21, 65}, .91*freckles(u, t))
		}
		col = mix(col, vec{248, 166, 192}, clamp((u-.9)*10)*.52)
		return col.Mul(.904 + .091*math.Cos(19*t) + .06*math.Sin(14*u+7*t))
	}
	// Fine vein branching and a paler midrib run from base to tip. All
	// petals share the same patch, with no extra texture fetch in the game.
	vein := math.Pow(.5+.5*math.Cos(42*t+5*math.Sin(6*t+4*u)+7*u), 5)
	rib := math.Exp(-sq(7 * t))
	edge := math.Pow(math.Abs(t), 5)
	var c vec
	switch name {
	case "pintada":
		c = mix(vec{250, 154, 21}, vec{244, 225, 69}, u+.15*edge)
		c = mix(c, vec{128, 12, 24}, freckles(u, t))
	case "falena":
		c = mix(vec{176, 69, 104}, vec{168, 159, 163}, .21+1.6*u+.48*edge)
		c = mix(c, vec{183, 140, 158}, .42*clamp(1-u)*vein)
	case "cattleya":
		c = mix(vec{200, 100, 189}, vec{219, 160, 228}, u+.11*edge)
		c = mix(c, vec{247, 177, 228}, .62*rib+.46*edge)
	}
	return c.Mul(.915 + .067*u + .05*rib + .046*edge - .079*vein)
}

func channel(c float64) byte { return byte(min(255, max(0, c+.5))) }

// Reserve a quarter of the existing 2K atlas for four shared patches.
// The gutters extend the edge texels through the first four mip levels.
func pack(name string, slot int, data []byte) (*bytes.Buffer, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(image.Rect(0, 0, 2048, 2048))
	draw.CatmullRom.Scale(dst, image.Rect(0, 0, 1536, 2048), src, src.Bounds(), draw.Src, nil)
	for y := 0; y < 2048; y++ {
		tile := y / 512
		t := 2*clamp((float64(y%512)/511-.045)/.91) - 1
		for x := 0; x < 512; x++ {
			u := clamp((float64(x)/511 - .045) / .91)
			var c vec
			switch slot {
			case 0:
				c = pattern(name, tile, u, t)
			case 1:
				c = vec{255, 165 + 11*math.Cos(t*6), 0}
			case 2:
				c = vec{128 + 2*math.Sin(23*u+15*t), 128 + 5*math.Sin(31*t+4*u) + 2*math.Cos(113*t+5*u), 255}
			}
			dst.SetRGBA(1536+x, y, color.RGBA{channel(c[0]), channel(c[1]), channel(c[2]), 255})
		}
	}
	buf := new(bytes.Buffer)
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	return buf, enc.Encode(buf, dst)
}
