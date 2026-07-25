package router

import (
	"net/http"

	"github.com/NewCodeAurora/ecommerce-platform/user-service/internal/handler"
)

func New() *http.ServeMux {

	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /health",
		handler.Health,
	)

	return mux
}
