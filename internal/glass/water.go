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

// Sea is what the glass does to what lies behind it, where the system draws it.
type Sea struct {
	// Blur is the radius of the blur and Bend how far the water moves a point, from one side to the other, both in points.
	Blur, Bend float64
	// Light is how much the light that the water gathers shows, from 0 to 1.
	Light float64
}

// SeaOf has the two settings of the glass, each from 0 to 100, in steps that look
// alike. The eye sees a blur by its share: from 5 to 10 is a large step, from 60 to
// 65 is none. A soft picture hides a small bend, so the bend grows with the blur.
func SeaOf(blur, refraction float64) Sea {
	share := func(v float64) float64 { return min(100, max(0, v)) / 100 }
	radius := 100 * share(blur) * share(blur)
	return Sea{Blur: radius, Bend: share(refraction) * (120 + 6*radius), Light: share(refraction)}
}

// slopes is how steep a water is at each point of its tile, across and down, from -1
// to 1. The tile repeats without a seam.
func slopes(kind, size int) [][2]float64 {
	all := make([][2]float64, size*size)
	most := 0.0
	for y := range size {
		for x := range size {
			across, down := 2*math.Pi*float64(x)/float64(size), 2*math.Pi*float64(y)/float64(size)
			across, down = across+0.25*math.Sin(down+float64(kind)), down+0.25*math.Sin(across+2*float64(kind))
			at := &all[y*size+x]
			for i, w := range waters[kind] {
				phase := w.across*across + w.down*down + 2.1*float64(i)
				slope := w.height * (math.Cos(phase) + 0.35*math.Cos(2*phase)) / math.Hypot(w.across, w.down)
				at[0] += slope * w.across
				at[1] += slope * w.down
			}
			most = max(most, math.Abs(at[0]), math.Abs(at[1]))
		}
	}
	for i := range all {
		all[i][0] /= most
		all[i][1] /= most
	}
	return all
}

// Water is how a surface of water bends the light: red is how far a point behind it
// moves across, and green how far down, with the middle as no move. Blue is full, so
// nothing shows unbent.
func Water(kind, size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for i, slope := range slopes(kind, size) {
		part := func(v float64) uint8 { return uint8(math.Round(127.5 + 127*v)) }
		copy(img.Pix[4*i:], []uint8{part(slope[0]), part(slope[1]), 255, 255})
	}
	return img
}

// Light is where that water gathers the light and where it takes it away, as greys
// around the middle one, which changes nothing: rays fall evenly on the tile, and
// each lands where the slope under it sends it.
func Light(kind, size int) *image.RGBA {
	const rays = 3 // on each side of a point
	depth := float64(size) / 17
	steep := slopes(kind, size)
	light := make([]float64, size*size)
	wrap := func(i int) int { return ((i % size) + size) % size }
	for y := range size {
		for x := range size {
			here, across, down := steep[y*size+x], steep[y*size+wrap(x+1)], steep[wrap(y+1)*size+x]
			for r := range rays * rays {
				dx, dy := float64(r%rays)/rays, float64(r/rays)/rays
				lands := func(at, part int, d float64) float64 {
					return float64(at) + d + depth*(here[part]+dx*(across[part]-here[part])+dy*(down[part]-here[part]))
				}
				left, fromLeft := math.Modf(lands(x, 0, dx) + float64(size))
				top, fromTop := math.Modf(lands(y, 1, dy) + float64(size))
				for corner := range 4 {
					cx, cy := corner%2, corner/2
					part := math.Abs(1-float64(cx)-fromLeft) * math.Abs(1-float64(cy)-fromTop)
					light[wrap(int(top)+cy)*size+wrap(int(left)+cx)] += part / (rays * rays)
				}
			}
		}
	}
	for range 3 {
		soft := make([]float64, size*size)
		for i := range soft {
			for near := range 9 {
				soft[i] += light[wrap(i/size+near/3-1)*size+wrap(i%size+near%3-1)] / 9
			}
		}
		light = soft
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for i, l := range light {
		l = math.Pow(l, 2.5)
		grey := uint8(math.Round(255 * l / (1 + l)))
		copy(img.Pix[4*i:], []uint8{grey, grey, grey, 255})
	}
	return img
}
