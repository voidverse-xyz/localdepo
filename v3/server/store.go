package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// These names match the 0.1.1 config.json format.
type Service struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	Icon         string `json:"icon,omitempty"`
	Source       string `json:"source"`
	DefinitionID string `json:"definitionId,omitempty"`
	Enabled      bool   `json:"enabled"`
	BG           string `json:"bg,omitempty"`
	FG           string `json:"fg,omitempty"`
	BGOpacity    *int   `json:"bgOpacity,omitempty"`
}

type Tile struct {
	ID string  `json:"i"`
	X  float64 `json:"x"`
	Y  float64 `json:"y"`
	W  float64 `json:"w"`
	H  float64 `json:"h"`
}

type Background struct {
	Color struct {
		Enabled bool   `json:"enabled"`
		Value   string `json:"value"`
	} `json:"color"`
	Image struct {
		Enabled bool    `json:"enabled"`
		Path    string  `json:"path"`
		Fit     string  `json:"fit"`
		Blur    float64 `json:"blur"`
	} `json:"image"`
	Effect struct {
		Enabled bool               `json:"enabled"`
		Type    string             `json:"type"`
		Options map[string]float64 `json:"options"`
	} `json:"effect"`
	Overlay struct {
		Enabled bool    `json:"enabled"`
		Dim     float64 `json:"dim"`
		Blur    float64 `json:"blur"`
	} `json:"overlay"`
}

type Config struct {
	Version   int       `json:"version"`
	Services  []Service `json:"services"`
	Dismissed []string  `json:"dismissed"`
	View      struct {
		Mode string `json:"mode"`
	} `json:"view"`
	Layout struct {
		Grid []Tile `json:"grid"`
	} `json:"layout"`
	UI struct {
		Theme string `json:"theme"`
	} `json:"ui"`
	Background Background `json:"background"`
}

func defaultConfig() Config {
	cfg := Config{Version: 1, Services: []Service{}, Dismissed: []string{}}
	cfg.Layout.Grid = []Tile{}
	cfg.View.Mode = "grid"
	cfg.UI.Theme = "system"
	cfg.Background.Color.Enabled = false
	cfg.Background.Color.Value = "#f3f6fa"
	cfg.Background.Image.Fit = "cover"
	cfg.Background.Effect.Enabled = false
	cfg.Background.Effect.Type = "starfield"
	cfg.Background.Effect.Options = map[string]float64{}
	cfg.Background.Overlay.Enabled = false
	cfg.Background.Overlay.Dim = 0.35
	return cfg
}

type Store struct {
	file string
	mu   sync.RWMutex
}

func (store *Store) Read() (Config, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.load()
}

// Update serializes read-modify-write operations. A rejected edit leaves the
// previous document intact, and readers see only complete JSON files.
func (store *Store) Update(change func(*Config) error) (Config, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	cfg, err := store.load()
	if err == nil {
		err = change(&cfg)
	}
	if err == nil {
		err = store.save(cfg)
	}
	return cfg, err
}

func (store *Store) load() (Config, error) {
	cfg := defaultConfig()
	data, err := os.ReadFile(store.file)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return cfg, errors.New("config.json must contain a dashboard object")
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("read config.json: %w", err)
	}
	if cfg.Version != 1 {
		return cfg, fmt.Errorf("unsupported dashboard data version %d", cfg.Version)
	}
	if cfg.Services == nil {
		cfg.Services = []Service{}
	}
	if cfg.Dismissed == nil {
		cfg.Dismissed = []string{}
	}
	if cfg.Layout.Grid == nil {
		cfg.Layout.Grid = []Tile{}
	}
	if cfg.Background.Effect.Options == nil {
		cfg.Background.Effect.Options = map[string]float64{}
	}
	return cfg, nil
}

func (store *Store) save(cfg Config) error {
	file, err := os.CreateTemp(filepath.Dir(store.file), ".dashboard-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(cfg); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), store.file)
}
