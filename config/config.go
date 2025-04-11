package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// AppConfig holds all application configuration
type AppConfig struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
	Content  ContentConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Host string
	Port string
}

// DatabaseConfig holds database-related configuration
type DatabaseConfig struct {
	Path           string
	MaxConnections int
}

// AuthConfig holds authentication-related configuration
type AuthConfig struct {
	SessionDuration time.Duration
	BCryptCost      int
	MaxPasswordLen  int
	MinPasswordLen  int
	MaxUsernameLen  int
	MinUsernameLen  int
}

// ContentConfig holds content-related configuration
type ContentConfig struct {
	MaxContentLength int
	MinContentLength int
}

// Global configuration instance
var Config AppConfig

// LoadConfig initializes configuration with values from environment variables or defaults
func LoadConfig() {
	// Server configuration
	Config.Server.Host = getEnv("SERVER_HOST", "localhost")
	Config.Server.Port = getEnv("SERVER_PORT", "8080")

	// Database configuration
	Config.Database.Path = getEnv("DB_PATH", "./database/forum.db")
	Config.Database.MaxConnections = getEnvAsInt("DB_MAX_CONNECTIONS", 10)

	// Auth configuration
	Config.Auth.SessionDuration = getEnvAsDuration("SESSION_DURATION", 24*time.Hour)
	Config.Auth.BCryptCost = getEnvAsInt("BCRYPT_COST", 14)
	Config.Auth.MaxUsernameLen = getEnvAsInt("MAX_USERNAME_LENGTH", 15)
	Config.Auth.MinUsernameLen = getEnvAsInt("MIN_USERNAME_LENGTH", 3)
	Config.Auth.MaxPasswordLen = getEnvAsInt("MAX_PASSWORD_LENGTH", 19)
	Config.Auth.MinPasswordLen = getEnvAsInt("MIN_PASSWORD_LENGTH", 8)

	// Content configuration
	Config.Content.MaxContentLength = getEnvAsInt("MAX_CONTENT_LENGTH", 500)
	Config.Content.MinContentLength = getEnvAsInt("MIN_CONTENT_LENGTH", 5)

}

// LoadEnv function manually loads .env file into environment variables
func LoadEnv(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("Error opening .env file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// Ignore empty lines and lines starting with #
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Split the line into key=value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key, value := parts[0], parts[1]
			// Set the environment variable
			err := os.Setenv(key, value)
			if err != nil {
				return fmt.Errorf("Error setting environment variable: %v", err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("Error reading .env file: %v", err)
	}

	return nil
}

// Helper functions to get environment variables with fallbacks
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return fallback
}

func getEnvAsDuration(key string, fallback time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return fallback
}
