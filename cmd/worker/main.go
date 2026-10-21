package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	// Worker logic here
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// 1. Escuta o Ctrl+C específico para o Worker
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	redisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	logger.Info("Worker iniciado. Aguardando mensagens...")

	// 2. Roda o consumidor na thread principal (sem o prefixo 'go')
	// Como não tem servidor HTTP para segurar o terminal, o próprio BLPop segura o processo rodando!
	startQueueConsumer(ctx, logger, redisClient, "my_queue")

	logger.Info("Worker finalizado com sucesso.")
}

// StartQueueConsumer inicia o loop de consumo da fila em background
func startQueueConsumer(ctx context.Context, logger *slog.Logger, rdb *redis.Client, queueName string) {
	logger.Info("Consumidor da fila do Redis iniciado", "queue", queueName)

	for {
		select {
		case <-ctx.Done():
			// Se o aplicativo for desligado, para o loop de forma segura
			logger.Info("Parando o consumidor da fila (Contexto cancelado)...")
			return
		default:
			// BLPop bloqueia a execução por até X segundos esperando uma nova mensagem.
			// Isso é muito mais eficiente do que ficar dando "Get" em loop sem parar.
			// O número 0 significa que ele espera indefinidamente até chegar algo.
			result, err := rdb.BLPop(ctx, 0*time.Second, queueName).Result()

			if err != nil {
				// Evita logar erro caso o contexto tenha sido cancelado intencionalmente
				if errors.Is(err, context.Canceled) {
					return
				}
				logger.Error("Erro ao processar item da fila", "error", err)
				time.Sleep(2 * time.Second) // Aguarda um pouco antes de tentar de novo se o Redis cair
				continue
			}

			// result[0] é o nome da fila ("queueName")
			// result[1] é o payload (a mensagem de fato que estava na fila)
			messagePayload := result[1]

			// Executa o processamento do dado
			processQueueItem(logger, messagePayload)
		}
	}
}

func processQueueItem(logger *slog.Logger, payload string) {
	logger.Info("Nova mensagem recebida da fila!", "payload", payload)

	// TODO: Coloque aqui a sua lógica de negócio
	// Ex: json.Unmarshal(payload, &suaStruct), enviar e-mail, salvar no banco, etc.
}
