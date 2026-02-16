package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from .env and environment.
type Config struct {
	SpannerEmulatorHost string
	SpannerDatabase     string
	GRPCPort            string
	GRPCAddr            string // Server address for clients (e.g. localhost:8080)
}

// Default values when not set in env
const (
	DefaultSpannerDatabase = "projects/test-project/instances/test-instance/databases/product-catalog"
	DefaultGRPCPort       = "8080"
	DefaultGRPCAddr      = "localhost:8080"
)

// Load reads .env from the given paths (first found wins) and returns Config.
// If no paths are given, loads ".env" from current directory.
// Environment variables take precedence over .env file values.
func Load(paths ...string) *Config {
	if len(paths) == 0 {
		paths = []string{".env"}
	}
	for _, path := range paths {
		if err := godotenv.Load(path); err == nil {
			break
		}
	}

	return &Config{
		SpannerEmulatorHost: getEnv("SPANNER_EMULATOR_HOST", ""),
		SpannerDatabase:     getEnv("SPANNER_DATABASE", DefaultSpannerDatabase),
		GRPCPort:            getEnv("GRPC_PORT", DefaultGRPCPort),
		GRPCAddr:            getEnv("GRPC_ADDR", DefaultGRPCAddr),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
