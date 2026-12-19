package migrations_test

import (
	"testing"

	"krakit-backend/internal/platform/database/migrations"

	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func TestEmbeddedMigrationsValid(t *testing.T) {
	driver, err := iofs.New(migrations.Files, ".")
	if err != nil {
		t.Fatalf("failed to load embedded migrations: %v", err)
	}
	defer driver.Close()

	firstVersion, err := driver.First()
	if err != nil {
		t.Fatalf("expected at least one embedded migration, got error: %v", err)
	}
	if firstVersion == 0 {
		t.Fatal("expected non-zero first migration version")
	}
}
