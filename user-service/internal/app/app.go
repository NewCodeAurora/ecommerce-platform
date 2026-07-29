package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/config"
	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/database"
	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/logger"
	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/router"
)

type App struct {
	Config *config.Config
	Logger *slog.Logger
	Server *http.Server
	DB     *pgxpool.Pool
}

func New(ctx context.Context, cfg *config.Config) (*App, error) {
	log := logger.New(cfg.App.LogLevel)

	db, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	server := &http.Server{
		Addr:              cfg.Server.Address(),
		Handler:           router.New(),
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	return &App{
		Config: cfg,
		Logger: log,
		Server: server,
		DB:     db,
	}, nil
}

func (a *App) Run() error {
	a.Logger.Info("starting http server",
		"address", a.Config.Server.Address(),
	)

	err := a.Server.ListenAndServe()

	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (a *App) Shutdown(ctx context.Context) error {
	a.Logger.Info("shutting down server")

	err := a.Server.Shutdown(ctx)
	a.DB.Close()

	return err
}
