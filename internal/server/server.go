package server

import (
	"fmt"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/leeeeeoy/go-docker/ent"
	"github.com/leeeeeoy/go-docker/internal/config"
	"github.com/leeeeeoy/go-docker/internal/database"
	"github.com/leeeeeoy/go-docker/internal/handler"
	"github.com/leeeeeoy/go-docker/internal/repository"
	"github.com/leeeeeoy/go-docker/internal/service"
)

// Server holds the dependencies for a HTTP server.
type Server struct {
	client *ent.Client
	echo   *echo.Echo
	config config.Config
}

// New creates a new Server.
func New(client *ent.Client, e *echo.Echo, config config.Config) *Server {
	return &Server{
		client: client,
		echo:   e,
		config: config,
	}
}

// Start runs the HTTP server.
func (s *Server) Start() {
	addr := fmt.Sprintf("%s:%s", s.config.ServerHost, s.config.ServerPort)
	log.Printf("Starting server on %s", addr)
	if err := s.echo.Start(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// setupRoutes defines the routes for the server.
func (s *Server) setupRoutes() {
	userRepository := repository.NewUserRepository(s.client)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	s.echo.POST("/users", userHandler.CreateUser)
	s.echo.GET("/users/:id", userHandler.GetUser)
}

// Run initializes the server and starts it.
func Run() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	client, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}

	e := echo.New()
	server := New(client, e, cfg)
	server.setupRoutes()
	server.Start()
}
