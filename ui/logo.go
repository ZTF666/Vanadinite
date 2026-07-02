package ui

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// RenderLogo decodes the PNG bytes and returns a half-block Unicode art
// rendering that samples `pxWidth × (pxWidth × srcH/srcW)` pixels from the
// source image. The output uses one terminal cell per column of pixels and
// one row per two rows of pixels (▀ = top pixel FG + bottom pixel BG).
//
// A terminal cell is roughly twice as tall as it is wide, and each output
// row already carries two stacked pixels, so a square source image
// displays as pxWidth columns × pxWidth/2 rows — a visually square logo.
//
// Transparency is preserved: fully-transparent pixel pairs render as spaces
// with no background so the logo floats on the surrounding view.
func RenderLogo(pngBytes []byte, pxWidth int) string {
	img, _, err := image.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return ""
	}
	bounds := img.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()
	if srcW == 0 || srcH == 0 || pxWidth < 2 {
		return ""
	}

	aspect := float64(srcH) / float64(srcW)
	pxW := pxWidth
	pxH := int(float64(pxWidth)*aspect + 0.5) // 1:1 pixel sampling from source
	if pxH%2 != 0 {
		pxH++
	}
	rows := pxH / 2

	sample := func(i, j int) logoPixel {
		sx := bounds.Min.X + i*srcW/pxW
		sy := bounds.Min.Y + j*srcH/pxH
		r, g, b, a := img.At(sx, sy).RGBA()
		return logoPixel{r: uint8(r >> 8), g: uint8(g >> 8), b: uint8(b >> 8), a: uint8(a >> 8)}
	}

	var out strings.Builder
	for row := 0; row < rows; row++ {
		for col := 0; col < pxW; col++ {
			out.WriteString(renderPixelPair(sample(col, row*2), sample(col, row*2+1)))
		}
		if row < rows-1 {
			out.WriteByte('\n')
		}
	}
	return out.String()
}

type logoPixel struct{ r, g, b, a uint8 }

func (p logoPixel) hex() lipgloss.Color {
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", p.r, p.g, p.b))
}

// renderPixelPair emits one terminal cell displaying two vertically-stacked
// pixels using the ▀ / ▄ half-block glyphs.
func renderPixelPair(top, bot logoPixel) string {
	tOpaque := top.a >= 128
	bOpaque := bot.a >= 128
	switch {
	case tOpaque && bOpaque:
		return lipgloss.NewStyle().Foreground(top.hex()).Background(bot.hex()).Render("▀")
	case tOpaque:
		return lipgloss.NewStyle().Foreground(top.hex()).Render("▀")
	case bOpaque:
		return lipgloss.NewStyle().Foreground(bot.hex()).Render("▄")
	default:
		return " "
	}
}

// LogoCentered wraps a pre-rendered logo string in a full-width centered block.
func LogoCentered(width int, logo string) string {
	if logo == "" {
		return ""
	}
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(logo)
}
