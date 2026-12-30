package main

import (
	"context"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"pressdesk/internal/admin"
	"pressdesk/internal/database"
	"pressdesk/internal/httpapi"
	"pressdesk/internal/layouts"
	"pressdesk/internal/media"
	"strconv"
	"syscall"
	"time"
)

func main() {
	var level slog.Level
	if s := os.Getenv("PRESSDESK_LOG_LEVEL"); s != "" && level.UnmarshalText([]byte(s)) != nil {
		slog.Error("invalid log level")
		os.Exit(1)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
	if !run() {
		os.Exit(1)
	}
}
func run() bool {
	addr := os.Getenv("PRESSDESK_HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 30*time.Second)
	db, err := database.Open(startup, os.Getenv("PRESSDESK_DATABASE_URL"))
	cancel()
	if err != nil {
		slog.Error("database startup failed, check PRESSDESK_DATABASE_URL and migration privileges")
		return false
	}
	defer db.Close()
	dataDir := os.Getenv("PRESSDESK_DATA_DIR")
	if dataDir == "" {
		configDir, e := os.UserConfigDir()
		if e != nil {
			slog.Error("cannot resolve data directory")
			return false
		}
		dataDir = filepath.Join(configDir, "PressDesk", "data")
	}
	if !filepath.IsAbs(dataDir) {
		slog.Error("PRESSDESK_DATA_DIR must be absolute")
		return false
	}
	uploadLimit := media.MaxBytes
	if value := os.Getenv("PRESSDESK_MAX_UPLOAD_BYTES"); value != "" {
		n, e := strconv.ParseInt(value, 10, 64)
		if e != nil || n < 1 || n > media.MaxBytes {
			slog.Error("PRESSDESK_MAX_UPLOAD_BYTES must be between 1 and 20971520")
			return false
		}
		uploadLimit = n
	}
	var handler http.Handler = httpapi.Router(func(c context.Context) error { return database.Ready(c, db) }, httpapi.API{Service: admin.Service{DB: db, SetupToken: os.Getenv("PRESSDESK_SETUP_TOKEN")}, Secure: os.Getenv("PRESSDESK_ENV") != "development", StorageRoot: filepath.Join(dataDir, "files"), UploadLimit: uploadLimit, Renderer: layouts.Chromium{Path: os.Getenv("PRESSDESK_CHROMIUM_PATH")}})
	if dir := os.Getenv("PRESSDESK_WEB_DIR"); dir != "" {
		mux := http.NewServeMux()
		mux.Handle("/api/", handler)
		_ = mime.AddExtensionType(".mjs", "text/javascript")
		mux.Handle("/", http.FileServer(http.Dir(dir)))
		handler = mux
	}
	server := http.Server{Addr: addr, Handler: httpapi.SecurityHeaders(handler), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 2 * time.Minute, WriteTimeout: 2 * time.Minute, IdleTimeout: time.Minute}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	slog.Info("starting API", "addr", addr)
	select {
	case err := <-done:
		slog.Error("server stopped", "error", err)
		return false
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(timeout) == nil
	}
}
