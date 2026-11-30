package config

import "os"

// Config holds runtime settings loaded from environment variables.
type Config struct {
	Port        string
	AppEnv      string
	DatabaseURL string
}

// Load reads configuration from environment variables with safe local defaults.
func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		AppEnv:      getEnv("APP_ENV", "development"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
