package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server contains the HTTP server and its logger.
type Server struct {
	Logger *log.Logger
	HTTP   *http.Server
}

// New registers handlers and configures the HTTP server.
func New(logger *log.Logger) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handlers.Index)
	mux.HandleFunc("POST /upload", handlers.Upload)
	return &Server{
		Logger: logger,
		HTTP: &http.Server{
			Addr:         ":8080",
			Handler:      mux,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
}
