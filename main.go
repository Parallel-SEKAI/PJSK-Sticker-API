package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/xiaocaoooo/pjsk-sticker-api/internal/api"
	"github.com/xiaocaoooo/pjsk-sticker-api/internal/assets"
	"github.com/xiaocaoooo/pjsk-sticker-api/internal/sticker"
)

func main() {
	assetDir := os.Getenv("ASSETS_DIR")
	if assetDir == "" {
		assetDir = "assets"
	}

	store, err := assets.Load(assetDir)
	if err != nil {
		log.Fatalf("failed to load assets from %q: %v; set ASSETS_DIR to the directory containing characters.json", assetDir, err)
	}

	generator := sticker.NewGenerator(store)
	handler := api.NewHandler(generator)

	addr := os.Getenv("ADDR")
	if addr == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		addr = ":" + port
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
