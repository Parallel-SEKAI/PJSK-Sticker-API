package sticker

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"

	"github.com/fogleman/gg"
	"github.com/xiaocaoooo/pjsk-sticker-api/internal/assets"
)

type Request struct {
	Character     string
	Index         int
	Text          string
	Color         color.Color
	Position      image.Point
	FontSize      float64
	StrokeColor   color.Color
	StrokeWidth   float64
	RotationAngle float64
}

type Generator struct{ store *assets.Store }

func NewGenerator(store *assets.Store) *Generator {
	SetDefaultStore(store)
	return &Generator{store: store}
}

func DefaultRequest() Request {
	return Request{
		Position: image.Pt(20, 10), FontSize: 50,
		StrokeColor: color.RGBA{255, 255, 255, 255}, StrokeWidth: 4,
		RotationAngle: 15,
	}
}

func (g *Generator) GeneratePNG(req Request) ([]byte, error) {
	store := g.store
	if store == nil {
		return nil, fmt.Errorf("assets store is not loaded")
	}
	ch, idx, err := NewResolver(store).ResolveCharacter(req.Character, req.Index)
	if err != nil {
		return nil, err
	}
	if req.Text == "" {
		req.Text = ch.DisplayName
	}
	if req.Color == nil {
		req.Color = mustHex(ch.DefaultColor)
	}
	base, err := g.baseImage(ch.ID, idx)
	if err != nil {
		return nil, err
	}
	bounds := base.Bounds()
	dc := gg.NewContext(bounds.Dx(), bounds.Dy())
	dc.DrawImage(base, 0, 0)
	fontName := FontForText(req.Text)
	fontPath := store.Fonts[fontName]
	if fontPath == "" {
		return nil, fmt.Errorf("font %q not found", fontName)
	}
	if err := dc.LoadFontFace(fontPath, req.FontSize); err != nil {
		return nil, fmt.Errorf("load font %q: %w", fontName, err)
	}
	x, y := float64(req.Position.X), float64(req.Position.Y)+req.FontSize
	dc.Push()
	dc.RotateAbout(gg.Radians(req.RotationAngle), x, y)
	drawStroke(dc, req.Text, x, y, req.StrokeWidth, req.StrokeColor)
	dc.SetColor(req.Color)
	dc.DrawString(req.Text, x, y)
	dc.Pop()
	var buf bytes.Buffer
	if err := png.Encode(&buf, dc.Image()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (g *Generator) baseImage(character string, index int) (image.Image, error) {
	if g != nil && g.store != nil && g.store.Stickers[character] != nil {
		if img := g.store.Stickers[character][index]; img != nil {
			return img, nil
		}
	}
	return nil, fmt.Errorf("sticker asset not found for %s index %d", character, index)
}
