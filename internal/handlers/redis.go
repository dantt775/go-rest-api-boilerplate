//nolint:errcheck
package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/redis/go-redis/v9"
)

type RedisHandler struct {
	redisClient *redis.Client
	logger      *slog.Logger
	queueName   string
}

type RedisPayload struct {
	TaskID string `json:"task_id"`
	Data   string `json:"data"`
}

func NewRedisHandler(redisClient *redis.Client, logger *slog.Logger, queueName string) *RedisHandler {
	return &RedisHandler{
		redisClient: redisClient,
		logger:      logger,
		queueName:   queueName,
	}
}

func (h *RedisHandler) SetKey() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.logger.Info("Rediz hit set")

		err := h.redisClient.Set(r.Context(), "chave", "meu valor", 0).Err()

		if err != nil {
			h.logger.Error("Error setting value in Redis", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Value set in Redis"))
	}

}

func (h *RedisHandler) GetKey() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.logger.Info("Rediz hit get ")

		value, err := h.redisClient.Get(r.Context(), "chave").Result()

		if err != nil {
			h.logger.Error("Error getting value from Redis", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Value obtained from Redis: " + value))
	}

}

func (h *RedisHandler) PublishToQueue() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		h.logger.Info("Redis hit publish to queue")

		// 1. Decodifica o JSON vindo do cliente HTTP
		var payload RedisPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			h.logger.Error("Erro ao decodificar JSON", "error", err)
			respondWithError(w, http.StatusBadRequest, "Bad Request")
			return
		}

		// 2. Transforma o payload em string (ou bytes) para salvar no Redis
		jobBytes, err := json.Marshal(payload)
		if err != nil {
			h.logger.Error("Erro ao serializar payload", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// 3. Coloca o item na fila usando LPUSH
		err = h.redisClient.LPush(ctx, h.queueName, jobBytes).Err()
		if err != nil {
			h.logger.Error("Erro ao inserir item na fila do Redis", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		h.logger.Info("Item inserido na fila do Redis com sucesso", "queue", h.queueName, "task_id", payload.TaskID)

		w.WriteHeader(http.StatusNoContent)
	}
}

func processQueueItem(logger *slog.Logger, payload string) {
	logger.Info("Nova mensagem recebida da fila!", "payload", payload)

	// TODO: Coloque aqui a sua lógica de negócio
	// Ex: json.Unmarshal(payload, &suaStruct), enviar e-mail, salvar no banco, etc.
}
