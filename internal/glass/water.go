package glass

import (
	"image"
	"math"
)

// wave is one wave of water: how often it goes over a tile in each direction, and its height.
type wave struct{ across, down, height float64 }

var waters = [][]wave{
	{{1, 1, 1}, {-1, 2, 0.9}, {2, -1, 0.8}, {3, 2, 0.5}, {-3, 3, 0.4}, {1, 5, 0.3}, {6, -2, 0.2}, {-4, 6, 0.16}},
	{{1, -1, 1}, {2, 1, 0.9}, {-1, -2, 0.8}, {-2, 3, 0.5}, {4, 2, 0.4}, {5, -1, 0.3}, {2, 6, 0.2}, {-6, -4, 0.16}},
}

// Waters is how many different waters there are. Two that flow over each other look like one that lives.
var Waters = len(waters)

// Water is how a surface of water bends the light, as a tile that repeats without
// a seam: red is how far a point behind it moves across, and green how far down,
// with the middle as no move. Blue is full, so nothing shows unbent.
func Water(kind, size int) *image.RGBA {
	slopes := make([][2]float64, size*size)
	most := 0.0
	for y := range size {
		for x := range size {
			across, down := 2*math.Pi*float64(x)/float64(size), 2*math.Pi*float64(y)/float64(size)
			across, down = across+0.25*math.Sin(down+float64(kind)), down+0.25*math.Sin(across+2*float64(kind))
			at := &slopes[y*size+x]
			for i, w := range waters[kind] {
				phase := w.across*across + w.down*down + 2.1*float64(i)
				slope := w.height * (math.Cos(phase) + 0.35*math.Cos(2*phase)) / math.Hypot(w.across, w.down)
				at[0] += slope * w.across
				at[1] += slope * w.down
			}
			most = max(most, math.Abs(at[0]), math.Abs(at[1]))
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for i, slope := range slopes {
		part := func(v float64) uint8 { return uint8(math.Round(127.5 + 127*v/most)) }
		copy(img.Pix[4*i:], []uint8{part(slope[0]), part(slope[1]), 255, 255})
	}
	return img
}
