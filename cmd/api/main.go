package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/leeeeeoy/go-docker/internal/config"
	"github.com/leeeeeoy/go-docker/internal/database"
	"github.com/leeeeeoy/go-docker/internal/server"

	"github.com/labstack/echo/v4"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	e := server.New()

	// Add a simple health check route
	e.GET("/health", func(c echo.Context) error {
		// Check database connection
		if err := db.Ping(); err != nil {
			return c.String(http.StatusInternalServerError, "DB connection failed")
		}
		return c.String(http.StatusOK, "OK")
	})

	serverAddr := fmt.Sprintf("%s:%s", cfg.ServerHost, cfg.ServerPort)
	log.Printf("Starting server on %s", serverAddr)
	if err := e.Start(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
