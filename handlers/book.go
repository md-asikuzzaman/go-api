package handlers

import (
	"encoding/json"
	"go-api/models"
	"net/http"
)

func GetBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := models.Response{
		Message: "Books fetched successfully",
		Status:  http.StatusOK,
		Data:    models.Books,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}