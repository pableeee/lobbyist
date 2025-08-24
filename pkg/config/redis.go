package config

import (
	"os"

	"github.com/go-redis/redis/v8"
)

// RedisConfig contains configuration for Redis
type RedisConfig struct {
	Address  string
	Password string
	DB       int
}

// DefaultRedisConfig returns default Redis configuration
func DefaultRedisConfig() *RedisConfig {
	// Use environment variables if set, otherwise use defaults
	address := os.Getenv("REDIS_ADDRESS")
	if address == "" {
		address = "localhost:6379"
	}

	password := os.Getenv("REDIS_PASSWORD")

	return &RedisConfig{
		Address:  address,
		Password: password,
		DB:       0,
	}
}

// NewRedisClient creates a new Redis client with the given configuration
func NewRedisClient(config *RedisConfig) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     config.Address,
		Password: config.Password,
		DB:       config.DB,
	})
}
