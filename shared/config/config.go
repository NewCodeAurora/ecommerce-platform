package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	App      AppConfig
}

type ServerConfig struct {
	Port int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type AppConfig struct {
	Environment string
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port: getInt("SERVER_PORT", 8080),
		},
		Database: DatabaseConfig{
			Host:     getString("DB_HOST", "localhost"),
			Port:     getInt("DB_PORT", 5432),
			User:     getString("DB_USER", "postgres"),
			Password: getString("DB_PASSWORD", ""),
			Name:     getString("DB_NAME", "postgres"),
			SSLMode:  getString("DB_SSLMODE", "disable"),
		},
		App: AppConfig{
			Environment: getString("APP_ENV", "development"),
		},
	}

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func validate(cfg *Config) error {
	if cfg.Server.Port <= 0 {
		return errors.New("SERVER_PORT must be greater than zero")
	}

	if cfg.Database.Host == "" {
		return errors.New("DB_HOST is required")
	}

	if cfg.Database.Port <= 0 {
		return errors.New("DB_PORT must be greater than zero")
	}

	if cfg.App.Environment == "" {
		return errors.New("APP_ENV is required")
	}

	return nil
}

func getString(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return number
}
