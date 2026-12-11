package world

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

//go:embed viewer.html
var viewerHTML string

// Store keeps one JSON file per castle in Dir/castles, and after every change
// rebuilds Dir/world.json (all castles) and Dir/world.html (a page that draws them).
type Store struct {
	Dir string
	mu  sync.Mutex // Terraform creates and deletes resources in parallel
}

type castleFile struct {
	Settings Castle  `json:"settings"`
	Blocks   [][]any `json:"blocks"`
}

func (s *Store) path(name string) string { return filepath.Join(s.Dir, "castles", name+".json") }

// Save writes the castle's file and rebuilds the world files.
func (s *Store) Save(c Castle) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Join(s.Dir, "castles"), 0o755); err != nil {
		return err
	}
	f := castleFile{Settings: c}
	b := c.Blocks()
	for _, p := range Sorted(b) {
		f.Blocks = append(f.Blocks, []any{p.X, p.Y, p.Z, b[p]})
	}
	data, err := json.MarshalIndent(f, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path(c.Name), data, 0o644); err != nil {
		return err
	}
	return s.rebuild()
}

// Load reads a castle's file. found is false when the file does not exist.
func (s *Store) Load(name string) (c Castle, blocks map[Pos]string, found bool, err error) {
	data, err := os.ReadFile(s.path(name))
	if errors.Is(err, os.ErrNotExist) {
		return c, nil, false, nil
	}
	if err != nil {
		return c, nil, false, err
	}
	var f castleFile
	if err := json.Unmarshal(data, &f); err != nil {
		return c, nil, true, fmt.Errorf("castle file %s: %w", s.path(name), err)
	}
	blocks = map[Pos]string{}
	for _, raw := range f.Blocks {
		if len(raw) != 4 {
			return f.Settings, nil, true, fmt.Errorf("castle file %s: a block needs 4 values", s.path(name))
		}
		x, _ := raw[0].(float64)
		y, _ := raw[1].(float64)
		z, _ := raw[2].(float64)
		t, _ := raw[3].(string)
		blocks[Pos{int(x), int(y), int(z)}] = t
	}
	return f.Settings, blocks, true, nil
}

// Delete removes a castle's file and rebuilds the world files.
func (s *Store) Delete(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := os.Remove(s.path(name))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return s.rebuild()
}

// World is what world.json holds.
type World struct {
	Castles []WorldCastle `json:"castles"`
}

// WorldCastle is one castle in world.json.
type WorldCastle struct {
	Name     string  `json:"name"`
	Material string  `json:"material"`
	Blocks   [][]any `json:"blocks"`
}

// Rebuild writes world.json and world.html from the castle files.
func (s *Store) Rebuild() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rebuild()
}

func (s *Store) rebuild() error {
	if err := os.MkdirAll(filepath.Join(s.Dir, "castles"), 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(s.Dir, "castles"))
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".json") {
			names = append(names, strings.TrimSuffix(e.Name(), ".json"))
		}
	}
	sort.Strings(names)
	w := World{Castles: []WorldCastle{}}
	for _, n := range names {
		data, err := os.ReadFile(s.path(n))
		if err != nil {
			return err
		}
		var f castleFile
		if err := json.Unmarshal(data, &f); err != nil {
			continue // a broken file is reported by Read, not here
		}
		w.Castles = append(w.Castles, WorldCastle{Name: n, Material: f.Settings.Material, Blocks: f.Blocks})
	}
	data, err := json.Marshal(w)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "world.json"), data, 0o644); err != nil {
		return err
	}
	// json.Marshal escapes <, > and &, so the data cannot close the script tag.
	page := strings.Replace(viewerHTML, "/*WORLD_JSON*/null", string(data), 1)
	return os.WriteFile(filepath.Join(s.Dir, "world.html"), []byte(page), 0o644)
}

// ReadWorld loads world.json.
func ReadWorld(path string) (World, error) {
	var w World
	data, err := os.ReadFile(path)
	if err != nil {
		return w, err
	}
	err = json.Unmarshal(data, &w)
	return w, err
}
