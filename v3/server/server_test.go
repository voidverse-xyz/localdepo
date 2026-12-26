package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"localdepo/v3/internal/auth"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

const testSecret = "a-test-signing-secret-with-more-than-32-bytes"

func TestWriteRoutesCheckAccess(t *testing.T) {
	for _, auth := range []*auth.Auth{auth.New("secret", testSecret, false), auth.New("secret", "", false)} {
		app := &App{assets: http.NotFoundHandler(), auth: auth}
		handler := app.Handler()
		for _, endpoint := range []struct{ method, path string }{
			{"POST", "services"}, {"PUT", "services/item"}, {"DELETE", "services/item"},
			{"POST", "layout"}, {"PUT", "layout"}, {"PUT", "preferences"}, {"PUT", "background"}, {"POST", "scan"}, {"POST", "upload"},
		} {
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, httptest.NewRequest(endpoint.method, "/api/"+endpoint.path, nil))
			if res.Code != http.StatusUnauthorized {
				t.Fatalf("%s %s returned %d", endpoint.method, endpoint.path, res.Code)
			}
		}
	}
}

func TestCrossOriginWritesAreDeniedInPasswordlessMode(t *testing.T) {
	app := &App{assets: http.NotFoundHandler(), auth: auth.New("", "", false)}
	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "http://dashboard.test/api/scan", nil)
	req.Header.Set("Origin", "http://unrelated.test")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected cross-origin write to be denied, got %d", res.Code)
	}
}

func TestStoragePreservesLegacyLayoutAndSerializesEdits(t *testing.T) {
	store := &Store{file: filepath.Join(t.TempDir(), "config.json")}
	legacy := `{"version":1,"services":[{"id":"original","name":"Original","url":"http://original.test","source":"manual","enabled":true}],"dismissed":["jellyfin-127.0.0.1-8096"],"layout":{"grid":[{"i":"original","x":2,"y":3,"w":5,"h":2}]},"view":{"mode":"grid"},"ui":{"theme":"light"},"background":{"image":{"enabled":true,"path":"/uploads/source.png"},"effect":{"options":{"speed":2.25}}}}`
	if err := os.WriteFile(store.file, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for i := range 20 {
		group.Go(func() {
			if _, err := store.Update(func(cfg *Config) error {
				cfg.Services = append(cfg.Services, Service{ID: fmt.Sprint(i)})
				return nil
			}); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	cfg, err := store.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Services) != 21 || cfg.Layout.Grid[0] != (Tile{"original", 2, 3, 5, 2}) ||
		cfg.View.Mode != "grid" || cfg.UI.Theme != "light" || cfg.Background.Image.Path != "/uploads/source.png" ||
		cfg.Background.Effect.Options["speed"] != 2.25 || len(cfg.Dismissed) != 1 {
		t.Fatalf("legacy data changed or an update was lost: %#v", cfg)
	}
}

func TestEditLayoutUsesTheLatestGrid(t *testing.T) {
	cfg := defaultConfig()
	cfg.Services = []Service{{ID: "a"}, {ID: "b"}}
	for _, id := range []string{"a", "b"} {
		if err := editLayout(&cfg, LayoutEdit{Action: "pin", ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	if err := editLayout(&cfg, LayoutEdit{Action: "earlier", ID: "b"}); err != nil {
		t.Fatal(err)
	}
	if cfg.Layout.Grid[0].ID != "b" || cfg.Layout.Grid[1].ID != "a" {
		t.Fatal("reordering did not swap the adjacent slots")
	}
	if err := editLayout(&cfg, LayoutEdit{Action: "move", ID: "a", X: 0, Y: 0}); err == nil {
		t.Fatal("an occupied position was accepted")
	}
	if err := editLayout(&cfg, LayoutEdit{Action: "move", ID: "a", X: 0, Y: 2}); err != nil {
		t.Fatal(err)
	}
}

func TestPasswordlessServiceWriteReachesRealHandler(t *testing.T) {
	app := &App{assets: http.NotFoundHandler(), auth: auth.New("", "", false), store: &Store{file: filepath.Join(t.TempDir(), "config.json")}}
	handler := app.Handler()
	payload := bytes.NewBufferString(`{"name":"My service","url":"homeserver.local:8096"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/services", payload)
	req.Header.Set("Content-Type", "application/json")
	out := httptest.NewRecorder()
	handler.ServeHTTP(out, req)
	if out.Code != http.StatusOK {
		t.Fatalf("service write returned %d: %s", out.Code, out.Body)
	}
	var cfg Config
	if err := json.NewDecoder(out.Body).Decode(&cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Services) != 1 || cfg.Services[0].URL != "http://homeserver.local:8096" {
		t.Fatalf("unexpected services %#v", cfg.Services)
	}
}

func TestResizeAndDisplacementAreAtomic(t *testing.T) {
	cfg := defaultConfig()
	cfg.Services = []Service{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	cfg.Layout.Grid = []Tile{{"a", 0, 0, 5, 2}, {"b", 5, 0, 5, 2}, {"c", 5, 2, 5, 2}}
	edit := LayoutEdit{Action: "place", ID: "a", X: 0, Y: 0, Width: 6, Height: 2, Rows: map[string]float64{"b": 2}}
	if err := editLayout(&cfg, edit); err == nil {
		t.Fatal("incomplete displacement should fail")
	}
	if cfg.Layout.Grid[0].W != 5 || cfg.Layout.Grid[1].Y != 0 {
		t.Fatal("a failed resize left the dashboard partially changed")
	}
	edit.Rows["c"] = 4
	if err := editLayout(&cfg, edit); err != nil {
		t.Fatal(err)
	}
	if cfg.Layout.Grid[0].W != 6 || cfg.Layout.Grid[1].Y != 2 || cfg.Layout.Grid[2].Y != 4 {
		t.Fatal("the new geometry did not match the resize preview")
	}
}

func TestSaveGridRequiresEveryPinnedTileAndCommitsOnce(t *testing.T) {
	cfg := defaultConfig()
	original := []Tile{{"a", 0, 0, 5, 2}, {"b", 5, 0, 5, 2}}
	cfg.Layout.Grid = slices.Clone(original)
	for _, invalid := range [][]Tile{
		nil,
		{{"a", 0, 0, 4, 3}},
		{{"a", 0, 0, 4, 3}, {"a", 4, 0, 6, 1}},
		{{"a", 0, 0, 4, 3}, {"unknown", 4, 0, 6, 1}},
		{{"a", 0, 0, 4, 3}, {"b", 3, 2, 6, 1}},
		{{"a", 0, 0, 4, 3}, {"b", 9, 0, 2, 1}},
		{{"a", 0, 0, 4, 3}, {"b", 5, 0, 1, 0}},
		{{"a", 0, 0, 4, 3}, {"b", 5.1, 0, 1, 1}},
		{{"a", 8, 2, 1.25, 2}, {"b", 9, 2, 1, 1}},
	} {
		if err := applyGrid(&cfg, invalid); err == nil || !slices.Equal(original, cfg.Layout.Grid) {
			t.Fatalf("invalid layout was accepted or partially applied: %v", invalid)
		}
	}
	updated := []Tile{{"a", 0.25, 2, 6.5, 3}, {"b", 3, 0.25, 5, 1.75}}
	if err := applyGrid(&cfg, updated); err != nil || !slices.Equal(updated, cfg.Layout.Grid) {
		t.Fatalf("expected complete replacement, got %#v: %v", cfg.Layout.Grid, err)
	}
}
