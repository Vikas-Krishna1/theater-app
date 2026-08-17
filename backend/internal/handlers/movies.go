package handlers
import(
	"encoding/json"
	"net/http"
	"theater-app/internal/db"
)
type Movie struct{
	ID int `json:"id"`
	Title string `json:"title"`
	Description string `json:"description"`
	ReleaseYear int `json:"release_year"`
	Rating string `json:"rating"`
}
func GetMovies(w http.ResponseWriter, r *http.Request){
	rows, err := db.Pool.Query(r.Context(), "SELECT id, title, description, release_year, rating FROM movies")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var movies []Movie
	for rows.Next() {
		var m Movie
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.ReleaseYear, &m.Rating); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		movies = append(movies, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}