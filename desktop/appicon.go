//go:build ignore

// Generate the Windows resource from the same two polygons as the wordmark.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

type point struct{ x, y float64 }

func in(poly []point, x, y float64) bool {
	hit := false
	for i, p := range poly {
		q := poly[(i+1)%len(poly)]
		if (p.y > y) != (q.y > y) && x < (q.x-p.x)*(y-p.y)/(q.y-p.y)+p.x {
			hit = !hit
		}
	}
	return hit
}
func main() {
	a := []point{{2, 33}, {19, 4}, {21, 4}, {28, 16}, {20, 16}, {10, 34}, {2, 34}}
	b := []point{{15, 34}, {19, 27}, {28, 27}, {23, 18}, {31, 18}, {39, 33}, {37, 34}}
	im := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	for i := 0; i < 128; i++ {
		for j := 0; j < 128; j++ {
			x := (float64(i) + 0.5) / 3.2
			y := (float64(j) + 0.5) / 3.2
			if math.Hypot(math.Max(0, math.Abs(x-20)-11), math.Max(0, math.Abs(y-20)-11)) > 9 {
				continue
			}
			col := color.NRGBA{16, 35, 46, 255}
			x, y = (x-20)*1.18+20, (y-20)*1.18+19
			if in(a, x, y) {
				col = color.NRGBA{86, 235, 192, 255}
			}
			if in(b, x, y) {
				col = color.NRGBA{66, 197, 206, 255}
			}
			im.SetNRGBA(i, j, col)
		}
	}
	var p bytes.Buffer
	if err := png.Encode(&p, im); err != nil {
		panic(err)
	}
	buf := []byte{0, 0, 1, 0, 1, 0, 128, 128, 0, 0, 1, 0, 32, 0}
	buf = binary.LittleEndian.AppendUint32(buf, uint32(p.Len()))
	buf = binary.LittleEndian.AppendUint32(buf, 22)
	if err := os.WriteFile("dist/app.ico", append(buf, p.Bytes()...), 0644); err != nil {
		panic(err)
	}
}
