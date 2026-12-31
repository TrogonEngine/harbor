// Command galerias bakes the enamel dial and two gilded fascia boards.
// Pass the path to Liberation Serif Bold. The game only embeds the paint.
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
	"path/filepath"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var (
	navy  = color.RGBA{21, 44, 56, 255}
	gold  = color.RGBA{187, 135, 57, 255}
	cream = color.RGBA{255, 231, 161, 255}
)

func letters(im *image.RGBA, f *opentype.Font, size float64, x, y, gap int, s string, c color.RGBA) {
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		log.Fatal(err)
	}
	defer face.Close()
	d := font.Drawer{Dst: im, Src: image.NewUniform(c), Face: face}
	w := 0
	for _, r := range s {
		w += d.MeasureString(string(r)).Round() + gap
	}
	d.Dot = fixed.P(x-(w-gap)/2, y)
	for _, r := range s {
		d.DrawString(string(r))
		d.Dot.X += fixed.I(gap)
	}
}

func dial(f *opentype.Font) *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, 1024, 1024))
	rng := rand.New(rand.NewPCG(78, 5))
	for y := range 1024 {
		for x := range 1024 {
			u, v := float64(x)-511.5, 511.5-float64(y)
			r := math.Hypot(u, v)
			a := math.Atan2(u, v)
			tick := math.Round(a * 30 / math.Pi)
			dist := math.Abs(a*30/math.Pi-tick) * math.Pi / 30 * r
			paper := int(12*rng.Float64() - 6 - 15*math.Pow(min(1, r/500), 4) + 2*math.Sin(.09*u)*math.Cos(.12*v))
			c := color.RGBA{uint8(241 + paper), uint8(230 + paper), uint8(201 + paper), 255}
			switch {
			case r > 484 || math.Abs(r-425) < 3 || math.Abs(r-277) < 2.5:
				c = navy
			case math.Abs(r-478) < 4 || math.Abs(r-434) < 2 || math.Abs(r-266) < 3 || math.Abs(r-166) < 2:
				c = gold
			case r > 435 && r < 478 && ((int(tick)%5 == 0 && dist < 6) || (r > 453 && dist < 2.6)):
				c = navy
			case r < 159:
				// Split each compass point into brass and shadow.
				sector := math.Round(a * 8 / math.Pi)
				limit := float64(85)
				if int(sector)%4 == 0 {
					limit = 157
				} else if int(sector)%2 == 0 {
					limit = 121
				}
				delta := a - sector*math.Pi/8
				if r*(1/limit+math.Abs(math.Sin(delta))/12) < 1 {
					c = gold
					if delta < 0 {
						c = navy
					}
				}
			}
			im.SetRGBA(x, y, c)
		}
	}
	// Keep the bottom half of the chapter ring upright from the street.
	for i, s := range []string{"XII", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI"} {
		a := float64(i) * math.Pi / 6
		x, y := 512+int(math.Round(351*math.Sin(a))), 512-int(math.Round(351*math.Cos(a)))
		letters(im, f, 87, x, y+29, -3, s, navy)
	}
	letters(im, f, 52, 512, 311, 10, "CAIS", navy)
	letters(im, f, 35, 512, 739, 6, "PORTO", navy)
	return im
}
func fascia(f *opentype.Font, name string, base color.RGBA) *image.RGBA {
	src := image.NewRGBA(image.Rect(0, 0, 4096, 300))
	rng := rand.New(rand.NewPCG(19, 55))
	for y := range 300 {
		for x := range 4096 {
			edge := min(x, 4095-x, y, 299-y)
			grain := int(7*rng.Float64() + 3*math.Cos(.004*float64(x)+.47*float64(y)) - 4)
			c := color.RGBA{uint8(int(base.R) + grain), uint8(int(base.G) + grain), uint8(int(base.B) + grain), 255}
			dx := math.Abs(math.Abs(float64(x)-2048) - 1680)
			dy := math.Abs(float64(y) - 150)
			switch {
			case edge < 6 || edge >= 17 && edge < 21:
				c = gold
			case dx+dy < 48 || (dx > 90 && dx < 283 && dy < 3):
				c = cream
			case math.Abs(dx+dy-70) < 4 || (dx > 115 && dx < 227 && math.Abs(dy-15) < 2):
				c = gold
			}
			src.SetRGBA(x, y, c)
		}
	}
	gap := 49
	if name == "LIVRARIA" {
		gap = 93
	}
	letters(src, f, 247, 2052, 233, gap, name, color.RGBA{81, 48, 21, 255})
	letters(src, f, 247, 2050, 229, gap, name, gold)
	letters(src, f, 247, 2048, 223, gap, name, cream)
	// The game stretches this square onto a 4.4 m wide sign.
	dst := image.NewRGBA(image.Rect(0, 0, 1024, 1024))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	return dst
}
func main() {
	fp := flag.String("font", "/usr/share/fonts/liberation-serif-fonts/LiberationSerif-Bold.ttf", "Liberation Serif Bold TTF")
	out := flag.String("out", "../game/art", "Harbor art directory")
	flag.Parse()
	data, err := os.ReadFile(*fp)
	if err != nil {
		log.Fatal(err)
	}
	f, err := opentype.Parse(data)
	if err != nil {
		log.Fatal(err)
	}
	for name, im := range map[string]*image.RGBA{"mostrador": dial(f), "louca": fascia(f, "LOUÇA DO CAIS", color.RGBA{13, 61, 69, 255}), "livros": fascia(f, "LIVRARIA", color.RGBA{105, 31, 26, 255})} {
		file, err := os.Create(filepath.Join(*out, name+".png"))
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(file, im); err != nil {
			log.Fatal(err)
		}
		if err := file.Close(); err != nil {
			log.Fatal(err)
		}
	}
}
