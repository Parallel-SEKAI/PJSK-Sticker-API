package sticker

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/fogleman/gg"
)

func drawStroke(dc *gg.Context, text string, x, y, width float64, c color.Color) {
	if width <= 0 {
		return
	}
	dc.SetColor(c)
	steps := int(width * 2)
	if steps < 8 {
		steps = 8
	}
	for i := 0; i < steps; i++ {
		a := 2 * math.Pi * float64(i) / float64(steps)
		dc.DrawString(text, x+math.Cos(a)*width, y+math.Sin(a)*width)
	}
}

func mustHex(s string) color.Color {
	c, err := ParseColor(s)
	if err != nil {
		return color.RGBA{0, 0, 0, 255}
	}
	return c
}

func ParseColor(s string) (color.Color, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") {
		s = s[1:]
	}
	if len(s) == 6 {
		v, err := strconv.ParseUint(s, 16, 32)
		if err != nil {
			return nil, err
		}
		return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}, nil
	}
	parts := strings.Split(s, ",")
	if len(parts) == 3 || len(parts) == 4 {
		vals := []uint8{0, 0, 0, 255}
		for i, p := range parts {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || n < 0 || n > 255 {
				return nil, strconv.ErrSyntax
			}
			vals[i] = uint8(n)
		}
		return color.RGBA{vals[0], vals[1], vals[2], vals[3]}, nil
	}
	return nil, strconv.ErrSyntax
}
