package sticker

import (
	"strings"
	"unicode"
)

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func FontForText(text string) string {
	for _, r := range text {
		if unicode.In(r, unicode.Hiragana, unicode.Katakana) {
			return "YurukaStd"
		}
	}
	return "ShangShouFangTangTi"
}
