package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AyaulymAshirbayeva/AP1_assignment2/internal/server"
	"github.com/AyaulymAshirbayeva/AP1_assignment2/internal/store"
	"github.com/AyaulymAshirbayeva/AP1_assignment2/internal/worker"
)

func main() {
	// Create the store
	dataStore := store.NewStore[string, string]()

	// Create the API server
	api := server.New(dataStore)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: api.Handler(),
	}

	// Create worker channels
	stopWorker := make(chan struct{})
	workerDone := make(chan struct{})

	// Start background worker
	go worker.Run(stopWorker, workerDone, api.StatsForWorker)

	// Catch SIGINT and SIGTERM
	ctx, stopSignals := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stopSignals()

	// Start HTTP server
	serverErrors := make(chan error, 1)

	go func() {
		fmt.Println("Server started on http://localhost:8080")
		serverErrors <- httpServer.ListenAndServe()
	}()

	// Wait for signal or server error
	select {
	case <-ctx.Done():
		fmt.Println("\nShutdown signal received")

	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Server error: %v", err)
		}
	}

	// Stop worker
	close(stopWorker)

	// Graceful HTTP shutdown
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("Shutdown error: %v", err)
		_ = httpServer.Close()
	}

	// Wait for worker
	<-workerDone

	fmt.Println("Server stopped successfully")
}
