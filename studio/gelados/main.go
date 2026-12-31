// Command gelados paints the Sorvetes da Praça enamel sign on the street vendor's cart.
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

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var (
	red   = color.RGBA{195, 44, 37, 255}
	ivory = color.RGBA{255, 241, 193, 255}
	teal  = color.RGBA{13, 91, 91, 255}
	gold  = color.RGBA{205, 141, 56, 255}
)

func lettering(dst *image.RGBA, typeface []byte, size float64, txt string, x, y int, c color.RGBA, gap int) {
	f, err := opentype.Parse(typeface)
	if err != nil {
		log.Fatal(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		log.Fatal(err)
	}
	defer face.Close()
	w := font.MeasureString(face, txt) + fixed.I(gap*(len([]rune(txt))-1))
	d := font.Drawer{Dst: dst, Face: face, Src: image.NewUniform(c), Dot: fixed.Point26_6{X: fixed.I(x) - w/2, Y: fixed.I(y)}}
	for _, r := range txt {
		d.DrawString(string(r))
		d.Dot.X += fixed.I(gap)
	}
}

func main() {
	out := flag.String("out", "../game/art/gelados.png", "sign texture")
	flag.Parse()
	// Draw at the final aspect ratio, then pack into a square mip chain.
	p := image.NewRGBA(image.Rect(0, 0, 1024, 320))
	rng := rand.New(rand.NewPCG(4472, 61))
	for y := range 320 {
		for x := range 1024 {
			u, v := math.Abs(float64(x)-512), math.Abs(float64(y)-160)
			d := math.Hypot(math.Max(u-431, 0), math.Max(v-80, 0))
			c := ivory
			switch {
			case d > 74:
				c = gold
			case d > 58:
				c = teal
			case d > 53:
				c = gold
			case math.Hypot(u-457, v) < 11:
				c = teal
			case math.Abs(float64(y)-240) < 3 && u > 218 && u < 338:
				c = teal
			case math.Abs(float64(y)-240)+math.Abs(u-367) < 13:
				c = red
			}
			p.SetRGBA(x, y, c)
		}
	}
	sorvetes(p, 3, 6, color.RGBA{222, 160, 72, 255})
	sorvetes(p, 0, 0, red)
	lettering(p, gobold.TTF, 52, "DA PRAÇA", 512, 258, teal, 16)
	// Apply the same fine grain to the lettering and the enamel.
	for y := range p.Bounds().Dy() {
		for x := range p.Bounds().Dx() {
			c := p.RGBAAt(x, y)
			n := uint8(rng.IntN(9))
			p.SetRGBA(x, y, color.RGBA{c.R - n, c.G - n, c.B - n, 255})
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, 512, 512))
	draw.CatmullRom.Scale(dst, dst.Bounds(), p, p.Bounds(), draw.Src, nil)
	file, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	if err = png.Encode(file, dst); err != nil {
		log.Fatal(err)
	}
	if err = file.Close(); err != nil {
		log.Fatal(err)
	}
}
