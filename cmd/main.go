package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "INFO:", log.LstdFlags)
	server := server.Server(logger)
	err := http.ListenAndServe(server.Addr, server.Handler)
	logger.Fatal(err)
}
