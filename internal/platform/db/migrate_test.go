package db

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListMigrations(t *testing.T) {
	all, err := ListMigrations("")
	if err != nil {
		t.Fatalf("ListMigrations returned error: %v", err)
	}
	if len(all) == 0 {
		t.Fatalf("expected at least 1 embedded migration")
	}
	if all[0] != "00001_enable_pgcrypto.sql" {
		t.Fatalf("expected 00001_enable_pgcrypto.sql, got %q", all[0])
	}

	filtered, err := ListMigrations("PGCRYPTO")
	if err != nil {
		t.Fatalf("ListMigrations filtered returned error: %v", err)
	}
	if len(filtered) != 1 || filtered[0] != "00001_enable_pgcrypto.sql" {
		t.Fatalf("unexpected filtered migrations: %v", filtered)
	}

	none, err := ListMigrations("nonexistent_keyword")
	if err != nil {
		t.Fatalf("ListMigrations empty match returned error: %v", err)
	}
	if len(none) != 0 {
		t.Fatalf("expected 0 matches, got %v", none)
	}
}

func TestCreateMigrationFile(t *testing.T) {
	dir := t.TempDir()

	first, err := CreateMigrationFile(dir, "Init Users Auth")
	if err != nil {
		t.Fatalf("CreateMigrationFile #1 failed: %v", err)
	}
	if filepath.Base(first) != "00001_init_users_auth.sql" {
		t.Fatalf("unexpected filename: %s", first)
	}

	second, err := CreateMigrationFile(dir, "add-businesses!!")
	if err != nil {
		t.Fatalf("CreateMigrationFile #2 failed: %v", err)
	}
	if filepath.Base(second) != "00002_add_businesses.sql" {
		t.Fatalf("unexpected second filename: %s", second)
	}

	content, err := os.ReadFile(first)
	if err != nil {
		t.Fatalf("read created migration: %v", err)
	}
	if !strings.Contains(string(content), "-- +goose Up") || !strings.Contains(string(content), "-- +goose Down") {
		t.Fatalf("missing goose directives in template: %s", string(content))
	}

	if _, err := CreateMigrationFile(dir, "   "); err == nil {
		t.Fatalf("expected error for blank migration name")
	}
}

func TestMigrationsIntegrationPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping real PostgreSQL integration test")
	}

	ctx := context.Background()

	// Start clean (version 0), migrate up-to 1, verify pgcrypto UUID works, then cycle down and up.
	if err := MigrateDownTo(ctx, dsn, 0); err != nil {
		t.Fatalf("MigrateDownTo(0) failed: %v", err)
	}
	if err := MigrateUpTo(ctx, dsn, 1); err != nil {
		t.Fatalf("MigrateUpTo(1) failed: %v", err)
	}
	if err := MigrateStatus(ctx, dsn); err != nil {
		t.Fatalf("MigrateStatus failed: %v", err)
	}

	pool, err := NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("NewPool failed: %v", err)
	}
	defer pool.Close()

	var generatedUUID string
	if err := pool.QueryRow(ctx, "SELECT gen_random_uuid()::text").Scan(&generatedUUID); err != nil {
		t.Fatalf("expected pgcrypto gen_random_uuid() to work after migration 1: %v", err)
	}
	if len(generatedUUID) != 36 {
		t.Fatalf("unexpected UUID length: %q", generatedUUID)
	}

	if err := MigrateDown(ctx, dsn); err != nil {
		t.Fatalf("MigrateDown failed: %v", err)
	}
	if err := MigrateUp(ctx, dsn); err != nil {
		t.Fatalf("MigrateUp failed: %v", err)
	}
}
