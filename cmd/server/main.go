package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"example.com/go-sqlite-template/internal/application"
	"example.com/go-sqlite-template/internal/storage/sqlite"
	"example.com/go-sqlite-template/internal/transport/httpapi"
)

// Запуск приложения.
func main() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "data/app.db"
	}

	db, err := sqlite.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repository := sqlite.NewRepository(db)
	service := application.NewService(repository)
	handler := httpapi.NewHandler(service)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("База данных: %s", path)
	log.Printf("Сервер: http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
