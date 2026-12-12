package internal

import (
	"encoding/json"
	"fmt"
	"main/database"
	"net/http"
)

func HandlerGetProxyConfig(config *Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Host: %s\nPort: %s\n", config.Host, config.Port)
	})
}

func HandlerSaveLog(wp *WorkerPool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Reuse a pooled *Log instead of allocating per request.
		// The worker pool returns it to the pool after the batch insert.
		log := database.LogPool.Get().(*database.Log)

		if err := json.NewDecoder(r.Body).Decode(log); err != nil {
			database.LogPool.Put(log)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		wp.Submit(log)
	})
}
