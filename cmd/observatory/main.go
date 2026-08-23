package main

import (
	"log"
	"net/http"
	"os"

	"example.com/acoustic-observation-hub/internal/alert"
	"example.com/acoustic-observation-hub/internal/analysis"
	"example.com/acoustic-observation-hub/internal/app"
	"example.com/acoustic-observation-hub/internal/httpapi"
	"example.com/acoustic-observation-hub/internal/ingest"
	"example.com/acoustic-observation-hub/internal/report"
	"example.com/acoustic-observation-hub/internal/store"
)

func main() {
	repository := store.NewRepository()
	queue := analysis.NewQueue(64, 3)
	defer queue.Close()
	service := app.NewService(repository, ingest.NewRecorder(repository), analysis.NewRunner(repository, queue), report.NewBuilder(), alert.NewRouter())
	server := httpapi.NewServer(service)
	config := httpapi.ServerConfig()
	config.Handler = server.Handler()
	config.Addr = ":" + port()
	log.Printf("acoustic observation service listening on %s", config.Addr)
	if err := config.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func port() string {
	if value := os.Getenv("PORT"); value != "" {
		return value
	}
	return "8080"
}
