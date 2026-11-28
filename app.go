package main

import (
	"go-api/handlers"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	
	// API endpoint to get users
	mux.HandleFunc("GET /", handlers.Hello)
	mux.HandleFunc("GET /users", handlers.GetUsers)
	mux.HandleFunc("GET /books", handlers.GetBooks)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}