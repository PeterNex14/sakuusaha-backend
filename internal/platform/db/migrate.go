package db

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/PeterNex14/sakuusaha-backend/migrations"
)

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

// ListMigrations returns sorted embedded SQL migration filenames,
// optionally filtered by a case-insensitive substring query.
func ListMigrations(search string) ([]string, error) {
	entries, err := fs.ReadDir(migrations.Files, ".")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}

	query := strings.ToLower(strings.TrimSpace(search))
	var results []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(entry.Name()), query) {
			continue
		}
		results = append(results, entry.Name())
	}

	sort.Strings(results)
	return results, nil
}

// CreateMigrationFile generates the next sequentially numbered goose SQL file
// inside dir (e.g. 00002_create_users.sql).
func CreateMigrationFile(dir, name string) (string, error) {
	slug := sanitizeSlug(name)
	if slug == "" {
		return "", fmt.Errorf("migration name must contain at least one letter or digit")
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("ensure migrations directory: %w", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("read migrations directory: %w", err)
	}

	maxVersion := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		parts := strings.SplitN(entry.Name(), "_", 2)
		if v, err := strconv.Atoi(parts[0]); err == nil && v > maxVersion {
			maxVersion = v
		}
	}

	filename := fmt.Sprintf("%05d_%s.sql", maxVersion+1, slug)
	fullPath := filepath.Join(dir, filename)
	template := "-- +goose Up\n-- Write forward SQL migration here.\n\n-- +goose Down\n-- Write rollback SQL migration here.\n"

	if err := os.WriteFile(fullPath, []byte(template), 0o644); err != nil {
		return "", fmt.Errorf("write migration file: %w", err)
	}

	return fullPath, nil
}

func sanitizeSlug(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	replaced := nonAlnumRe.ReplaceAllString(lower, "_")
	return strings.Trim(replaced, "_")
}

func withGooseDB(ctx context.Context, databaseURL string, fn func(*sql.DB) error) error {
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	sqlDB, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open sql db: %w", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	goose.SetBaseFS(migrations.Files)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}

	return fn(sqlDB)
}

// MigrateUp applies all pending embedded SQL migrations.
func MigrateUp(ctx context.Context, databaseURL string) error {
	return withGooseDB(ctx, databaseURL, func(sqlDB *sql.DB) error {
		return goose.UpContext(ctx, sqlDB, ".")
	})
}

// MigrateUpTo applies migrations sequentially up to targetVersion.
func MigrateUpTo(ctx context.Context, databaseURL string, targetVersion int64) error {
	return withGooseDB(ctx, databaseURL, func(sqlDB *sql.DB) error {
		return goose.UpToContext(ctx, sqlDB, ".", targetVersion)
	})
}

// MigrateDown rolls back the most recent applied migration by one step.
func MigrateDown(ctx context.Context, databaseURL string) error {
	return withGooseDB(ctx, databaseURL, func(sqlDB *sql.DB) error {
		return goose.DownContext(ctx, sqlDB, ".")
	})
}

// MigrateDownTo rolls back migrations down to targetVersion (0 rolls back all).
func MigrateDownTo(ctx context.Context, databaseURL string, targetVersion int64) error {
	return withGooseDB(ctx, databaseURL, func(sqlDB *sql.DB) error {
		return goose.DownToContext(ctx, sqlDB, ".", targetVersion)
	})
}

// MigrateStatus prints the applied/pending status of all embedded migrations.
func MigrateStatus(ctx context.Context, databaseURL string) error {
	return withGooseDB(ctx, databaseURL, func(sqlDB *sql.DB) error {
		return goose.StatusContext(ctx, sqlDB, ".")
	})
}
