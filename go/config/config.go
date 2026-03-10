package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

type Config struct {
	// Server
	Port string

	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// Pool settings
	DBMaxOpenConns int
	DBMaxIdleConns int
	DBMaxLifetime  int // in minutes

	// Retry settings
	RetryAttempts int

	// Redis Cache
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	// App
	BaseURL string

}

func Load() *Config {
	return &Config{
		Port:            	getEnv("PORT", "8080"),
		DBHost:         	getEnv("DB_HOST", "localhost"),
		DBPort:         	getEnv("DB_PORT", "5432"),
		DBUser:         	getEnv("DB_USER", "postgres"),
		DBPassword:     	getEnv("DB_PASSWORD", ""),
		DBName:         	getEnv("DB_NAME", "shortener"),
		DBSSLMode:      	getEnv("DB_SSLMODE", "disable"),
		DBMaxOpenConns: 	getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns: 	getEnvInt("DB_MAX_IDLE_CONNS", 5),
		RetryAttempts:  	getEnvInt("RETRY_ATTEMPTS", 5),
		DBMaxLifetime:  	getEnvInt("DB_MAX_LIFETIME", 30),
		RedisAddr:      	getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: 	getEnv("REDIS_PASSWORD", ""),
		RedisDB: 			getEnvInt("REDIS_DB", 0),
		BaseURL:        getEnv("BASE_URL", "http://localhost:8080"),
	}
}

// DSN builds the postgres connection string
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	log.Printf("⚠️  %s not set, using default: %s", key, fallback)
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}
