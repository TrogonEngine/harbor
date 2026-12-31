// Command fruitcards paints the fruit stall's three enamel labels onto
// one 512 px sheet. Run from studio with go run ./fruitcards.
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
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

func main() {
	out := flag.String("out", "../game/art/produce.png", "output atlas")
	flag.Parse()
	f, err := opentype.Parse(gobolditalic.TTF)
	if err != nil {
		log.Fatal(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 78, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		log.Fatal(err)
	}
	defer face.Close()
	img := image.NewRGBA(image.Rect(0, 0, 512, 512))
	ink := color.RGBA{19, 52, 47, 255}
	trim := color.RGBA{47, 90, 79, 255}
	gold := color.RGBA{189, 116, 46, 255}
	rng := rand.New(rand.NewPCG(145, 83))
	for y := range 512 {
		for x := range 512 {
			c := color.RGBA{249, 232, 186, 255}
			u, v := math.Abs(float64(x)-256), math.Abs(float64(min(509, y)%170)-86)
			// Double painted rule with quarter-round corners, and two studs.
			d := math.Hypot(max(u-214, 0), max(v-38, 0))
			if d > 29 || (d > 21 && d < 25) {
				c = trim
			}
			if d > 25 && d < 28 {
				c = gold
			}
			if math.Abs(u-209)+v < 12 {
				c = gold
			}
			if math.Hypot(u-209, v) < 7 {
				c = ink
			}
			if math.Hypot(u-207, v-2) < 3 {
				c = gold
			}
			if rng.IntN(97) == 0 && d > 19 {
				c = color.RGBA{154, 108, 51, 255}
			}
			g := uint8(rng.IntN(12))
			img.SetRGBA(x, y, color.RGBA{c.R - g, c.G - g, c.B - g, 255})
		}
	}
	drawer := font.Drawer{Dst: img, Face: face, Src: image.NewUniform(ink)}
	for i, text := range []string{"Laranjas", "Peras", "Maçãs"} {
		b, _ := font.BoundString(face, text)
		drawer.Dot = fixed.P(256, 86+i*170).Sub(b.Min.Add(b.Max).Div(128))
		drawer.DrawString(text)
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
