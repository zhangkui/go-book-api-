package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"go-book-api/internal/library"
)

func main() {
	address := os.Getenv("ADDR")
	if address == "" {
		address = ":8080"
	}

	api := library.NewAPI(library.NewStore(time.Now))
	server := &http.Server{
		Addr:              address,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("go-book-api listening on %s", address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
