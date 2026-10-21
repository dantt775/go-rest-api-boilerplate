package routes

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/dantt775/go-rest-api-boilerplate/internal/handlers"
	"github.com/redis/go-redis/v9"
)

func AddRoutes(
	mux *http.ServeMux,
	logger *slog.Logger,
	ctx context.Context,
) {

	redisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	// 1. DISPARA O CONSUMIDOR EM BACKGROUND (repare no prefixo 'go')

	queueName := "my_queue"
	redisHandler := handlers.NewRedisHandler(redisClient, logger, queueName)
	// go handlers.StartQueueConsumer(ctx, logger, redisClient, queueName)

	mux.HandleFunc("/redis/set", redisHandler.SetKey())
	mux.HandleFunc("/redis/get", redisHandler.GetKey())
	mux.HandleFunc("POST /redis/queue", redisHandler.PublishToQueue())
	mux.HandleFunc("/healthz", handlers.HandleHealthzPlease(logger))
	mux.Handle("/", http.NotFoundHandler())
}
