package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"krakit-backend/internal/platform/database/migrations"
	"krakit-backend/internal/platform/config"

	"github.com/golang-migrate/migrate/v4"
	pgx5 "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"
)

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	if cmd == "create" {
		if err := createMigration(args); err != nil {
			log.Fatal(err)
		}
		return
	}

	cfg := config.Load()
	m, cleanup, err := newMigrator(cfg.DBURL)
	if err != nil {
		log.Fatalf("failed to initialize migrator: %v", err)
	}
	defer cleanup()

	switch cmd {
	case "up":
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("migrate up failed: %v", err)
		}
		fmt.Println("Migrations applied successfully.")

	case "down":
		if err := runDown(m, args); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("migrate down failed: %v", err)
		}
		fmt.Println("Rollback completed successfully.")

	case "version":
		version, dirty, err := m.Version()
		if errors.Is(err, migrate.ErrNilVersion) {
			fmt.Println("No migrations applied yet.")
			return
		}
		if err != nil {
			log.Fatalf("failed to get version: %v", err)
		}
		fmt.Printf("Version: %d (dirty: %t)\n", version, dirty)

	case "force":
		if len(args) < 1 {
			log.Fatal("usage: migrate force <version>")
		}
		version, err := strconv.Atoi(args[0])
		if err != nil {
			log.Fatalf("invalid version %q: %v", args[0], err)
		}
		if err := m.Force(version); err != nil {
			log.Fatalf("force version failed: %v", err)
		}
		fmt.Printf("Forced migration version to %d.\n", version)

	default:
		printUsage()
		os.Exit(1)
	}
}

func newMigrator(dbURL string) (*migrate.Migrate, func(), error) {
	sourceDriver, err := iofs.New(migrations.Files, ".")
	if err != nil {
		return nil, nil, fmt.Errorf("create iofs source: %w", err)
	}

	sqlDB, err := sql.Open("pgx", dbURL)
	if err != nil {
		_ = sourceDriver.Close()
		return nil, nil, fmt.Errorf("open database: %w", err)
	}

	dbDriver, err := pgx5.WithInstance(sqlDB, &pgx5.Config{})
	if err != nil {
		_ = sqlDB.Close()
		_ = sourceDriver.Close()
		return nil, nil, fmt.Errorf("create pgx5 driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", sourceDriver, "pgx5", dbDriver)
	if err != nil {
		_ = dbDriver.Close()
		_ = sourceDriver.Close()
		return nil, nil, fmt.Errorf("create migrator: %w", err)
	}

	cleanup := func() {
		_, _ = m.Close()
	}

	return m, cleanup, nil
}

func runDown(m *migrate.Migrate, args []string) error {
	if len(args) == 0 {
		// Safer default: roll back 1 migration step.
		return m.Steps(-1)
	}
	if args[0] == "all" {
		return m.Down()
	}

	steps, err := strconv.Atoi(args[0])
	if err != nil || steps <= 0 {
		return fmt.Errorf("invalid steps %q: provide a positive integer or 'all'", args[0])
	}
	return m.Steps(-steps)
}

func createMigration(args []string) error {
	if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
		return errors.New("usage: migrate create <migration_name>")
	}

	rawName := strings.ToLower(strings.TrimSpace(strings.Join(args, "_")))
	slug := strings.Trim(nonAlnum.ReplaceAllString(rawName, "_"), "_")
	if slug == "" {
		return errors.New("migration name must contain alphanumeric characters")
	}

	timestamp := time.Now().UTC().Format("20060102150405")
	dir := filepath.Join("internal", "platform", "database", "migrations")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	upFile := filepath.Join(dir, fmt.Sprintf("%s_%s.up.sql", timestamp, slug))
	downFile := filepath.Join(dir, fmt.Sprintf("%s_%s.down.sql", timestamp, slug))

	if err := os.WriteFile(upFile, []byte("-- Write your UP migration SQL here\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(downFile, []byte("-- Write your DOWN migration SQL here\n"), 0o644); err != nil {
		return err
	}

	fmt.Printf("Created migration files:\n  %s\n  %s\n", upFile, downFile)
	return nil
}

func printUsage() {
	fmt.Println("Usage: go run ./cmd/migrate <command> [args]")
	fmt.Println("Commands:")
	fmt.Println("  up                Apply all pending migrations")
	fmt.Println("  down [n|all]      Roll back n migrations (default: 1) or all")
	fmt.Println("  version           Show current migration version")
	fmt.Println("  force <version>   Force set migration version (clears dirty state)")
	fmt.Println("  create <name>     Create a new pair of .up.sql and .down.sql files")
}
