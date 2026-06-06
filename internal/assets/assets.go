package assets

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Character keeps character metadata parsed from assets/characters.json.
type Character struct {
	ID           string
	DisplayName  string
	Team         string
	TeamName     string
	TeamShort    string
	DefaultColor string
	Aliases      []string
	MaxStickers  int
}

// Team keeps team metadata parsed from assets/characters.json.
type Team struct {
	ID        string
	Name      string
	ShortName string
	Aliases   []string
	Members   []string
}

// Store keeps decoded startup assets without exposing filesystem details.
type Store struct {
	Dir          string
	Characters   map[string]Character
	Teams        map[string]Team
	Aliases      map[string]string
	TeamAliases  map[string]string
	Stickers     map[string]map[int]image.Image
	StickerPaths map[string]map[int]string
	MaxStickers  map[string]int
	Fonts        map[string]string
}

type charactersJSON map[string]struct {
	Name       string   `json:"name"`
	ShortName  string   `json:"shortname"`
	Names      []string `json:"names"`
	Characters []struct {
		Name  string   `json:"name"`
		Roma  string   `json:"roma"`
		Names []string `json:"names"`
	} `json:"characters"`
}

// Load scans a conventional assets directory and requires all metadata files to
// be present and valid. Sticker and font lookup later fails explicitly if a
// requested resource is missing.
func Load(dir string) (*Store, error) {
	s := &Store{
		Dir:          dir,
		Characters:   map[string]Character{},
		Teams:        map[string]Team{},
		Aliases:      map[string]string{},
		TeamAliases:  map[string]string{},
		Stickers:     map[string]map[int]image.Image{},
		StickerPaths: map[string]map[int]string{},
		MaxStickers:  map[string]int{},
		Fonts:        map[string]string{},
	}
	if err := loadMetadata(s, dir); err != nil {
		return nil, err
	}
	if err := loadResources(s, dir); err != nil {
		return nil, err
	}
	if len(s.Characters) != 26 {
		return nil, fmt.Errorf("loaded %d characters, want 26", len(s.Characters))
	}
	return s, nil
}

func loadMetadata(s *Store, dir string) error {
	var chars charactersJSON
	if err := readJSON(filepath.Join(dir, "characters.json"), &chars); err != nil {
		return err
	}
	var counts map[string]int
	if err := readJSON(filepath.Join(dir, "character_stickers.json"), &counts); err != nil {
		return err
	}
	var colors map[string][3]uint8
	if err := readJSON(filepath.Join(dir, "character_colors.json"), &colors); err != nil {
		return err
	}

	teamNames := make([]string, 0, len(chars))
	for key := range chars {
		teamNames = append(teamNames, key)
	}
	sort.Strings(teamNames)
	for _, key := range teamNames {
		t := chars[key]
		teamID := canonicalTeamID(t.ShortName)
		team := Team{ID: teamID, Name: t.Name, ShortName: t.ShortName, Aliases: unique(append([]string{t.Name, t.ShortName, key, teamID}, t.Names...))}
		for _, alias := range team.Aliases {
			s.TeamAliases[normalize(alias)] = teamID
		}
		for _, c := range t.Characters {
			id := normalize(c.Roma)
			color, ok := colors[id]
			if !ok {
				return fmt.Errorf("missing color for character %q", id)
			}
			max, ok := counts[id]
			if !ok || max <= 0 {
				return fmt.Errorf("missing sticker count for character %q", id)
			}
			meta := Character{
				ID:           id,
				DisplayName:  c.Name,
				Team:         teamID,
				TeamName:     t.Name,
				TeamShort:    t.ShortName,
				DefaultColor: fmt.Sprintf("#%02X%02X%02X", color[0], color[1], color[2]),
				Aliases:      unique(append([]string{id, c.Name}, c.Names...)),
				MaxStickers:  max,
			}
			s.Characters[id] = meta
			s.MaxStickers[id] = max
			team.Members = append(team.Members, id)
			for _, alias := range meta.Aliases {
				s.Aliases[normalize(alias)] = id
			}
		}
		s.Teams[teamID] = team
	}
	return nil
}

func loadResources(s *Store, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			loadStickerDir(s, entry.Name(), path)
			continue
		}
		registerFont(s, entry.Name(), path)
	}
	return nil
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

func loadStickerDir(s *Store, character, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			loadStickerDir(s, entry.Name(), path)
			continue
		}
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".png") {
			registerFont(s, entry.Name(), path)
			continue
		}
		idx := parseLeadingInt(strings.TrimPrefix(entry.Name(), character))
		if idx <= 0 {
			idx = parseLeadingInt(entry.Name())
		}
		if idx <= 0 {
			continue
		}
		img, err := decodePNG(path)
		if err != nil {
			continue
		}
		if s.Stickers[character] == nil {
			s.Stickers[character] = map[int]image.Image{}
			s.StickerPaths[character] = map[int]string{}
		}
		s.Stickers[character][idx] = img
		s.StickerPaths[character][idx] = path
	}
}

func registerFont(s *Store, name, path string) {
	ext := strings.ToLower(filepath.Ext(name))
	if ext != ".ttf" && ext != ".otf" && ext != ".ttc" {
		return
	}
	base := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	s.Fonts[base] = path
}

func decodePNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func parseLeadingInt(name string) int {
	n := 0
	for _, r := range name {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func canonicalTeamID(short string) string { return normalize(short) }

func normalize(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func unique(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if strings.TrimSpace(v) == "" || seen[normalize(v)] {
			continue
		}
		seen[normalize(v)] = true
		out = append(out, v)
	}
	return out
}
