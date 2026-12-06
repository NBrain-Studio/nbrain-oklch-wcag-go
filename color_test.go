package oklch

import (
	"math"
	"testing"
)

func TestOKLCHAndWCAG(t *testing.T) {
	white, _ := HexToSRGB("#FFFFFF")
	black, _ := HexToSRGB("#000000")
	cr := WCAGContrastRatio(white, black)
	if math.Abs(cr-21.0) > 1e-6 {
		t.Fatalf("expected 21.0 contrast, got %.6f", cr)
	}
	lch := SRGBToOKLCH(white)
	if math.Abs(lch.L-1.0) > 1e-4 || lch.C > 1e-4 {
		t.Fatalf("unexpected white OKLCH: %+v", lch)
	}
}
