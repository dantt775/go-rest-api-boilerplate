package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/dantt775/go-rest-api-boilerplate/internal/middleware"
	"github.com/dantt775/go-rest-api-boilerplate/internal/routes"
)

// Fica em server.go ou main.go
func NewServer(logger *slog.Logger, ctx context.Context) http.Handler {
	mux := http.NewServeMux()



	// Passa o roteador e dependências
	routes.AddRoutes(mux, logger, ctx)
	var handler http.Handler = http.TimeoutHandler(mux, 5*time.Second, "Request timed out!")
	// ... middlewares
	handler = middleware.LoggingMiddleware(handler)
	return handler
}
