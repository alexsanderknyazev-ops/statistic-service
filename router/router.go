package router

import (
	"net/http"
	"statistic-service/handler"
	"time"

	"github.com/go-chi/chi/v5"
)

var Rooute = chi.NewRouter()

func Route() *chi.Mux {

	Rooute.Route("/statistics", func(r chi.Router) {
		r.Get("/health", healthCheck)
		r.Get("/limits/{limit}", handler.GetTopItem)

	})

	return Rooute
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok", "timestamp": "` + time.Now().Format(time.RFC3339) + `"}`))
}
