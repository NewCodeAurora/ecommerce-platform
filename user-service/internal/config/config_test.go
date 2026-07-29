package config

import (
	"testing"
)

func TestAddress(t *testing.T) {
	cfg := ServerConfig{
		Host: "localhost",
		Port: 8080,
	}

	expected := "localhost:8080"

	if cfg.Address() != expected {
		t.Fatalf("expected %s got %s", expected, cfg.Address())
	}
}

func TestValidation(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{
			Host: "localhost",
			Port: -1,
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestDatabaseDSN(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "database",
		Port:     5432,
		User:     "user@example.com",
		Password: "pass word",
		Name:     "user_service",
		SSLMode:  "disable",
	}

	const expected = "postgres://user%40example.com:pass%20word@database:5432/user_service?sslmode=disable"

	if actual := cfg.DSN(); actual != expected {
		t.Fatalf("expected DSN %q, got %q", expected, actual)
	}
}

func TestValidationRejectsInvalidDatabasePort(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Host: "localhost", Port: 8080},
		Database: DatabaseConfig{
			Host: "localhost", Port: 0, User: "postgres", Name: "user_service", SSLMode: "disable",
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}
