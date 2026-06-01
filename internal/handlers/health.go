package handlers

import (
	"log/slog"
	"net/http"
	"time"
)

func HandleHealthzPlease(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Health check endpoint hit")
		time.Sleep(11 * time.Second) // Simulate some processing time
		//w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))

	}
}
