package routes

import (
	"log/slog"
	"net/http"

	"github.com/dantt775/go-rest-api-boilerplate/internal/handlers"
)

func AddRoutes(
	mux *http.ServeMux,
	logger *slog.Logger,
) {
	mux.HandleFunc("/healthz", handlers.HandleHealthzPlease(logger))
	mux.Handle("/", http.NotFoundHandler())
}
