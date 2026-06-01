package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

// 1. Create a custom wrapper to capture the HTTP status code
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rec *responseRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

// 2. Build the middleware utilizing the http.Handler pattern
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap the response writer with a default status of 200
		rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}

		// Process the request
		next.ServeHTTP(rec, r)

		// Log structured details after the request finishes
		slog.Info("http request handled",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.statusCode),
			slog.Duration("duration", time.Since(start)),
		)
	})
}
