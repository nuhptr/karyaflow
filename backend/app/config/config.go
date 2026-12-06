package config

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
)

/**
 * Config holds runtime application configuration loaded from environment
 * variables for HTTP serving, authentication, CORS, and storage backends.
 */
type Config struct {
	Port          string
	JWTSecret     string
	CORSOrigin    string
	DataFile      string
	MongoURI      string
	MongoDatabase string
}

/**
 * Load reads runtime configuration from environment variables with safe
 * defaults when the server boots up.
 */
func Load() Config {
	loadDotEnv(".env", "backend/.env")

	port := getEnv("PORT", "8080")
	corsOrigin := getEnv("CORS_ORIGIN", "http://localhost:3000")
	dataFile := os.Getenv("DATA_FILE")
	mongoURI := os.Getenv("MONGODB_URI")
	mongoDatabase := getEnv("MONGODB_DATABASE", "karyaflow")
	jwtSecret := os.Getenv("JWT_SECRET")

	if jwtSecret == "" {
		jwtSecret = generateDevSecret()
		log.Println("WARNING: JWT_SECRET not set; generated ephemeral dev secret")
	}

	return Config{
		Port:          port,
		JWTSecret:     jwtSecret,
		CORSOrigin:    corsOrigin,
		DataFile:      dataFile,
		MongoURI:      mongoURI,
		MongoDatabase: mongoDatabase,
	}
}

/**
 * getEnv retrieves an environment variable or returns the fallback value
 * when the key is unset or empty.
 */
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

/**
 * generateDevSecret produces a cryptographically random 32-byte hex secret
 * for ephemeral local development when JWT_SECRET is omitted.
 */
func generateDevSecret() string {
	buffer := make([]byte, 32)

	if _, readError := rand.Read(buffer); readError != nil {
		return "karyaflow-dev-fallback-secret-change-in-prod"
	}

	return hex.EncodeToString(buffer)
}
