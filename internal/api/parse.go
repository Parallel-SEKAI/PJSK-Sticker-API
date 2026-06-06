package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/xiaocaoooo/pjsk-sticker-api/internal/sticker"
)

type rawRequest struct {
	Character     string `json:"character"`
	Index         any    `json:"index"`
	Text          string `json:"text"`
	Color         any    `json:"color"`
	Position      any    `json:"position"`
	FontSize      any    `json:"font_size"`
	StrokeColor   any    `json:"stroke_color"`
	StrokeWidth   any    `json:"stroke_width"`
	RotationAngle any    `json:"rotation_angle"`
}

func ParseRequest(r *http.Request) (sticker.Request, error) {
	if r.Method == http.MethodGet {
		return parseValues(r.URL.Query())
	}
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.Contains(ct, "application/json") {
		var raw rawRequest
		dec := json.NewDecoder(r.Body)
		dec.UseNumber()
		if err := dec.Decode(&raw); err != nil {
			return sticker.Request{}, badRequest("invalid json body")
		}
		return normalizeRaw(raw)
	}
	if err := r.ParseForm(); err != nil {
		return sticker.Request{}, badRequest("invalid form body")
	}
	return parseValues(r.PostForm)
}

func parseValues(v map[string][]string) (sticker.Request, error) {
	raw := rawRequest{Character: first(v, "character"), Index: first(v, "index"), Text: first(v, "text")}
	raw.Color = values(v, "color")
	raw.Position = values(v, "position")
	raw.FontSize = first(v, "font_size")
	raw.StrokeColor = values(v, "stroke_color")
	raw.StrokeWidth = first(v, "stroke_width")
	raw.RotationAngle = first(v, "rotation_angle")
	return normalizeRaw(raw)
}

func normalizeRaw(raw rawRequest) (sticker.Request, error) {
	req := sticker.DefaultRequest()
	req.Character = strings.TrimSpace(raw.Character)
	req.Text = raw.Text
	if req.Character == "" {
		return req, badRequest("character is required")
	}
	idx, err := intValue(raw.Index, 0)
	if err != nil {
		return req, badRequest("index must be an integer")
	}
	req.Index = idx
	if raw.Color != nil {
		c, err := colorValue(raw.Color)
		if err != nil {
			return req, badRequest("color must be rgb, rgba, or hex with values from 0 to 255")
		}
		req.Color = c
	}
	if err := parseOptional(raw, &req); err != nil {
		return req, err
	}
	if _, _, err := sticker.ResolveCharacter(req.Character, req.Index); err != nil && !strings.Contains(err.Error(), "assets store is not loaded") {
		return req, notFound(err.Error())
	}

	return req, nil
}
