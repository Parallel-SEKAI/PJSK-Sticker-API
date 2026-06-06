package sticker

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/xiaocaoooo/pjsk-sticker-api/internal/assets"
)

type Character struct {
	ID           string
	DisplayName  string
	Team         string
	DefaultColor string
	Aliases      []string
	MaxStickers  int
}

type Resolver struct{ store *assets.Store }

var defaultStore *assets.Store

func init() {
	rand.Seed(time.Now().UnixNano())
	store, err := assets.Load("assets")
	if err == nil {
		defaultStore = store
	}
}

func NewResolver(store *assets.Store) *Resolver { return &Resolver{store: store} }

func SetDefaultStore(store *assets.Store) { defaultStore = store }

func ResolveCharacter(input string, index int) (Character, int, error) {
	return NewResolver(getDefaultStore()).ResolveCharacter(input, index)
}

func getDefaultStore() *assets.Store {
	if defaultStore != nil {
		return defaultStore
	}
	for _, dir := range []string{"assets", "../assets", "../../assets"} {
		store, err := assets.Load(dir)
		if err == nil {
			defaultStore = store
			break
		}
	}
	return defaultStore
}

func (r *Resolver) ResolveCharacter(input string, index int) (Character, int, error) {
	store := r.store
	if store == nil {
		return Character{}, 0, errors.New("assets store is not loaded")
	}
	name := normalize(input)
	team := ""
	if strings.Contains(name, ":") {
		parts := strings.SplitN(name, ":", 2)
		if resolved := resolveTeam(store, parts[0]); resolved != "" {
			team = resolved
			name = strings.TrimSpace(parts[1])
		}
	}
	if t := resolveTeam(store, name); t != "" && team == "" {
		return r.randomCharacter(t, index)
	}
	id := store.Aliases[name]
	if id == "" {
		id = name
	}
	meta, ok := store.Characters[id]
	if !ok || (team != "" && meta.Team != team) {
		return Character{}, 0, errors.New("unknown character")
	}
	idx, err := validateIndex(store, id, index)
	if err != nil {
		return Character{}, 0, err
	}
	return fromAssetCharacter(meta), idx, nil
}

func (r *Resolver) randomCharacter(team string, index int) (Character, int, error) {
	store := r.store
	meta, ok := store.Teams[team]
	if !ok || len(meta.Members) == 0 {
		return Character{}, 0, errors.New("unknown team")
	}
	id := meta.Members[rand.Intn(len(meta.Members))]
	idx, err := validateIndex(store, id, index)
	if err != nil {
		return Character{}, 0, err
	}
	return fromAssetCharacter(store.Characters[id]), idx, nil
}

func validateIndex(store *assets.Store, id string, index int) (int, error) {
	max := store.MaxStickers[id]
	if max <= 0 {
		return 0, fmt.Errorf("no sticker count for character %q", id)
	}
	if index <= 0 {
		index = rand.Intn(max) + 1
	}
	if index > max {
		return 0, fmt.Errorf("sticker index %d out of range for %s (1..%d)", index, id, max)
	}
	if store.Stickers[id] != nil && store.Stickers[id][index] == nil {
		return 0, fmt.Errorf("sticker asset not found for %s index %d", id, index)
	}
	return index, nil
}

func resolveTeam(store *assets.Store, s string) string {
	if store == nil {
		return ""
	}
	return store.TeamAliases[normalize(s)]
}

func fromAssetCharacter(c assets.Character) Character {
	return Character{
		ID:           c.ID,
		DisplayName:  c.DisplayName,
		Team:         c.Team,
		DefaultColor: c.DefaultColor,
		Aliases:      c.Aliases,
		MaxStickers:  c.MaxStickers,
	}
}
