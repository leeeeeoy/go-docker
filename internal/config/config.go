package config

import (
	"fmt"
	"os"
)

// Config stores all configuration of the application.
// The values are read from environment variables.
type Config struct {
	DBHost     string
	DBUser     string
	DBPassword string
	DBName     string
	DBPort     string
	ServerHost string
	ServerPort string
}

// Load reads configuration from environment variables.
func Load() (Config, error) {
	config := Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBPort:     os.Getenv("DB_PORT"),
		ServerHost: os.Getenv("SERVER_HOST"),
		ServerPort: os.Getenv("SERVER_PORT"),
	}

	// Validate that required fields are not empty
	if config.DBHost == "" {
		return Config{}, fmt.Errorf("required environment variable not set: DB_HOST")
	}
	if config.DBPort == "" {
		return Config{}, fmt.Errorf("required environment variable not set: DB_PORT")
	}
	if config.ServerPort == "" {
		return Config{}, fmt.Errorf("required environment variable not set: SERVER_PORT")
	}

	return config, nil
}
