package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/PeterNex14/sakuusaha-backend/internal/platform/db"
)

func main() {
	action := flag.String("action", "status", "Migration action: list, status, up, up-to, down, down-to, new")
	target := flag.Int64("target", -1, "Target version for up-to or down-to (use 0 for down-to clean slate)")
	search := flag.String("search", "", "Keyword filter for -action=list")
	name := flag.String("name", "", "Migration name for -action=new (e.g. create_users)")
	dir := flag.String("dir", "migrations", "Directory for -action=new")
	envFile := flag.String("env-file", ".env", "Optional .env file to load when DATABASE_URL is unset")
	flag.Parse()

	if err := run(*action, *target, *search, *name, *dir, *envFile); err != nil {
		fmt.Fprintf(os.Stderr, "migrate error: %v\n", err)
		os.Exit(1)
	}
}

func run(action string, target int64, search, name, dir, envFile string) error {
	switch action {
	case "list":
		files, err := db.ListMigrations(search)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			fmt.Println("No migrations matched.")
			return nil
		}
		for _, f := range files {
			fmt.Println(f)
		}
		return nil

	case "new":
		createdPath, err := db.CreateMigrationFile(dir, name)
		if err != nil {
			return err
		}
		fmt.Printf("Created migration: %s\n", createdPath)
		return nil
	}

	loadEnvFileIfPresent(envFile)
	databaseURL := os.Getenv("DATABASE_URL")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	switch action {
	case "status":
		return db.MigrateStatus(ctx, databaseURL)
	case "up":
		return db.MigrateUp(ctx, databaseURL)
	case "up-to":
		if target < 0 {
			return fmt.Errorf("-target version is required for -action=up-to (e.g. -target=1)")
		}
		return db.MigrateUpTo(ctx, databaseURL, target)
	case "down":
		return db.MigrateDown(ctx, databaseURL)
	case "down-to":
		if target < 0 {
			return fmt.Errorf("-target version is required for -action=down-to (e.g. -target=0)")
		}
		return db.MigrateDownTo(ctx, databaseURL, target)
	default:
		return fmt.Errorf("unknown -action %q (supported: list, status, up, up-to, down, down-to, new)", action)
	}
}

// loadEnvFileIfPresent reads simple KEY=VALUE lines from .env without overriding
// variables that are already set in the process environment.
func loadEnvFileIfPresent(path string) {
	if path == "" {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
