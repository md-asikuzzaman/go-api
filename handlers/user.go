package handlers

import (
	"encoding/json"
	"go-api/models"
	"net/http"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := models.Response{
		Message: "Users fetched successfully",
		Status:  http.StatusOK,
		Data:    models.Users,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}