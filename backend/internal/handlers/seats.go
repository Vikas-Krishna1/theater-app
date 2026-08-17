package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"theater-app/internal/db"
)

type Seat struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Version int    `json:"version"`
}

func GetSeats(w http.ResponseWriter, r *http.Request) {
	showtimeIDStr := r.URL.Query().Get("showtime_id")
	showtimeID, err := strconv.Atoi(showtimeIDStr)
	if err != nil {
		http.Error(w, "invalid showtime_id", http.StatusBadRequest)
		return
	}

	rows, err := db.Pool.Query(r.Context(),
		"SELECT id, status, version FROM seats WHERE showtime_id = $1 ORDER BY id",
		showtimeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var seats []Seat
	for rows.Next() {
		var s Seat
		if err := rows.Scan(&s.ID, &s.Status, &s.Version); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		seats = append(seats, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(seats)
}