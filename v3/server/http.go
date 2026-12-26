package main

import (
	"encoding/json"
	"errors"
	"io"
	"localdepo/v3/internal/auth"
	"localdepo/v3/internal/discovery"
	"log"
	"mime"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
)

type App struct {
	assets    http.Handler
	store     *Store
	auth      *auth.Auth
	discovery *discovery.Discovery
	uploads   *os.Root
	scanning  atomic.Bool
}

type problem struct {
	status  int
	message string
}

func (p problem) Error() string { return p.message }

func (app *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/dashboard", app.dashboard)
	mux.HandleFunc("GET /api/auth", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, app.auth.Access(r))
	})
	mux.HandleFunc("POST /api/auth", app.login)
	mux.HandleFunc("DELETE /api/auth", func(w http.ResponseWriter, r *http.Request) {
		app.auth.SetCookie(w, r, "")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/services", app.admin(app.saveService))
	mux.HandleFunc("PUT /api/services/{id}", app.admin(app.saveService))
	mux.HandleFunc("DELETE /api/services/{id}", app.admin(app.deleteService))
	mux.HandleFunc("POST /api/layout", app.admin(app.arrange))
	mux.HandleFunc("PUT /api/layout", app.admin(app.saveGrid))
	mux.HandleFunc("PUT /api/preferences", app.admin(app.preferences))
	mux.HandleFunc("PUT /api/background", app.admin(app.background))
	mux.HandleFunc("POST /api/scan", app.admin(app.scan))
	mux.HandleFunc("POST /api/upload", app.admin(app.upload))
	mux.HandleFunc("GET /uploads/{name}", app.image)
	mux.Handle("GET /", app.assets)

	protect := http.NewCrossOriginProtection()
	protect.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, problem{http.StatusForbidden, "Use the LocalDepo dashboard to make changes"})
	}))
	handler := protect.Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data: http: https:; script-src 'self'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		handler.ServeHTTP(w, r)
	})
}

func (app *App) dashboard(w http.ResponseWriter, r *http.Request) {
	cfg, err := app.store.Read()
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("ETag", revision(cfg))
	writeJSON(w, http.StatusOK, struct {
		Config Config      `json:"config"`
		Access auth.Access `json:"access"`
	}{cfg, app.auth.Access(r)})
}

func (app *App) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
	}
	if app.auth.Mode() == auth.Protected && !readJSON(w, r, &input) {
		return
	}
	status, cookie := app.auth.Login(input.Password)
	if status == http.StatusTooManyRequests {
		writeError(w, problem{status, "Too many attempts. Try again later."})
		return
	}
	if status != http.StatusOK {
		writeError(w, problem{status, "Password rejected"})
		return
	}
	if cookie != "" {
		app.auth.SetCookie(w, r, cookie)
	}
	writeJSON(w, http.StatusOK, auth.Access{Mode: app.auth.Mode(), Authed: true})
}

func (app *App) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access := app.auth.Access(r)
		if !access.Authed {
			message := "Unlock editing to make changes"
			if access.Mode == auth.Invalid {
				message = "The server’s admin configuration needs attention"
			}
			writeError(w, problem{http.StatusUnauthorized, message})
			return
		}
		next(w, r)
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, out any) bool {
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if contentType != "application/json" {
		writeError(w, problem{http.StatusUnsupportedMediaType, "Expected application/json"})
		return false
	}
	body := http.MaxBytesReader(w, r.Body, 1<<20)
	defer body.Close()
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, problem{http.StatusRequestEntityTooLarge, "Request is too large"})
			return false
		}
		writeError(w, problem{http.StatusBadRequest, "Invalid JSON request"})
		return false
	}
	if decoder.Decode(new(any)) != io.EOF {
		writeError(w, problem{http.StatusBadRequest, "Expected one JSON document"})
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, err error) {
	var issue problem
	if !errors.As(err, &issue) {
		log.Print(err)
		issue = problem{http.StatusInternalServerError, "The server could not complete the request"}
	}
	writeJSON(w, issue.status, map[string]string{"error": issue.message})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("write response: %v", err)
	}
}
