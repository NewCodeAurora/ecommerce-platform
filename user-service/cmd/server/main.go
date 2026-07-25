package main

import (
	"log"
	"net/http"

	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/router"
)

func main() {
	r := router.New()

	log.Println("starting user-service on :8080")

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
