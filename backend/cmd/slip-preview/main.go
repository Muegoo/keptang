package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/Muegoo/keptang/backend/internal/slippreview"
)

func main() {
	paddleURL := flag.String("paddle-url", "http://127.0.0.1:8866", "loopback PaddleOCR service URL")
	flag.Parse()
	if err := slippreview.ValidatePaddleURL(*paddleURL); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8867",
		Handler:           slippreview.New(slippreview.NewPaddleReader(*paddleURL)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      100 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("slip-preview listening at http://127.0.0.1:8867")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
