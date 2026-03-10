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
	DB_Host     string
	DB_Port     string
	DB_User     string
	DB_Password string
	DB_Name     string
	DB_SSLMode  string

	// Pool settings
	DB_MaxOpenConns int
	DB_MaxIdleConns int
	DB_MaxLifetime  int // in minutes

	// Retry settings
	Retry_Attempts int
}

func Load() *Config {
	return &Config{
		Port:            getEnv("PORT", "8080"),
		DB_Host:         getEnv("DB_HOST", "localhost"),
		DB_Port:         getEnv("DB_PORT", "5432"),
		DB_User:         getEnv("DB_USER", "postgres"),
		DB_Password:     getEnv("DB_PASSWORD", ""),
		DB_Name:         getEnv("DB_NAME", "shortener"),
		DB_SSLMode:      getEnv("DB_SSLMODE", "disable"),
		DB_MaxOpenConns: getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DB_MaxIdleConns: getEnvInt("DB_MAX_IDLE_CONNS", 5),
		Retry_Attempts:  getEnvInt("RETRY_ATTEMPTS", 5),
		DB_MaxLifetime:  getEnvInt("DB_MAX_LIFETIME", 30),
	}
}

// DSN builds the postgres connection string
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DB_Host, c.DB_Port, c.DB_User, c.DB_Password, c.DB_Name, c.DB_SSLMode,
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
