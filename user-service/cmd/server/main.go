package main

import (
	"log"

	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/app"
	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/config"
)

func main() {

	cfg, err := config.Load()

	if err != nil {
		log.Fatal(err)
	}

	application := app.New(cfg)

	application.Logger.Info(
		"starting user service",
		"address",
		cfg.Server.Address(),
	)

	if err := application.Server.ListenAndServe(); err != nil {

		log.Fatal(err)

	}
}
