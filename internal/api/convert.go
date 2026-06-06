package api

import (
	"encoding/json"
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/xiaocaoooo/pjsk-sticker-api/internal/sticker"
)

func floatValue(x any, def float64) (float64, error) {
	if x == nil || x == "" {
		return def, nil
	}
	switch v := x.(type) {
	case json.Number:
		return strconv.ParseFloat(v.String(), 64)
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(strings.TrimSpace(v), 64)
	default:
		return 0, strconv.ErrSyntax
	}
}

func colorValue(x any) (color.Color, error) {
	parts, ok := listValue(x)
	if ok {
		return sticker.ParseColor(strings.Join(parts, ","))
	}
	return sticker.ParseColor(strings.TrimSpace(toString(x)))
}

func pointValue(x any) (image.Point, error) {
	parts, ok := listValue(x)
	if !ok {
		parts = strings.Split(toString(x), ",")
	}
	if len(parts) != 2 {
		return image.Point{}, strconv.ErrSyntax
	}
	xv, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return image.Point{}, err
	}
	yv, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return image.Point{}, err
	}
	return image.Pt(xv, yv), nil
}

func listValue(x any) ([]string, bool) {
	switch v := x.(type) {
	case []string:
		return v, true
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, toString(item))
		}
		return out, true
	case string:
		if strings.Contains(v, ",") {
			return strings.Split(v, ","), true
		}
	}
	return nil, false
}
