package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Local millimetres in the tilted plane of the scale. Positive depth
// points towards the customer. Each section shares the same atlas.
func dialPoint(x, y, d float64) vec {
	const c, s = .980580676, .196116135
	return vec{x - 2.5, 145 + c*y + s*d, 85 - s*y + c*d}.Mul(.001)
}

func (m *mesh) dial() {
	brass, red, ink := solid(.60, .75), solid(.74, .75), solid(.93, .75)
	type profile struct{ r, d float64 }
	turn := func(x, y float64, steps int, tex func(float64, float64) uv, rings ...profile) {
		// Keep adjacent rings connected so the offline simplifier can
		// collapse smooth sections at a distance.
		m.patch(steps, len(rings)-1, func(u, v float64) vec {
			t := v * float64(len(rings)-1)
			j := max(0, min(int(t), len(rings)-2))
			a, b := rings[j], rings[j+1]
			t -= float64(j)
			sn, c := math.Sincos(-tau * u)
			r := a.r + (b.r-a.r)*t
			return dialPoint(x+r*c, y+r*sn, a.d+(b.d-a.d)*t)
		}, tex)
	}
	// Rolled brass bezel, recess and the printed face.
	turn(0, 0, 80, brass, profile{75, 1}, profile{76, 5}, profile{79, 6.5}, profile{83, 6}, profile{86, 3}, profile{87, -7}, profile{82, -14})
	turn(0, 0, 80, ink, profile{73, .5}, profile{75, 2}, profile{76, 4})
	center := m.vertex(dialPoint(0, 0, 1), dialPoint(0, 0, 1).Sub(dialPoint(0, 0, 0)).Normalize(), uv{.75, .25})
	for i := 0; i <= 80; i++ {
		s, c := math.Sincos(tau * float64(i) / 80)
		k := m.vertex(dialPoint(74.9*c, 74.9*s, 1), v3(m.norm[center]), uv{.75 + .24*float32(c), .25 - .24*float32(s)})
		if i > 0 {
			m.indices = append(m.indices, center, k-1, k)
		}
	}
	// A separate tapered pointer, counterweight, bearing and two fasteners.
	m.patch(10, 5, func(u, v float64) vec {
		s, c := math.Sincos(tau * u)
		width := 3.15 - 2.77*v
		return dialPoint(width*c, 68*v, 4.5-1.02*s)
	}, red)
	m.patch(12, 6, func(u, v float64) vec {
		s, c := math.Sincos(tau * u)
		return dialPoint((1.6+3.7*math.Exp(-sq((v-.22)*5)))*c, 13*v-10, 4.45-1.44*s)
	}, red)
	turn(0, 0, 32, brass, profile{.06, 9}, profile{4, 8}, profile{7, 6}, profile{7, 2})
	turn(0, 0, 24, ink, profile{.05, 10}, profile{2.85, 9.7}, profile{3, 8})
	for _, x := range []float64{-48, 48} {
		turn(x, -1, 16, brass, profile{.04, 3.5}, profile{2.4, 3}, profile{3, 1})
		m.patch(1, 1, func(u, v float64) vec { return dialPoint(x+3*u-1.5, v-1.5, 3.6) }, ink)
	}
}

// A five-kilogram revolution with 100 steps of 50 g. Print only in the
// diffuse map, leaving the paper roughness independent of the markings.
func printFace(dst *image.RGBA) error {
	f, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return err
	}
	navy, ruby := color.RGBA{19, 45, 55, 255}, color.RGBA{157, 39, 22, 255}
	label := func(x, y float64, size float64, text string, col color.RGBA) error {
		face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return err
		}
		defer face.Close()
		d := font.Drawer{Dst: dst, Src: image.NewUniform(col), Face: face}
		b, _ := d.BoundString(text)
		d.Dot = fixed.P(1536+int(x), 512+int(y)).Sub(b.Min.Add(b.Max).Div(128))
		d.DrawString(text)
		return nil
	}
	for i := range 5 {
		s, c := math.Sincos(tau * float64(i) / 5)
		col := navy
		if i == 0 {
			col = ruby
		}
		if err := label(334*s, -334*c, 118, fmt.Sprint(i), col); err != nil {
			return err
		}
	}
	if err := label(0, 120, 75, "5 kg", navy); err != nil {
		return err
	}
	if err := label(0, 202, 53, "DIV. 50 g", navy); err != nil {
		return err
	}
	if err := label(-130, -105, 51, "CAIS", ruby); err != nil {
		return err
	}
	return label(130, -105, 51, "Nº 7", ruby)
}

func faceColor(x, y float64) vec {
	r := math.Hypot(x, y)
	a := math.Atan2(x, -y) * 100 / tau
	mark := math.Round(a)
	ink := vec{19, 45, 55}
	red := vec{166, 39, 23}
	start, width := 429., 2.8
	if int(mark)%10 == 0 {
		start, width = 389, 6
		ink = red
	} else if int(mark)%5 == 0 {
		start, width = 409, 4.2
	}
	if r > start && r < 466 && math.Abs(a-mark)*tau*r/100 < width {
		return ink
	}
	if math.Abs(r-468) < 3 || math.Abs(r-478) < 1.5 || math.Abs(r-268) < 2.8 {
		return ink
	}
	if math.Abs(r-258) < 1.5 || (math.Abs(y-163) < 2 && math.Abs(x) < 120) {
		return red
	}
	return vec{246, 235, 208}.Mul(1 - .09*math.Pow(clamp(r/480), 6))
}
