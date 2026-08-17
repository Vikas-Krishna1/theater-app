package models

type MOvie struct {
	ID          int    `json:"id"` // e.g. 1
	Title       string `json:"title"` // e.g. "The Matrix"
	Description string `json:"description"` // e.g. "A computer hacker learns about the true nature of his reality."
	ReleaseYear int    `json:"release_year"` // e.g. 1999
	Rating      string `json:"rating"` // e.g. "PG-13"
}
type ShowTime struct {
	ID      int    `json:"id"` // e.g. 1
	MovieID int    `json:"movie_id"` // e.g. 1
	Time    string `json:"time"` // e.g. "10:00"
}
type Seat struct {
	ID         string `json:"id"`          // e.g. "A1"
	ShowtimeID int    `json:"showtime_id"` // e.g. 1
	Status     string `json:"status"`      // "available", "held", "booked"
}