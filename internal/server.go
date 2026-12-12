package internal

import (
	"net/http"

	"github.com/rs/zerolog"
)

func NewServer(
	conf *Config,
	logger *zerolog.Logger,
	wp *WorkerPool,
) http.Handler {
	mux := http.NewServeMux()
	addRoute(conf, mux, wp)
	var handler http.Handler
	handler = mux
	// handler = middleware.LoggingMiddleware(logger, mux)
	return handler
}
