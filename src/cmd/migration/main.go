package main

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"

	"drunk-order/config"
	appmigrations "drunk-order/database/migrations"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: migration <up|down|version|force|fresh> [args]")
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load: %v", err)
	}

	dbURL := cfg.Database.PgsqlDSN()
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	src, err := iofs.New(appmigrations.FS, ".")
	if err != nil {
		log.Fatalf("iofs: %v", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dbURL)
	if err != nil {
		log.Fatalf("migrate init: %v", err)
	}
	defer func() { _, _ = m.Close() }()

	cmd := os.Args[1]
	switch cmd {
	case "up":
		err = m.Up()
	case "down":
		// по умолчанию одна миграция; можно расширить аргументом
		err = m.Steps(-1)
	case "version":
		v, dirty, verr := m.Version()
		if verr != nil && !errors.Is(verr, migrate.ErrNilVersion) {
			log.Fatalf("version: %v", verr)
		}
		fmt.Printf("version=%d dirty=%v\n", v, dirty)
		return
	case "force":
		if len(os.Args) < 3 {
			log.Fatal("force requires a version number")
		}
		var n int
		if _, e := fmt.Sscanf(os.Args[2], "%d", &n); e != nil {
			log.Fatalf("invalid version: %v", e)
		}
		err = m.Force(n)
	case "fresh":
		if err = m.Drop(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("drop: %v", err)
		}
		_, err = m.Close()
		if err != nil {
			slog.Warn("first migration close error", "err", err)
		}
		m2, err := migrate.NewWithSourceInstance("iofs", src, dbURL)
		if err != nil {
			log.Fatalf("migrate re-init: %v", err)
		}
		defer func() { m2.Close() }()

		if err := m2.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("up: %v", err)
		}
	default:
		log.Fatalf("unknown command: %s", cmd)
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("%s: %v", cmd, err)
	}
	log.Printf("%s: ok", cmd)
}
