package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/FpSbd/rs-be/config"
	"github.com/FpSbd/rs-be/routes"
)

func main() {
	// Load .env file if present (dev convenience); ignored in production.
	if err := godotenv.Load(); err != nil {
		log.Println("[main] .env file not found — relying on OS environment variables")
	}

	// Initialize databases
	db := config.InitMySQL()
	mongoDB := config.InitMongoDB()

	// Build Gin router
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router := routes.SetupRouter(db, mongoDB)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine for graceful shutdown
	go func() {
		fmt.Printf("[main] SIRS Backend listening on http://127.0.0.1:%s\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("FATAL: server error: %v", err)
		}
	}()

	// Graceful shutdown on SIGINT / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[main] Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[main] Server forced to shutdown: %v", err)
	}
	if err := db.Close(); err != nil {
		log.Printf("[main] MySQL close error: %v", err)
	}
	if err := config.GetMongoClient().Disconnect(ctx); err != nil {
		log.Printf("[main] MongoDB disconnect error: %v", err)
	}
	log.Println("[main] Server exited")
}
