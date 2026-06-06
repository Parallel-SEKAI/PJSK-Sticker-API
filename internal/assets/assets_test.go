package assets

import (
	"path/filepath"
	"testing"
)

func TestLoadRealAssetsFindsMetadataStickersAndFonts(t *testing.T) {
	store, err := Load(filepath.Join("..", "..", "assets"))
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if store.Dir == "" {
		t.Fatal("Store.Dir is empty")
	}
	if got := store.Fonts["ShangShouFangTangTi"]; got == "" {
		t.Fatal("ShangShouFangTangTi font was not loaded")
	}
	if got := store.Fonts["YurukaStd"]; got == "" {
		t.Fatal("YurukaStd font was not loaded")
	}
	if len(store.Characters) != 26 {
		t.Fatalf("characters = %d, want 26", len(store.Characters))
	}

	for id, ch := range store.Characters {
		if ch.DisplayName == "" || ch.Team == "" || ch.DefaultColor == "" || ch.MaxStickers <= 0 {
			t.Fatalf("character %s incomplete: %+v", id, ch)
		}
		if store.Stickers[id] == nil {
			t.Fatalf("%s stickers were not loaded", id)
		}
		for i := 1; i <= ch.MaxStickers; i++ {
			img := store.Stickers[id][i]
			if img == nil {
				t.Fatalf("%s index=%d sticker was not loaded", id, i)
			}
			bounds := img.Bounds()
			if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
				t.Fatalf("%s index=%d sticker size = %dx%d, want non-zero", id, i, bounds.Dx(), bounds.Dy())
			}
		}
	}
}

func TestLoadRealAssetsTeamAliases(t *testing.T) {
	store, err := Load(filepath.Join("..", "..", "assets"))
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	cases := map[string]string{
		"vs": "vs", "Virtual Singer": "vs", "バーチャル・シンガー": "vs",
		"ln": "ln", "Leo/need": "ln", "レオニ": "ln",
		"mmj": "mmj", "MORE MORE JUMP!": "mmj", "モモジャン": "mmj",
		"vbs": "vbs", "Vivid BAD SQUAD": "vbs", "ビビバス": "vbs",
		"ws": "ws", "ワンダショ": "ws", "ワンダーランズ×ショウタイム": "ws",
		"25": "25", "Nightcord at 25:00": "25", "ニーゴ": "25",
	}
	for alias, want := range cases {
		if got := store.TeamAliases[normalize(alias)]; got != want {
			t.Fatalf("TeamAliases[%q] = %q, want %q", alias, got, want)
		}
	}
}
