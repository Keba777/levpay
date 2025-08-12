package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

// DB is the global connection pool (shared package; services can import)
var DB *sql.DB

func Init(dsn string) error {
	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	if err := DB.Ping(); err != nil {
		return err
	}
	log.Println("postgres connected")
	return nil
}
