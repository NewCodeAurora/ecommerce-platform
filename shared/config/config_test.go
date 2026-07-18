package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Clearenv()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Fatalf("expected port 8080, got %d", cfg.Server.Port)
	}
}

func TestEnvironmentVariables(t *testing.T) {
	os.Clearenv()

	t.Setenv("SERVER_PORT", "9000")
	t.Setenv("DB_HOST", "database")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Server.Port != 9000 {
		t.Fatalf("expected port 9000")
	}

	if cfg.Database.Host != "database" {
		t.Fatalf("expected database host")
	}
}
