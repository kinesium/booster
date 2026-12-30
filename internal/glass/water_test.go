package glass

import (
	"math"
	"testing"
)

func TestWaterMovesTheLightBothWaysAlike(t *testing.T) {
	for kind := range Waters {
		img := Water(kind, 128)
		var sum [2]float64
		least, most := [2]uint8{255, 255}, [2]uint8{}
		for i := 0; i < len(img.Pix); i += 4 {
			for part := range 2 {
				v := img.Pix[i+part]
				sum[part] += float64(v)
				least[part], most[part] = min(least[part], v), max(most[part], v)
			}
			if img.Pix[i+2] != 255 || img.Pix[i+3] != 255 {
				t.Fatalf("water %d lets something through unbent", kind)
			}
		}
		for part := range 2 {
			if mean := sum[part] / (128 * 128); math.Abs(mean-127.5) > 6 {
				t.Errorf("water %d moves everything one way: %.1f", kind, mean)
			}
			if least[part] > 60 || most[part] < 195 {
				t.Errorf("water %d hardly moves the light: %d to %d", kind, least[part], most[part])
			}
		}
	}
}

func TestWaterRepeatsWithoutASeam(t *testing.T) {
	const size = 128
	apart := func(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }
	for kind := range Waters {
		img := Water(kind, size)
		within, seam := 0, 0
		for y := range size {
			for x := range size {
				a, b, c := img.RGBAAt(x, y), img.RGBAAt((x+1)%size, y), img.RGBAAt(x, (y+1)%size)
				step := max(apart(a.R, b.R), apart(a.G, b.G), apart(a.R, c.R), apart(a.G, c.G))
				if x == size-1 || y == size-1 {
					seam = max(seam, step)
				} else {
					within = max(within, step)
				}
			}
		}
		if seam > within+1 {
			t.Errorf("water %d steps by %d at its seam, and by %d elsewhere", kind, seam, within)
		}
	}
}
