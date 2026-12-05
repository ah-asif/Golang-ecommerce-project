package db

import (
	"ecommerce/config"
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func GetDBConnectionString(cnf *config.DBConfig) string {
	connString := fmt.Sprintf(
		"host=%s port=%d dbname=%s user=%s password=%s ",
		cnf.Host,
		cnf.Port,
		cnf.Name,
		cnf.User,
		cnf.Password,
	)
	if !cnf.EnableSSL {
		connString += " sslmode=disable"
	}
	return connString
}

func NewDBConnection(cnf *config.DBConfig) (*sqlx.DB, error) {
	dbSource := GetDBConnectionString(cnf)
	dbConn, err := sqlx.Connect("postgres", dbSource)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
		return nil, err
	}
	return dbConn, nil
}
