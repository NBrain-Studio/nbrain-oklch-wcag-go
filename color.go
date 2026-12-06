// Package oklch provides zero-dependency Go 1.22+ perceptual color space conversions
// (sRGB <-> Linear RGB <-> OKLab <-> OKLCH) and WCAG 2.1 contrast auditing by NBrain (https://nbra.in).
package oklch

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// SRGB represents normalized [0,1] sRGB channels.
type SRGB struct{ R, G, B float64 }

// OKLab represents perceptual lightness L and chromatic axes a, b.
type OKLab struct{ L, A, B float64 }

// OKLCH represents perceptual Lightness L, Chroma C, and Hue H in degrees [0,360).
type OKLCH struct{ L, C, H float64 }

// HexToSRGB parses a #RRGGBB hex string into normalized [0,1] sRGB channels.
func HexToSRGB(hex string) (SRGB, error) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return SRGB{}, fmt.Errorf("expected 6-digit hex color, got %q", hex)
	}
	r, err1 := strconv.ParseUint(s[0:2], 16, 8)
	g, err2 := strconv.ParseUint(s[2:4], 16, 8)
	b, err3 := strconv.ParseUint(s[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return SRGB{}, fmt.Errorf("invalid hex color %q", hex)
	}
	return SRGB{R: float64(r) / 255.0, G: float64(g) / 255.0, B: float64(b) / 255.0}, nil
}

// ChannelToLinear converts a normalized sRGB channel to linear light intensity.
func ChannelToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// SRGBToOKLab implements Björn Ottosson's exact D65 sRGB -> OKLab transform.
func SRGBToOKLab(c SRGB) OKLab {
	r, g, b := ChannelToLinear(c.R), ChannelToLinear(c.G), ChannelToLinear(c.B)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return OKLab{
		L: 0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		A: 1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		B: 0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

// SRGBToOKLCH converts sRGB directly to cylindrical OKLCH.
func SRGBToOKLCH(c SRGB) OKLCH {
	lab := SRGBToOKLab(c)
	chroma := math.Hypot(lab.A, lab.B)
	hue := math.Atan2(lab.B, lab.A) * 180.0 / math.Pi
	if hue < 0 {
		hue += 360.0
	}
	return OKLCH{L: lab.L, C: chroma, H: hue}
}

// RelativeLuminance returns WCAG 2.1 relative luminance Y in [0,1].
func RelativeLuminance(c SRGB) float64 {
	return 0.2126*ChannelToLinear(c.R) + 0.7152*ChannelToLinear(c.G) + 0.0722*ChannelToLinear(c.B)
}

// WCAGContrastRatio computes the WCAG 2.1 contrast ratio in [1,21].
func WCAGContrastRatio(a, b SRGB) float64 {
	l1, l2 := RelativeLuminance(a), RelativeLuminance(b)
	if l2 > l1 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}
