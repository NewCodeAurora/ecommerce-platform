package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/app"
	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/config"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()

	application, err := app.New(startupCtx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		if err := application.Run(); err != nil {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)

	signal.Notify(
		stop,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-stop

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()

	if err := application.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}

	application.Logger.Info("server stopped")
}
