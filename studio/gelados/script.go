package main

import (
	"image"
	"image/color"

	"golang.org/x/image/vector"
)

// Paint the eight letters as brush outlines. The lowercase sits on a
// shallow arch, with the same forward lean on the downstrokes.
func sorvetes(dst *image.RGBA, dx, dy float32, ink color.RGBA) {
	r := vector.NewRasterizer(dst.Bounds().Dx(), dst.Bounds().Dy())
	var left, base float32
	begin := func(x, y float32) {
		r.Reset(dst.Bounds().Dx(), dst.Bounds().Dy())
		u := (x - 362) / 362
		left, base = 112+x+dx, 36+y+dy+11*u*u
	}
	position := func(x, y float32) (float32, float32) {
		return left + x + .235*(160-y), base + .95*y
	}
	move := func(x, y float32) { r.MoveTo(position(x, y)) }
	line := func(x, y float32) { r.LineTo(position(x, y)) }
	curve := func(x1, y1, x2, y2, x3, y3 float32) {
		a, b := position(x1, y1)
		c, d := position(x2, y2)
		x, y := position(x3, y3)
		r.CubeTo(a, b, c, d, x, y)
	}
	paint := func() {
		r.ClosePath()
		r.Draw(dst, dst.Bounds(), image.NewUniform(ink), image.Point{})
	}

	// S
	begin(0, -3)
	move(101, 46)
	curve(144, 10, 92, 8, 66, 23)
	curve(28, 46, 78, 59, 104, 77)
	curve(163, 115, 115, 165, 51, 165)
	curve(-24, 166, -21, 96, 39, 96)
	curve(53, 96, 59, 105, 59, 115)
	curve(20, 107, 5, 148, 48, 148)
	curve(88, 148, 108, 126, 64, 102)
	curve(30, 84, 1, 74, 9, 45)
	curve(18, 9, 73, -8, 115, 1)
	curve(153, 10, 151, 45, 124, 63)
	curve(110, 72, 90, 57, 101, 46)
	paint()

	// o
	begin(144, 1)
	move(94, 89)
	curve(104, 90, 110, 84, 119, 75)
	line(123, 88)
	curve(115, 99, 103, 105, 94, 105)
	curve(93, 141, 70, 163, 41, 163)
	curve(11, 163, -2, 140, 1, 108)
	curve(3, 76, 26, 52, 54, 52)
	curve(77, 52, 91, 64, 94, 89)
	r.ClosePath()
	move(60, 74)
	curve(42, 60, 23, 140, 44, 144)
	curve(58, 148, 70, 119, 70, 103)
	curve(58, 97, 56, 85, 60, 74)
	paint()

	// r
	begin(249, -2)
	move(0, 61)
	curve(13, 57, 24, 53, 34, 58)
	line(33, 82)
	curve(43, 60, 54, 51, 68, 54)
	curve(81, 57, 75, 85, 71, 94)
	curve(57, 102, 49, 97, 50, 83)
	curve(32, 98, 34, 137, 35, 157)
	curve(24, 162, 11, 165, 3, 160)
	line(1, 85)
	paint()

	// v
	begin(337, -1)
	move(0, 58)
	curve(13, 53, 24, 52, 34, 55)
	curve(33, 81, 37, 117, 47, 138)
	curve(58, 127, 66, 107, 67, 89)
	curve(52, 74, 57, 51, 73, 51)
	curve(89, 51, 92, 71, 88, 90)
	curve(97, 91, 105, 86, 112, 78)
	line(115, 92)
	curve(104, 103, 94, 107, 84, 106)
	curve(78, 127, 66, 149, 53, 159)
	curve(46, 164, 27, 165, 21, 157)
	curve(10, 139, 1, 94, 0, 58)
	paint()

	// The loop of each e turns up into the next letter.
	e := func(x, y float32) {
		begin(x, y)
		move(34, 121)
		curve(36, 161, 83, 145, 108, 103)
		line(112, 118)
		curve(90, 153, 65, 165, 41, 163)
		curve(12, 161, -3, 140, 1, 107)
		curve(5, 72, 29, 51, 58, 52)
		curve(105, 54, 97, 112, 34, 121)
		r.ClosePath()
		move(34, 105)
		curve(68, 96, 69, 66, 58, 68)
		curve(48, 69, 37, 88, 34, 105)
		paint()
	}
	e(434, 1)

	// t
	begin(534, -2)
	move(-10, 57)
	line(8, 56)
	line(10, 22)
	curve(20, 16, 35, 14, 45, 16)
	line(42, 54)
	line(71, 53)
	curve(72, 59, 70, 67, 67, 73)
	line(41, 74)
	curve(38, 126, 35, 142, 46, 142)
	curve(57, 142, 67, 126, 79, 108)
	line(83, 121)
	curve(71, 147, 53, 164, 31, 164)
	curve(2, 164, 5, 134, 7, 75)
	line(-14, 76)
	line(-10, 57)
	paint()
	e(607, 0)

	// s
	begin(711, 1)
	move(-7, 111)
	curve(4, 92, 14, 73, 17, 61)
	curve(26, 55, 39, 51, 49, 53)
	curve(49, 84, 79, 93, 78, 121)
	curve(77, 145, 59, 164, 29, 164)
	curve(5, 164, -3, 149, 0, 138)
	curve(3, 129, 15, 124, 22, 129)
	curve(22, 153, 50, 150, 46, 129)
	curve(44, 115, 32, 105, 26, 87)
	curve(19, 103, 10, 117, 1, 127)
	paint()
}
