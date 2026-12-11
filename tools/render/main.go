// Command render draws a world.json as an isometric PNG, the same way world.html does.
//
//	go run ./tools/render world/world.json out.png [block-size]
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sort"
	"strconv"

	"github.com/LukasCS/terraworld/internal/world"
)

var colors = map[string][3]float64{
	"stone": {154, 160, 166}, "sandstone": {216, 195, 138}, "obsidian": {70, 56, 102},
	"roof": {181, 71, 58}, "flag": {229, 57, 53},
}

type pt struct{ x, y float64 }

func fillPoly(img *image.RGBA, poly []pt, c color.RGBA) {
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, p := range poly {
		minY, maxY = math.Min(minY, p.y), math.Max(maxY, p.y)
	}
	b := img.Bounds()
	for y := int(math.Floor(minY)); y <= int(math.Ceil(maxY)); y++ {
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		fy := float64(y) + 0.5
		var xs []float64
		for i := range poly {
			a, d := poly[i], poly[(i+1)%len(poly)]
			if (a.y <= fy && d.y > fy) || (d.y <= fy && a.y > fy) {
				xs = append(xs, a.x+(fy-a.y)/(d.y-a.y)*(d.x-a.x))
			}
		}
		sort.Float64s(xs)
		for i := 0; i+1 < len(xs); i += 2 {
			for x := int(math.Ceil(xs[i] - 0.5)); x < int(math.Ceil(xs[i+1]-0.5)); x++ {
				if x >= b.Min.X && x < b.Max.X {
					img.SetRGBA(x, y, c)
				}
			}
		}
	}
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: render world.json out.png [block-size]")
		os.Exit(2)
	}
	w, err := world.ReadWorld(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	size := 12.0
	if len(os.Args) > 3 {
		size, _ = strconv.ParseFloat(os.Args[3], 64)
	}
	blocks := map[world.Pos]string{}
	for _, c := range w.Castles {
		for _, raw := range c.Blocks {
			x, _ := raw[0].(float64)
			y, _ := raw[1].(float64)
			z, _ := raw[2].(float64)
			t, _ := raw[3].(string)
			blocks[world.Pos{X: int(x), Y: int(y), Z: int(z)}] = t
		}
	}
	tw, th, h := size, size/2, size*0.6
	px := func(x, z float64) float64 { return (x - z) * tw / 2 }
	py := func(x, z, y float64) float64 { return (x+z)*th/2 - y*h }
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for p := range blocks {
		for _, c := range [][3]float64{{0, 0, 0}, {1, 0, 0}, {0, 0, 1}, {1, 0, 1}} {
			for _, dy := range []float64{0, 1} {
				sx := px(float64(p.X)+c[0], float64(p.Z)+c[2])
				sy := py(float64(p.X)+c[0], float64(p.Z)+c[2], float64(p.Y)+dy)
				minX, maxX = math.Min(minX, sx), math.Max(maxX, sx)
				minY, maxY = math.Min(minY, sy), math.Max(maxY, sy)
			}
		}
	}
	pad := 16.0
	img := image.NewRGBA(image.Rect(0, 0, int(maxX-minX+2*pad), int(maxY-minY+2*pad)))
	bg := color.RGBA{18, 21, 27, 255}
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bg.R, bg.G, bg.B, bg.A
	}
	ox, oy := pad-minX, pad-minY
	P := func(x, z, y float64) pt { return pt{ox + px(x, z), oy + py(x, z, y)} }
	for _, p := range world.Sorted(blocks) {
		rgb, ok := colors[blocks[p]]
		if !ok {
			rgb = [3]float64{200, 200, 200}
		}
		x, y, z := float64(p.X), float64(p.Y), float64(p.Z)
		shade := func(f float64) color.RGBA {
			return color.RGBA{uint8(math.Round(rgb[0] * f)), uint8(math.Round(rgb[1] * f)), uint8(math.Round(rgb[2] * f)), 255}
		}
		fillPoly(img, []pt{P(x, z+1, y+1), P(x+1, z+1, y+1), P(x+1, z+1, y), P(x, z+1, y)}, shade(0.72))
		fillPoly(img, []pt{P(x+1, z, y+1), P(x+1, z+1, y+1), P(x+1, z+1, y), P(x+1, z, y)}, shade(0.55))
		fillPoly(img, []pt{P(x, z, y+1), P(x+1, z, y+1), P(x+1, z+1, y+1), P(x, z+1, y+1)}, shade(1))
	}
	f, err := os.Create(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%dx%d, %d blocks)\n", os.Args[2], img.Bounds().Dx(), img.Bounds().Dy(), len(blocks))
}
