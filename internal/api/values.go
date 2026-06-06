package api

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"github.com/xiaocaoooo/pjsk-sticker-api/internal/sticker"
)

const (
	maxFontSize    = 256
	maxStrokeWidth = 64
)

func parseOptional(raw rawRequest, req *sticker.Request) error {
	if raw.Position != nil {
		p, err := pointValue(raw.Position)
		if err != nil {
			return badRequest("position must be two integers formatted as x,y or [x,y]")
		}
		req.Position = p
	}
	if raw.FontSize != nil {
		v, err := floatValue(raw.FontSize, req.FontSize)
		if err != nil {
			return badRequest("font_size must be a number")
		}
		if !isFinite(v) || v <= 0 || v > maxFontSize {
			return badRequest("font_size must be greater than 0 and no more than 256")
		}
		req.FontSize = v
	}
	if raw.StrokeColor != nil {
		c, err := colorValue(raw.StrokeColor)
		if err != nil {
			return badRequest("stroke_color must be rgb, rgba, or hex with values from 0 to 255")
		}
		req.StrokeColor = c
	}
	if raw.StrokeWidth != nil {
		v, err := floatValue(raw.StrokeWidth, req.StrokeWidth)
		if err != nil {
			return badRequest("stroke_width must be a number")
		}
		if !isFinite(v) || v < 0 || v > maxStrokeWidth {
			return badRequest("stroke_width must be at least 0 and no more than 64")
		}
		req.StrokeWidth = v
	}
	if raw.RotationAngle != nil {
		v, err := floatValue(raw.RotationAngle, req.RotationAngle)
		if err != nil {
			return badRequest("rotation_angle must be a number")
		}
		req.RotationAngle = v
	}
	return nil
}

func first(v map[string][]string, key string) string {
	if len(v[key]) == 0 {
		return ""
	}
	return v[key][0]
}

func values(v map[string][]string, key string) any {
	if len(v[key]) == 0 {
		return nil
	}
	if len(v[key]) == 1 {
		return v[key][0]
	}
	return v[key]
}

func intValue(x any, def int) (int, error) {
	if x == nil || x == "" {
		return def, nil
	}
	switch v := x.(type) {
	case json.Number:
		return parseIntegerString(v.String())
	case float64:
		if !isFinite(v) || math.Trunc(v) != v {
			return 0, strconv.ErrSyntax
		}
		return int(v), nil
	case int:
		return v, nil
	case string:
		return parseIntegerString(strings.TrimSpace(v))
	default:
		return 0, strconv.ErrSyntax
	}
}

func parseIntegerString(s string) (int, error) {
	if strings.ContainsAny(s, ".eE") {
		return 0, strconv.ErrSyntax
	}
	return strconv.Atoi(s)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
