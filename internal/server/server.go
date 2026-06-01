package server

import (
	"log/slog"
	"net/http"

	"github.com/dantt775/go-rest-api-boilerplate/internal/middleware"
	"github.com/dantt775/go-rest-api-boilerplate/internal/routes"
)

// Fica em server.go ou main.go
func NewServer(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	// Passa o roteador e dependências
	routes.AddRoutes(mux, logger)
	var handler http.Handler = mux
	// ... middlewares
	handler = middleware.LoggingMiddleware(handler)
	return handler
}
