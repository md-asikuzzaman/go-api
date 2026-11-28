package handlers

import (
	"encoding/json"
	"go-api/models"
	"net/http"
)

func Hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := models.Response{
		Message: "Hello, World!",
		Status:  http.StatusOK,
		Data:    nil,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}