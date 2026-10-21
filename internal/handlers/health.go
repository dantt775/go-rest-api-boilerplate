package handlers

import (
	"log/slog"
	"net/http"
)

func HandleHealthzPlease(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Health check endpoint hit")
		//w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))

	}
}
