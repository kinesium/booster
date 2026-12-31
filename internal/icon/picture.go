package icon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"
)

// painted says for each of side x side points of the grid which shape lies on top,
// from 1; 0 for none.
func (i Icon) painted(side int) []uint8 {
	out := make([]uint8, side*side)
	unit := float64(grid) / float64(side)
	type crossing struct {
		x   float64
		dir int
	}
	for n, s := range i.Shapes {
		p, err := pathOf(s.Path)
		if err != nil {
			continue
		}
		lines := p.lines()
		for row := range side {
			y := (float64(row) + 0.5) * unit
			var at []crossing
			for _, l := range lines {
				dir := 1
				if l.y0 > l.y1 {
					l, dir = edge{l.x1, l.y1, l.x0, l.y0}, -1
				}
				if y >= l.y0 && y < l.y1 {
					at = append(at, crossing{l.x0 + (y-l.y0)*(l.x1-l.x0)/(l.y1-l.y0), dir})
				}
			}
			slices.SortFunc(at, func(a, b crossing) int { return int(math.Copysign(1, a.x-b.x)) })
			winding := 0
			for k := 0; k+1 < len(at); k++ {
				if winding += at[k].dir; winding == 0 {
					continue
				}
				from, to := int(math.Ceil(at[k].x/unit-0.5)), int(math.Ceil(at[k+1].x/unit-0.5))
				for col := max(from, 0); col < min(to, side); col++ {
					out[row*side+col] = uint8(n + 1)
				}
			}
		}
	}
	return out
}

const looked = 4 * grid

// body is the thing above the water as points: ink or light, and no hole.
func (i Icon) body() []bool {
	on := i.painted(looked)[:looked*looked*aboveWater/grid]
	out := make([]bool, len(on))
	for k, n := range on {
		out[k] = n > 0 && i.Shapes[n-1].Tone != Deep
	}
	return out
}

func (i Icon) covered() float64 {
	n := 0
	for _, on := range i.body() {
		if on {
			n++
		}
	}
	return float64(n) / float64(looked*looked*aboveWater/grid)
}

// Alike says that two icons have nearly the same outline, so that only their colour
// tells them apart.
func Alike(a, b Icon) bool {
	both, either := 0, 0
	other := b.body()
	for k, on := range a.body() {
		if on || other[k] {
			either++
		}
		if on && other[k] {
			both++
		}
	}
	return either > 0 && float64(both)/float64(either) >= mostAlike
}

type rgb [3]float64

var (
	pictureGround = rgb{44, 97, 168}
	pictureInk    = rgb{246, 250, 255}
	pictureTones  = map[Tone]rgb{Ink: pictureInk, Light: pictureInk.over(pictureGround, 0.58), Deep: rgb{}.over(pictureGround, 0.38)}
	pictureWater  = rgb{}.over(pictureGround, 0.14)
	pictureAround = color.RGBA{26, 34, 46, 255}
)

const waterHides = 0.76

func (a rgb) over(b rgb, much float64) rgb {
	var out rgb
	for k := range out {
		out[k] = a[k]*much + b[k]*(1-much)
	}
	return out
}

// waterAt is the height of the water that the page draws (water in frontend/src/marks.ts).
func waterAt(x float64) float64 { return 11 + 1.05*math.Sin(2*math.Pi*(x-2)/10) }

var pictureSizes = []int{192, 52, 26, 16}

// Picture is the icon as the window shows it, large and then at the sizes of the
// window, as a PNG.
func (i Icon) Picture() ([]byte, error) {
	const gap, fine = 16, 4
	width := gap
	for _, size := range pictureSizes {
		width += size + gap
	}
	img := image.NewRGBA(image.Rect(0, 0, width, pictureSizes[0]+2*gap))
	for k := 0; k < len(img.Pix); k += 4 {
		img.Pix[k], img.Pix[k+1], img.Pix[k+2], img.Pix[k+3] = pictureAround.R, pictureAround.G, pictureAround.B, pictureAround.A
	}
	left := gap
	for _, size := range pictureSizes {
		side := size * fine
		on := i.painted(side)
		for y := range size {
			for x := range size {
				var sum rgb
				for k := range fine * fine {
					row, col := y*fine+k/fine, x*fine+k%fine
					c := pictureGround
					if n := on[row*side+col]; n > 0 {
						c = pictureTones[i.Shapes[n-1].Tone]
					}
					unit := float64(grid) / float64(side)
					if (float64(row)+0.5)*unit > waterAt((float64(col)+0.5)*unit) {
						c = pictureWater.over(c, waterHides)
					}
					for part := range sum {
						sum[part] += c[part] / (fine * fine)
					}
				}
				img.SetRGBA(left+x, gap+y, color.RGBA{uint8(sum[0]), uint8(sum[1]), uint8(sum[2]), 255})
			}
		}
		left += size + gap
	}
	var b bytes.Buffer
	err := png.Encode(&b, img)
	return b.Bytes(), err
}
