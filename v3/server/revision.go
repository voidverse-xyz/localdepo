package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

// Content-based revisions also detect changes after a server restart.
func revision(cfg Config) string {
	sum := sha256.New()
	json.NewEncoder(sum).Encode(cfg)
	return `"` + hex.EncodeToString(sum.Sum(nil)) + `"`
}

func (app *App) update(w http.ResponseWriter, r *http.Request, change func(*Config) error) {
	expected := r.Header.Get("If-Match")
	saved, err := app.store.Update(func(cfg *Config) error {
		if expected != "" && expected != revision(*cfg) {
			return problem{http.StatusPreconditionFailed, "The dashboard changed on another device. Review the latest changes and try again."}
		}
		return change(cfg)
	})
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("ETag", revision(saved))
	writeJSON(w, http.StatusOK, saved)
}
