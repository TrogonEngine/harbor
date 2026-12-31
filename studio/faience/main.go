// Command faience paints the timber backing of the pottery cabinet.
// The lettering, azulejo borders and gold lining share one texture.
package main

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"math/rand/v2"
	"os"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gosmallcaps"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const width = 1024

var (
	gold   = color.RGBA{226, 160, 71, 255}
	light  = color.RGBA{255, 240, 190, 255}
	cobalt = color.RGBA{18, 53, 94, 255}
	teal   = color.RGBA{22, 120, 132, 255}
)

func tile(x, y float64) color.RGBA {
	// Rotate a pair of painted leaves into each quarter of the tile.
	u, v := math.Abs(2*x-1), math.Abs(2*y-1)
	r := math.Hypot(u, v)
	a := math.Atan2(v, u)
	switch {
	case max(u, v) > .962:
		return cobalt
	case max(u, v) > .91:
		return gold
	case r < .119:
		return gold
	case r < .174:
		return cobalt
	case r < .4+.31*math.Cos(4*a):
		if r < .29+.30*math.Cos(4*a) {
			return teal
		}
		return cobalt
	case math.Abs(u-v) < .10 && u+v < 1.32:
		return gold
	case math.Hypot(1-u, 1-v) < .49:
		return cobalt
	case math.Abs(r-.79) < .042:
		return teal
	default:
		return light
	}
}

func panel(x, y float64) color.RGBA {
	// Map pixels to the back wall, 2.48 m wide, from 0.76 to 2.50 m.
	x = math.Abs((x - .5) * 2.48)
	y = 2.5 - y*1.74
	if y > 2.13 || y < 1.001 || x > 1.113 {
		return tile(math.Mod(x/.16+.5, 1), math.Mod(y/.16+.75, 1))
	}
	// The central arch is wider to fit the oval platter.
	offset, r := x, .423
	if x > .429 {
		offset, r = math.Abs(x-.771), .338
	}
	top := 1.82 - .22*math.Pow(offset/r, 3)
	d := math.Min(r-offset, math.Min(top-y, y-1.009))
	u, v := x-.884, y-1.963
	if y > 1.833 {
		if math.Abs(v) > .148 || math.Abs(math.Abs(v)-.133) < .0028 {
			return gold
		}
		if math.Abs(u)+1.42*math.Abs(v) < .092 {
			if math.Hypot(u, v) < .026 {
				return cobalt
			}
			return gold
		}
		if x > .982 && math.Abs(v) < .006 {
			return light
		}
		return color.RGBA{14, 54, 73, 255}
	}
	if d < .009 || math.Abs(d-.029) < .0025 {
		return gold
	}
	if d < .03 {
		return cobalt
	}
	// Small, low-contrast motifs behind the pieces.
	g := math.Sin(57*x) * math.Cos(41*y)
	grain := math.Sin(247*x+2*math.Sin(8*x+y)) + .6*math.Cos(439*x)
	l := math.Min(1, math.Max(.15, .46+.65*d+.11*g+.04*grain))
	return color.RGBA{uint8(12 + 16*l), uint8(36 + 94*l), uint8(51 + 91*l), 255}
}

func paint() (*image.RGBA, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, width))
	rng := rand.New(rand.NewPCG(942, 108))
	for y := range width {
		for x := range width {
			c := panel((float64(x)+.5)/width, (float64(y)+.5)/width)
			n := uint8(rng.IntN(10))
			img.SetRGBA(x, y, color.RGBA{c.R - n, c.G - n, c.B - n, 255})
		}
	}
	f, err := opentype.Parse(gosmallcaps.TTF)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 63, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	defer face.Close()
	const text = "PINTURA À MÃO"
	gap := fixed.I(7)
	size := font.MeasureString(face, text) + fixed.Int26_6(len([]rune(text))-1)*gap
	for i, ink := range []color.RGBA{cobalt, gold, light} {
		d := font.Drawer{Dst: img, Src: image.NewUniform(ink), Face: face, Dot: fixed.Point26_6{X: fixed.I(width/2+2-i) - size/2, Y: fixed.I(343 - 2*i)}}
		for _, r := range text {
			d.DrawString(string(r))
			d.Dot.X += gap
		}
	}
	return img, nil
}

func main() {
	out := flag.String("out", "../game/art/faience.png", "cabinet art")
	flag.Parse()
	img, err := paint()
	if err != nil {
		log.Fatal(err)
	}
	file, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	if err = png.Encode(file, img); err != nil {
		log.Fatal(err)
	}
	if err = file.Close(); err != nil {
		log.Fatal(err)
	}
}
