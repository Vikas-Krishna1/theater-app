package main

import (
	"encoding/json"
	"log"
	"net/http"

	"theater-app/internal/db"
	"theater-app/internal/handlers"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
	db.Connect()

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/movies", handlers.GetMovies)
	http.HandleFunc("/seats", handlers.GetSeats)

	log.Println("Server starting on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}