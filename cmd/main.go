package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/yourusername/traffic-flow-predictor/pkg/api"
	"github.com/yourusername/traffic-flow-predictor/pkg/cache"
	"github.com/yourusername/traffic-flow-predictor/pkg/db"
	"github.com/yourusername/traffic-flow-predictor/pkg/model"
	"go.uber.org/zap"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		// .env file is optional, continue without it
		fmt.Println("No .env file found, using environment variables")
	}

	// Initialize logger
	logger, err := initLogger()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting Traffic Flow Predictor API")

	// Get configuration from environment
	config := getConfig()

	// Connect to PostgreSQL
	logger.Info("Connecting to PostgreSQL", zap.String("dsn", maskDSN(config.DBDSN)))
	database, err := db.ConnectDB(config.DBDSN)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer database.Close()

	// Run database migrations
	logger.Info("Running database migrations")
	if err := database.RunMigrations(); err != nil {
		logger.Fatal("Failed to run migrations", zap.Error(err))
	}

	// Connect to Redis
	logger.Info("Connecting to Redis", zap.String("addr", config.RedisAddr))
	redisCache, err := cache.ConnectRedisWithAuth(config.RedisAddr, config.RedisPassword)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisCache.Close()

	// Load ML model
	logger.Info("Loading traffic prediction model")
	trafficModel, err := model.LoadModel()
	if err != nil {
		logger.Fatal("Failed to load model", zap.Error(err))
	}

	// Create API server
	server := api.NewServer(database, redisCache, trafficModel, logger)

	// Create HTTP server
	httpServer := &http.Server{
		Addr:         config.ServerAddr,
		Handler:      server.Router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Server starting", zap.String("addr", config.ServerAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	logger.Info("Traffic Flow Predictor API is running",
		zap.String("addr", config.ServerAddr),
		zap.String("health", fmt.Sprintf("http://%s/health", config.ServerAddr)),
	)

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	// Shutdown worker pool
	server.Shutdown()

	logger.Info("Server exited")
}

// Config holds application configuration
type Config struct {
	DBDSN         string
	RedisAddr     string
	RedisPassword string
	ServerAddr    string
}

// getConfig retrieves configuration from environment variables
func getConfig() Config {
	return Config{
		DBDSN:         getEnv("DB_DSN", "postgres://user:pass@127.0.0.1:5432/traffic_db?sslmode=disable"),
		RedisAddr:     getEnv("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		ServerAddr:    getEnv("SERVER_ADDR", ":8080"),
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// initLogger initializes the zap logger
func initLogger() (*zap.Logger, error) {
	env := getEnv("ENV", "development")

	if env == "production" {
		return zap.NewProduction()
	}
	return zap.NewDevelopment()
}

// maskDSN masks sensitive information in database DSN
func maskDSN(dsn string) string {
	// Simple masking for logging purposes
	if len(dsn) > 20 {
		return dsn[:10] + "***" + dsn[len(dsn)-10:]
	}
	return "***"
}
