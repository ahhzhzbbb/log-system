package internal

import (
	"net/http"
)

func addRoute(
	conf *Config,
	mux *http.ServeMux,
	workerPool *WorkerPool,
) {
	mux.Handle("/", HandlerGetProxyConfig(conf))
	mux.Handle("POST /api/v1/logs", HandlerSaveLog(workerPool))
}
