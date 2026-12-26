package main

import (
	"context"
	"errors"
	"localdepo/v3/internal/auth"
	"localdepo/v3/internal/discovery"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "/data"
	}
	uploadsDir := filepath.Join(dataDir, "uploads")
	if err := os.MkdirAll(uploadsDir, 0750); err != nil {
		return err
	}
	uploads, err := os.OpenRoot(uploadsDir)
	if err != nil {
		return err
	}
	defer uploads.Close()

	store := &Store{file: filepath.Join(dataDir, "config.json")}
	if _, err := store.Read(); err != nil {
		return err
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	if value, err := strconv.ParseUint(port, 10, 16); err != nil || value == 0 {
		return errors.New("PORT must be between 1 and 65535")
	}
	app := &App{
		assets: browserAssets(),
		store:  store, uploads: uploads, discovery: discovery.New(os.Getenv("SCAN_CIDR")),
		auth: auth.New(os.Getenv("ADMIN_PASSWORD"), os.Getenv("SESSION_SECRET"), os.Getenv("COOKIE_SECURE") == "true"),
	}
	server := &http.Server{
		Addr: net.JoinHostPort(os.Getenv("BIND_ADDR"), port), Handler: app.Handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 55 * time.Second, IdleTimeout: 60 * time.Second,
		MaxHeaderBytes: 32 << 10,
	}
	if app.auth.Mode() == auth.Invalid {
		log.Print("Admin configuration is invalid. Dashboard writes are disabled.")
	}
	contextDone, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() {
		log.Printf("LocalDepo listening on %s", server.Addr)
		done <- server.ListenAndServe()
	}()
	select {
	case err := <-done:
		return err
	case <-contextDone.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	}
}
