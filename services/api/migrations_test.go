package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestRunMigrationsAppliesVersionedFilesOnce(t *testing.T) {
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for i := 0; i < 2; i++ {
		if err := runMigrations(db); err != nil {
			t.Fatalf("run %d: %v", i+1, err)
		}
	}

	var count int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM schema_migrations",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected 2 recorded migrations, got %d", count)
	}

	for _, table := range []string{"forms", "messages", "invoices", "webhook_events"} {
		var name string
		if err := db.QueryRow(
			"SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", table,
		).Scan(&name); err != nil {
			t.Fatalf("missing table %s: %v", table, err)
		}
	}

	var ownerColumn string
	err = db.QueryRow(`
		SELECT name FROM pragma_table_info('forms') WHERE name = 'owner_id'
	`).Scan(&ownerColumn)
	if err != nil {
		t.Fatalf("missing owner_id column: %v", err)
	}
}

func TestRunMigrationsUpgradesLegacyFormsTable(t *testing.T) {
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec(`
		CREATE TABLE forms (
			id          TEXT PRIMARY KEY,
			name        TEXT NOT NULL,
			domain      TEXT NOT NULL,
			amount_sats INTEGER NOT NULL,
			created_at  DATETIME NOT NULL
		);
		INSERT INTO forms (id, name, domain, amount_sats, created_at)
		VALUES ('demo-form', 'Legacy', 'localhost', 5, '2026-01-01');
	`); err != nil {
		t.Fatal(err)
	}

	if err := runMigrations(db); err != nil {
		t.Fatal(err)
	}

	var ownerID string
	if err := db.QueryRow(
		"SELECT owner_id FROM forms WHERE id = 'demo-form'",
	).Scan(&ownerID); err != nil {
		t.Fatal(err)
	}
	if ownerID != "demo-user" {
		t.Fatalf("expected demo form to be backfilled, got %q", ownerID)
	}
}
