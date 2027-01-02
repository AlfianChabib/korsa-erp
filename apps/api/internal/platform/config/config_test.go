package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadConfig_DefaultsWithoutEnvFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist.env")

	cfg, err := LoadConfig(missing)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.App.Port != "8080" {
		t.Fatalf("got port %q, want %q", cfg.App.Port, "8080")
	}
	if cfg.Database.Port != 5432 {
		t.Fatalf("got db_port %d, want 5432", cfg.Database.Port)
	}
	wantDSN := "postgres://korsa_erp:korsa_erp_password@localhost:5432/korsa_erp_db?sslmode=disable"
	if got := cfg.Database.DSN(); got != wantDSN {
		t.Fatalf("got DSN %q, want %q", got, wantDSN)
	}
	if cfg.Database.MaxOpenConns != 25 {
		t.Fatalf("got db_max_open_conns %d, want 25", cfg.Database.MaxOpenConns)
	}
	if cfg.Database.MaxIdleConns != 5 {
		t.Fatalf("got db_max_idle_conns %d, want 5", cfg.Database.MaxIdleConns)
	}
	if cfg.Database.ConnMaxLifetime != 30*time.Minute {
		t.Fatalf("got db_conn_max_lifetime %s, want 30m", cfg.Database.ConnMaxLifetime)
	}
	if cfg.Database.ConnMaxIdleTime != 5*time.Minute {
		t.Fatalf("got db_conn_max_idle_time %s, want 5m", cfg.Database.ConnMaxIdleTime)
	}
	if cfg.PDF.GotenbergURL != "http://localhost:3001" {
		t.Fatalf("got gotenberg_url %q, want %q", cfg.PDF.GotenbergURL, "http://localhost:3001")
	}
	if !cfg.Docs.EnableAPIDocs {
		t.Fatalf("got enable_api_docs false, want true")
	}
}

func TestLoadConfig_EnvOverridesFile(t *testing.T) {
	envFile := filepath.Join(t.TempDir(), ".env")
	content := `
PORT=8080
ENV=development
DB_HOST=file-host
DB_PORT=5432
DB_USER=file_user
DB_PASSWORD=file_pass
DB_NAME=file_db
DB_SSLMODE=disable
DATABASE_URL=postgres://file_user:file_pass@file-host:5432/file_db?sslmode=disable
JWT_SECRET=file-secret-value-that-is-over-32-bytes-long
APP_ORIGIN=http://localhost:3000
COOKIE_SECURE=false
ENABLE_API_DOCS=true
GOTENBERG_URL=http://localhost:3001
`
	if err := os.WriteFile(envFile, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp env: %v", err)
	}

	t.Setenv("PORT", "9090")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("ENABLE_API_DOCS", "false")
	t.Setenv("GOTENBERG_URL", "http://gotenberg:3000")
	t.Setenv("DB_MAX_OPEN_CONNS", "50")
	t.Setenv("DB_MAX_IDLE_CONNS", "10")
	t.Setenv("DB_CONN_MAX_LIFETIME", "1h")
	t.Setenv("DB_CONN_MAX_IDLE_TIME", "10m")

	cfg, err := LoadConfig(envFile)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.App.Port != "9090" {
		t.Fatalf("got port %q, want %q", cfg.App.Port, "9090")
	}
	if cfg.Database.Host != "file-host" {
		t.Fatalf("got db_host %q, want %q", cfg.Database.Host, "file-host")
	}
	if cfg.Database.DSN() != "postgres://file_user:file_pass@file-host:5432/file_db?sslmode=disable" {
		t.Fatalf("unexpected DSN: %q", cfg.Database.DSN())
	}
	if !cfg.Auth.CookieSecure {
		t.Fatalf("got cookie_secure false, want true")
	}
	if cfg.Docs.EnableAPIDocs {
		t.Fatalf("got enable_api_docs true, want false")
	}
	if cfg.PDF.GotenbergURL != "http://gotenberg:3000" {
		t.Fatalf("got gotenberg_url %q, want %q", cfg.PDF.GotenbergURL, "http://gotenberg:3000")
	}
	if cfg.Database.MaxOpenConns != 50 {
		t.Fatalf("got db_max_open_conns %d, want 50", cfg.Database.MaxOpenConns)
	}
	if cfg.Database.MaxIdleConns != 10 {
		t.Fatalf("got db_max_idle_conns %d, want 10", cfg.Database.MaxIdleConns)
	}
	if cfg.Database.ConnMaxLifetime != time.Hour {
		t.Fatalf("got db_conn_max_lifetime %s, want 1h", cfg.Database.ConnMaxLifetime)
	}
	if cfg.Database.ConnMaxIdleTime != 10*time.Minute {
		t.Fatalf("got db_conn_max_idle_time %s, want 10m", cfg.Database.ConnMaxIdleTime)
	}
}

func TestLoadConfig_ProductionRequiresStrongJWTSecret(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist.env")

	t.Setenv("ENV", "production")
	t.Setenv("JWT_SECRET", "short-secret")

	if _, err := LoadConfig(missing); err == nil {
		t.Fatal("expected error for weak jwt_secret in production, got nil")
	}

	t.Setenv("JWT_SECRET", "change-me-to-a-random-string-at-least-32-chars")
	if _, err := LoadConfig(missing); err == nil {
		t.Fatal("expected error for placeholder jwt_secret in production, got nil")
	}

	t.Setenv("JWT_SECRET", "x9K2mP7qR4tW8yB1nC5vZ3fL6hJ0dS9a")
	if _, err := LoadConfig(missing); err == nil {
		t.Fatal("expected error for sslmode=disable in production, got nil")
	}

	t.Setenv("DB_SSLMODE", "require")
	if _, err := LoadConfig(missing); err != nil {
		t.Fatalf("expected valid production config, got error: %v", err)
	}
}

func TestLoadConfig_InvalidPoolBounds(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist.env")

	t.Setenv("DB_MAX_OPEN_CONNS", "10")
	t.Setenv("DB_MAX_IDLE_CONNS", "20")

	if _, err := LoadConfig(missing); err == nil {
		t.Fatal("expected error when db_max_idle_conns exceeds db_max_open_conns, got nil")
	}
}
