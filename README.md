Theater App

A full-stack theater booking application for browsing movies, viewing showtimes, checking seat availability, and managing reservations.

Features
🎬 Browse available movies
🕐 View movie showtimes
💺 View seat availability for a specific showtime
🎟️ Theater booking functionality
🔒 Backend API for handling application data
🐘 PostgreSQL database
🐳 Docker-based development environment
⚡ Go backend REST API
Tech Stack
Backend
Go
net/http — HTTP server and routing
pgx — PostgreSQL driver and connection pooling
PostgreSQL — Database
Infrastructure
Docker
Docker Compose
Redis — Caching / application support
Frontend

Frontend development in progress.

Project Structure
theater-app/
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── internal/
│   │   ├── db/
│   │   │   └── db.go
│   │   ├── handlers/
│   │   │   ├── movies.go
│   │   │   └── seats.go
│   │   └── models/
│   │       └── models.go
│   ├── go.mod
│   └── go.sum
│
├── docker-compose.yml
├── .gitignore
└── README.md
API Endpoints
Health Check
GET /health

Example:

curl http://localhost:8080/health

Response:

{
  "status": "ok"
}
Get Movies
GET /movies

Example:

curl http://localhost:8080/movies

Returns the available movies.

Get Seats
GET /seats?showtime_id=1

Example:

curl "http://localhost:8080/seats?showtime_id=1"

Returns the seats and their current availability for a showtime.

Getting Started
Prerequisites

Make sure you have installed:

Go
Docker Desktop
Git
1. Clone the Repository
git clone https://github.com/Vikas-Krishna1/theater-app.git
cd theater-app
2. Start the Infrastructure
docker-compose up -d

Check the containers:

docker-compose ps
3. Start the Backend
cd backend
go mod tidy
go run cmd/server/main.go

The API will start on:

http://localhost:8080
4. Test the API

In another terminal:

curl http://localhost:8080/health
curl http://localhost:8080/movies
curl "http://localhost:8080/seats?showtime_id=1"
Environment Variables

Configuration is handled through environment variables.

Create a local .env file:

DATABASE_URL=postgres://postgres:password@localhost:5432/cinema

Do not commit .env to GitHub.

A .env.example file can be included in the repository to document the required variables.

Development

Start Docker services:

docker-compose up -d

Stop Docker services:

docker-compose down

Run the backend:

cd backend
go run cmd/server/main.go

Format Go code:

gofmt -w .

Update dependencies:

go mod tidy
Roadmap
 Go backend
 PostgreSQL integration
 Movie API
 Seat availability API
 Health check endpoint
 Docker development environment
 Showtimes API
 User authentication
 Movie booking
 Seat reservation / locking
 Redis caching
 Frontend
 Booking confirmation
 Automated tests
 Production deployment
License

This project is currently for educational and portfolio purposes.
