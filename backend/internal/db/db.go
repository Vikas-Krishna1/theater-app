package db

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)
var Pool *pgxpool.Pool

func Connect(){
	var err error
	Pool, err = pgxpool.New(context.Background(), "postgres://postgres:password@localhost:5432/cinema")
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
}