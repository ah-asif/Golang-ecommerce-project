package db

import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func GetDBConnectionString() string {
	return "user=postgres password=123456789 host=localhost port=5432 dbname=ecommerce sslmode=disable"
}

func NewDBConnection() (*sqlx.DB, error) {
	dbSource := GetDBConnectionString()
	dbConn, err := sqlx.Connect("postgres", dbSource)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
		return nil, err
	}
	return dbConn, nil
}
