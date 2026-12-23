// Jhon | 2026-12-22 22:24 WITA | TAMBAH: Entrypoint service Go; shutdown terkontrol dan tanpa cetak rahasia.
package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"rsbm.local/smart-api/internal/service"
	"syscall"
	"time"
)

func main() {
	file := flag.String("config", "config/local.json", "File konfigurasi nonrahasia")
	// Jhon | 2026-12-23 08:38 WITA | TAMBAH: Baca .env sebelum konfigurasi serta koneksi database.
	envFile := flag.String("env", ".env", "File ENV (default .env pada working directory)")
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := service.LoadEnv(*envFile, *envFile != ".env"); err != nil {
		logger.Error("startup gagal", "reason", err.Error())
		os.Exit(1)
	}
	cfg, err := service.ConfigFile(*file)
	if err != nil {
		logger.Error("startup gagal", "reason", err.Error())
		os.Exit(1)
	}
	var repo service.Repository = service.Demo{}
	if cfg.Mode == "postgres" {
		// Jhon | 2026-12-23 08:38 WITA | UBAH: Resolusi koneksi database dari environment yang sudah dimuat.
		dsn, e := service.DatabaseURL(cfg.DatabaseEnv, os.Getenv)
		if e != nil {
			logger.Error("konfigurasi database belum lengkap")
			os.Exit(1)
		}
		db, e := service.OpenPostgres(dsn)
		if e != nil {
			logger.Error("konfigurasi database gagal")
			os.Exit(1)
		}
		defer db.Close()
		repo = db
	}
	server := &http.Server{Addr: cfg.Listen, Handler: service.NewServer(cfg, repo, logger), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()
	logger.Info("API mulai", "listen", cfg.Listen, "mode", cfg.Mode)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("listener gagal")
		os.Exit(1)
	}
}
