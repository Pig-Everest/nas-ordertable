package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nas-ordertable/backend/internal/config"
	"github.com/nas-ordertable/backend/internal/database"
	"github.com/nas-ordertable/backend/internal/router"
	"github.com/nas-ordertable/backend/internal/ws"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("[Server] Starting Daily OrderTable API Server...")

	// Load config
	cfg := config.Load()

	// Init database
	if err := database.Init(cfg.DBPath); err != nil {
		log.Fatalf("[Server] Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Init WebSocket hub
	hub := ws.NewHub()
	go hub.Run()

	// Setup router
	r := router.Setup(cfg, hub)

	// Graceful shutdown
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Println("[Server] Shutting down...")
		database.Close()
		os.Exit(0)
	}()

	// Start server
	addr := ":" + cfg.ServerPort
	log.Printf("[Server] Listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("[Server] Failed to start: %v", err)
	}
}
