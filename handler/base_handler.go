package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"statistic-service/service"
	"strconv"

	"github.com/go-chi/chi/v5"
)

const (
	defaultContentTypeHeader     = "Content-Type"
	defaultApplicationTypeHeader = "application/json"
)

func GetTopItem(w http.ResponseWriter, r *http.Request) {
	limitStr := chi.URLParam(r, "limit")

	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil {
		log.Println("Parse int err")
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	result, err := service.GetTopItemLimit(limit)

	if err != nil {
		log.Println(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	w.Header().Set(defaultContentTypeHeader, defaultApplicationTypeHeader)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}
