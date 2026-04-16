package config

import (
	"os"
	"strings"
	"testing"
)

func TestInitConfigUsesEnvironment(t *testing.T) {
	t.Setenv("DB_HOST", "dbhost")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "dbuser")
	t.Setenv("DB_NAME", "dbname")
	t.Setenv("DB_PASSWORD", "dbpass")
	t.Setenv("JWT_SECRET", "jwt-secret")

	cfg, err := InitConfig()
	if err != nil {
		t.Fatalf("InitConfig returned error: %v", err)
	}

	if cfg.JWTSecret != "jwt-secret" {
		t.Fatalf("unexpected jwt secret: %s", cfg.JWTSecret)
	}
	expectedParts := []string{
		"host=dbhost",
		"user=dbuser",
		"password=dbpass",
		"dbname=dbname",
		"port=5433",
	}
	for _, part := range expectedParts {
		if !strings.Contains(cfg.Dsn, part) {
			t.Fatalf("expected dsn to contain %q, got %q", part, cfg.Dsn)
		}
	}
}

func TestGetEnvFallsBack(t *testing.T) {
	const key = "CONFIG_TEST_NOT_SET"
	_ = os.Unsetenv(key)

	got := getEnv(key, "fallback")
	if got != "fallback" {
		t.Fatalf("expected fallback, got %q", got)
	}
}
