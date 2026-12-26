package main

import (
	"crypto/rand"
	"fmt"
	"localdepo/v3/internal/discovery"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var hexColor = regexp.MustCompile(`^#[[:xdigit:]]{6}$`)

type ServiceEdit struct {
	Pinned    *bool  `json:"pinned"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	Icon      string `json:"icon"`
	BG        string `json:"bg"`
	FG        string `json:"fg"`
	Enabled   *bool  `json:"enabled"`
	BGOpacity *int   `json:"bgOpacity"`
}

func (app *App) saveService(w http.ResponseWriter, r *http.Request) {
	var input ServiceEdit
	if !readJSON(w, r, &input) {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 120 {
		writeError(w, problem{http.StatusBadRequest, "Enter a service name of up to 120 characters"})
		return
	}
	rawURL := strings.TrimSpace(input.URL)
	if rawURL != "" && !strings.Contains(rawURL, "://") {
		rawURL = "http://" + rawURL
	}
	if !webURL(rawURL) {
		writeError(w, problem{http.StatusBadRequest, "Enter a valid HTTP or HTTPS address"})
		return
	}
	if !validIcon(input.Icon) || !optionalColor(input.BG) || !optionalColor(input.FG) ||
		(input.BGOpacity != nil && (*input.BGOpacity < 0 || *input.BGOpacity > 100)) {
		writeError(w, problem{http.StatusBadRequest, "Check the icon address, colors and opacity"})
		return
	}

	id := r.PathValue("id")
	app.update(w, r, func(cfg *Config) error {
		index := serviceIndex(cfg, id)
		if id != "" && index < 0 {
			return problem{http.StatusNotFound, "Service not found"}
		}
		service := Service{ID: rand.Text(), Source: "manual", Enabled: true}
		if index >= 0 {
			service = cfg.Services[index]
		}
		service.Name, service.URL, service.Icon = input.Name, rawURL, input.Icon
		service.BG, service.FG = input.BG, input.FG
		if input.Enabled != nil {
			service.Enabled = *input.Enabled
		}
		if input.BGOpacity != nil {
			service.BGOpacity = input.BGOpacity
		}
		if index < 0 {
			cfg.Services = append(cfg.Services, service)
		} else {
			cfg.Services[index] = service
		}
		if input.Pinned != nil {
			action := "pin"
			if !*input.Pinned {
				action = "unpin"
			}
			return editLayout(cfg, LayoutEdit{ID: service.ID, Action: action})
		}
		return nil
	})
}

func (app *App) deleteService(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	app.update(w, r, func(cfg *Config) error {
		index := serviceIndex(cfg, id)
		if index < 0 {
			return problem{http.StatusNotFound, "Service not found"}
		}
		if cfg.Services[index].Source == "discovered" && !slices.Contains(cfg.Dismissed, id) {
			cfg.Dismissed = append(cfg.Dismissed, id)
		}
		cfg.Services = slices.Delete(cfg.Services, index, index+1)
		cfg.Layout.Grid = slices.DeleteFunc(cfg.Layout.Grid, func(tile Tile) bool { return tile.ID == id })
		return nil
	})
}

func (app *App) arrange(w http.ResponseWriter, r *http.Request) {
	var input LayoutEdit
	if readJSON(w, r, &input) {
		app.update(w, r, func(cfg *Config) error { return editLayout(cfg, input) })
	}
}

func (app *App) preferences(w http.ResponseWriter, r *http.Request) {
	var input struct {
		View  string `json:"view"`
		Theme string `json:"theme"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if (input.View != "" && !slices.Contains([]string{"grid", "list"}, input.View)) ||
		(input.Theme != "" && !slices.Contains([]string{"dark", "light", "system"}, input.Theme)) {
		writeError(w, problem{http.StatusBadRequest, "Choose a valid view and theme"})
		return
	}
	app.update(w, r, func(cfg *Config) error {
		if input.View != "" {
			cfg.View.Mode = input.View
		}
		if input.Theme != "" {
			cfg.UI.Theme = input.Theme
		}
		return nil
	})
}

func (app *App) background(w http.ResponseWriter, r *http.Request) {
	var input jsonBackground
	if !readJSON(w, r, &input) {
		return
	}
	app.update(w, r, func(cfg *Config) error {
		if input.Theme != "" {
			if !slices.Contains([]string{"dark", "light", "system"}, input.Theme) {
				return problem{http.StatusBadRequest, "Choose a valid theme"}
			}
			cfg.UI.Theme = input.Theme
		}
		updated := cfg.Background
		if err := input.apply(&updated); err != nil {
			return err
		}
		cfg.Background = updated
		return nil
	})
}

// Patches keep legacy fields and effect options when a client only changes one layer.
type jsonBackground struct {
	Theme string `json:"theme"`
	Color *struct {
		Enabled *bool   `json:"enabled"`
		Value   *string `json:"value"`
	} `json:"color"`
	Image *struct {
		Enabled *bool    `json:"enabled"`
		Path    *string  `json:"path"`
		Fit     *string  `json:"fit"`
		Blur    *float64 `json:"blur"`
	} `json:"image"`
	Effect *struct {
		Enabled *bool              `json:"enabled"`
		Type    *string            `json:"type"`
		Options map[string]float64 `json:"options"`
	} `json:"effect"`
	Overlay *struct {
		Enabled *bool    `json:"enabled"`
		Dim     *float64 `json:"dim"`
		Blur    *float64 `json:"blur"`
	} `json:"overlay"`
}

func (patch jsonBackground) apply(bg *Background) error {
	if color := patch.Color; color != nil {
		if color.Value != nil && !hexColor.MatchString(*color.Value) {
			return problem{http.StatusBadRequest, "Choose a valid background color"}
		}
		set(&bg.Color.Enabled, color.Enabled)
		set(&bg.Color.Value, color.Value)
	}
	if image := patch.Image; image != nil {
		if image.Path != nil && *image.Path != "" && !validUploadPath(*image.Path) {
			return problem{http.StatusBadRequest, "Choose an uploaded background image"}
		}
		if image.Fit != nil && !slices.Contains([]string{"cover", "contain", "tile", "center"}, *image.Fit) {
			return problem{http.StatusBadRequest, "Choose a valid image fit"}
		}
		set(&bg.Image.Enabled, image.Enabled)
		set(&bg.Image.Path, image.Path)
		set(&bg.Image.Fit, image.Fit)
		setClamped(&bg.Image.Blur, image.Blur, 40)
	}
	if effect := patch.Effect; effect != nil {
		if effect.Type != nil && !slices.Contains([]string{"none", "starfield", "rain", "snow"}, *effect.Type) {
			return problem{http.StatusBadRequest, "Choose a valid background effect"}
		}
		set(&bg.Effect.Enabled, effect.Enabled)
		set(&bg.Effect.Type, effect.Type)
		for _, name := range []string{"density", "speed", "wind", "trails", "nebula"} {
			if value, ok := effect.Options[name]; ok {
				limit := 3.0
				if name == "nebula" || name == "density" {
					limit = 1
				}
				bg.Effect.Options[name] = min(max(value, 0), limit)
			}
		}
	}
	if overlay := patch.Overlay; overlay != nil {
		set(&bg.Overlay.Enabled, overlay.Enabled)
		setClamped(&bg.Overlay.Dim, overlay.Dim, 1)
		setClamped(&bg.Overlay.Blur, overlay.Blur, 40)
	}
	return nil
}

func (app *App) scan(w http.ResponseWriter, r *http.Request) {
	if !app.scanning.CompareAndSwap(false, true) {
		writeError(w, problem{http.StatusConflict, "Discovery is already running"})
		return
	}
	defer app.scanning.Store(false)
	found, partial, err := app.discovery.Scan(r.Context())
	if err != nil {
		writeError(w, problem{http.StatusBadRequest, err.Error()})
		return
	}
	if r.Context().Err() != nil {
		return
	}
	added := 0
	cfg, err := app.store.Update(func(cfg *Config) error {
		added = mergeDiscovered(cfg, found)
		return nil
	})
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("ETag", revision(cfg))
	writeJSON(w, http.StatusOK, struct {
		Config  Config `json:"config"`
		Added   int    `json:"added"`
		Found   int    `json:"found"`
		Partial bool   `json:"partial"`
	}{cfg, added, len(found), partial})
}

func webURL(value string) bool {
	if len(value) > 2048 || strings.Contains(value, `\`) || strings.ContainsFunc(value, unicode.IsSpace) {
		return false
	}
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Hostname() != "" && parsed.User == nil
}

func optionalColor(value string) bool { return value == "" || hexColor.MatchString(value) }

func validIcon(value string) bool {
	if len(value) > 2048 {
		return false
	}
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") && !strings.Contains(value, "\\") {
		return true
	}
	if value == "" || webURL(value) {
		return true
	}
	for _, format := range []string{"png", "jpeg", "webp", "gif", "avif"} {
		if strings.HasPrefix(value, fmt.Sprintf("data:image/%s;base64,", format)) {
			return true
		}
	}
	return false
}

func set[T any](target *T, value *T) {
	if value != nil {
		*target = *value
	}
}

func setClamped(target, value *float64, limit float64) {
	if value != nil {
		*target = min(max(*value, 0), limit)
	}
}

func mergeDiscovered(cfg *Config, found []discovery.Result) int {
	taken := make(map[string]bool, len(cfg.Dismissed)+len(cfg.Services))
	urls := make(map[string]bool, len(cfg.Services))
	for _, id := range cfg.Dismissed {
		taken[id] = true
	}
	for _, service := range cfg.Services {
		taken[service.ID] = true
		urls[service.URL] = true
	}
	added := 0
	for _, service := range found {
		if taken[service.ID] || urls[service.URL] {
			continue
		}
		cfg.Services = append(cfg.Services, Service{
			ID: service.ID, Name: service.Name, URL: service.URL, Icon: service.Icon,
			Source: "discovered", DefinitionID: service.DefinitionID, Enabled: true,
		})
		taken[service.ID], urls[service.URL] = true, true
		added++
	}
	return added
}
