package main

import (
	"fmt"
	"hackathon-credsystem/pkg/middleware"
	"hackathon-credsystem/pkg/service/health"
	"log"
	"net/http"
	"time"
)

func main() {
	port := "8080"
	server := createServer(port)

	printStartupMessages(port)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}

func createServer(port string) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", middleware.LoggingMiddleware(health.HealthHandler))

	return &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func printStartupMessages(port string) {
	fmt.Printf("Server starting on port %s\n", port)
	fmt.Printf("Health check available at http://localhost:%s/\n", port)
}
