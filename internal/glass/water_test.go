package glass

import (
	"image"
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
	for kind := range Waters {
		for name, img := range map[string]*image.RGBA{"water": Water(kind, size), "light": Light(kind, size)} {
			within, seam := 0, 0
			for y := range size {
				for x := range size {
					here, right, below := img.RGBAAt(x, y), img.RGBAAt((x+1)%size, y), img.RGBAAt(x, (y+1)%size)
					step := max(apart(here.R, right.R), apart(here.G, right.G), apart(here.R, below.R), apart(here.G, below.G))
					if x == size-1 || y == size-1 {
						seam = max(seam, step)
					} else {
						within = max(within, step)
					}
				}
			}
			if seam > within+1 {
				t.Errorf("%s %d steps by %d at its seam, and by %d elsewhere", name, kind, seam, within)
			}
		}
	}
}

func TestLightGathersInLines(t *testing.T) {
	const size = 128
	for kind := range Waters {
		img := Light(kind, size)
		bright, dark := 0, 0
		for i := 0; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 190 {
				bright++
			}
			if img.Pix[i] < 127 {
				dark++
			}
		}
		if part := float64(bright) / (size * size); part < 0.02 || part > 0.25 {
			t.Errorf("light %d is bright on %.0f %% of the water, want lines", kind, 100*part)
		}
		if dark < size*size/3 {
			t.Errorf("light %d takes no light from between its lines", kind)
		}
	}
}

func TestEachStepOfTheSettingsShows(t *testing.T) {
	if still := SeaOf(0, 0); still != (Sea{}) {
		t.Errorf("at 0 the glass still does %+v", still)
	}
	if low, high := SeaOf(-5, -5), SeaOf(500, 500); low != SeaOf(0, 0) || high != SeaOf(100, 100) {
		t.Errorf("a value outside of the settings has %+v and %+v", low, high)
	}
	for v := 10.0; v < 100; v += 10 {
		here, next := SeaOf(v, v), SeaOf(v+10, v+10)
		if next.Blur < 1.2*here.Blur {
			t.Errorf("from %v to %v the blur goes from %.0f to %.0f points: nobody sees it", v, v+10, here.Blur, next.Blur)
		}
		if next.Bend-here.Bend < 10 || next.Light-here.Light < 0.09 {
			t.Errorf("from %v to %v the water goes from %+v to %+v: nobody sees it", v, v+10, here, next)
		}
	}
}

func apart(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }
