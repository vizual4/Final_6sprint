package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type myServer struct {
	Logger log.Logger
	Server http.Server
}

func Server(l *log.Logger) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.FirstHandler)
	mux.HandleFunc("/upload", handlers.SecondHandler)

	var server = http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     l,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &server
}
