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
