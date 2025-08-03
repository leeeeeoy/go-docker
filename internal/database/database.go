package database

import (
	"context"
	"fmt"

	"github.com/leeeeeoy/go-docker/ent"
	"github.com/leeeeeoy/go-docker/internal/config"

	_ "github.com/lib/pq"
)

// Connect opens a connection to the database and returns an ent client.
func Connect(config config.Config) (*ent.Client, error) {
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s "+
		"password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName)

	client, err := ent.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}

	// Run the auto migration tool.
	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, err
	}

	fmt.Println("Successfully connected to database!")
	return client, nil
}