package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"task-queue/config"
	"task-queue/internal/api"
	"task-queue/internal/db"
	"task-queue/internal/logger"
	"task-queue/internal/worker"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists (optional for development)
	_ = godotenv.Load()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Log.Fatal().Msg(err.Error())
	}

	logger.Log.Info().Msg("Configuration loaded successfully")

	// Initialize database connection
	database, err := db.New(db.DatabaseConfig{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	})
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer database.Close()

	logger.Log.Info().Msg("Database connection established!")

	// Create worker pool
	pollInterval := time.Duration(cfg.Worker.PollInterval) * time.Second
	workerPool := worker.NewPool(cfg.Worker.PoolSize, database, pollInterval)

	// Start worker pool
	workerPool.Start()
	defer workerPool.Stop()

	// Create API handler
	handler := api.NewHandler(database)

	// Setup routes
	mux := api.SetupRoutes(handler)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Log.Info().Str("port", cfg.Server.Port).Msg("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	logger.Log.Info().Msg("Application started successfully")

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info().Msg("Shutting down server...")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := server.Shutdown(ctx); err != nil {
		logger.Log.Warn().Err(err).Msg("Server forced to shutdown")
	}

	logger.Log.Info().Msg("Server exited gracefully")
}
