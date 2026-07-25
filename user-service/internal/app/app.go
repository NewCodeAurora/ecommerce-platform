package app

import (
	"log/slog"
	"net/http"

	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/config"
	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/logger"
	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/router"
)

type App struct {
	Config *config.Config
	Logger *slog.Logger
	Server *http.Server
}

func New(cfg *config.Config) *App {

	log := logger.New(
		cfg.App.LogLevel,
	)

	server := &http.Server{
		Addr:    cfg.Server.Address(),
		Handler: router.New(),
	}

	return &App{
		Config: cfg,
		Logger: log,
		Server: server,
	}
}
