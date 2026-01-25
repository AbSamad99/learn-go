package config

import (
	"fmt"
	"os"
	"strconv"

	"task-queue/internal/db"
	"task-queue/internal/logger"
)

type ServerConfig struct {
	Port string
}

type WorkerConfig struct {
	PoolSize     int
	PollInterval int
}

type AppConfig struct {
	Server   ServerConfig
	Worker   WorkerConfig
	Database db.DatabaseConfig
}

func getEnv(key string, defaultValue string) string {
	var value = os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}

func getEnvInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)

	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		logger.Log.Warn().Str("key", key).Msg("Error parsing to integer, returning default value")
		return defaultValue
	}

	return value
}

func Load() (*AppConfig, error) {
	config := &AppConfig{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
		},
		Database: db.DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "go-db"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		Worker: WorkerConfig{
			PoolSize:     getEnvInt("WORKER_POOL_SIZE", 5),
			PollInterval: getEnvInt("WORKER_POLL_INTERVAL", 5),
		},
	}

	if config.Database.Password == "" {
		return nil, fmt.Errorf("Password has not been configured!")
	}

	return config, nil
}
