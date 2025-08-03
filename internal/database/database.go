package database

import (
	"database/sql"
	"fmt"

	"github.com/leeeeeoy/go-docker/internal/config"

	_ "github.com/lib/pq"
)

// Connect opens a connection to the database.
func Connect(config config.Config) (*sql.DB, error) {
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s "+
		"password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	fmt.Println("Successfully connected to database!")
	return db, nil
}
