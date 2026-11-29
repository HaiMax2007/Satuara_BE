// Command app menjalankan API SATUARA.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/config"
	"satuara_be/internal/infra/database"
	"satuara_be/internal/server"
	"satuara_be/pkg/crypto"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	if err := run(); err != nil {
		slog.Error("server berhenti", "err", err)
		os.Exit(1)
	}
}

func run() error {
	// ctx dibatalkan saat SIGTERM (docker stop) / Ctrl+C.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 1. Baca konfigurasi dari environment (error tidak pernah memuat nilai rahasia).
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	// 2. Sambungkan ke database (PostgreSQL), tunggu sampai siap.
	db, err := database.NewPostgres(ctx, cfg)
	if err != nil {
		return err
	}

	// 3. Samakan struktur tabel dengan entity (AutoMigrate), isi fakultas, lalu data demo SIMULASI
	//    (development, atau SEED_DEMO=true).
	if err := database.Migrate(db); err != nil {
		return err
	}
	if err := database.SeedFaculties(db); err != nil {
		return err
	}
	if cfg.ShouldSeedDemo() {
		cipher, err := crypto.NewCipher(cfg.EncryptionKey)
		if err != nil {
			return err
		}
		if err := database.SeedDemo(ctx, db, database.SeedDemoInput{
			Cipher:                cipher,
			EmailHMACKey:          cfg.EmailHMACKey,
			Now:                   time.Now().UTC().Truncate(time.Microsecond),
			WithKnownWitnessToken: cfg.IsDevelopment(),
		}); err != nil {
			return err
		}
	}
	if err := database.SyncCaseSequence(db); err != nil {
		return err
	}

	// 4. Rakit aplikasi: repository → service → handler → route (lihat internal/server).
	app, err := server.New(cfg, db, server.Options{})
	if err != nil {
		return err
	}
	app.RunSessionCleanup(ctx)

	// 5. Jalankan server; berhenti dengan rapi saat ctx dibatalkan.
	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Fiber.Listen(":"+cfg.Port, fiber.ListenConfig{DisableStartupMessage: true})
	}()
	slog.Info("SATUARA API berjalan", "port", cfg.Port, "env", cfg.AppEnv, "versions", cfg.APIVersions)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	slog.Info("mematikan server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := app.Fiber.ShutdownWithContext(shutdownCtx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	return nil
}
