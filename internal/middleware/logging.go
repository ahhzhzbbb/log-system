package middleware

import (
	"net/http"

	"github.com/rs/zerolog"
)

func LoggingMiddleware(logger *zerolog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info().
			Str("method", r.Method).
			Str("path", r.RequestURI).
			Msg("request")
	})
}
