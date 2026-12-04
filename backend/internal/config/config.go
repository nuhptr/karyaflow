package config

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
)

// Config holds runtime application configuration loaded from environment variables.
type Config struct {
	Port       string
	JWTSecret  string
	CORSOrigin string
	DataFile   string
}

// Load reads configuration from environment variables with safe defaults.
func Load() Config {
	port := getEnv("PORT", "8080")
	corsOrigin := getEnv("CORS_ORIGIN", "http://localhost:3000")
	dataFile := os.Getenv("DATA_FILE")
	jwtSecret := os.Getenv("JWT_SECRET")

	if jwtSecret == "" {
		jwtSecret = generateDevSecret()
		log.Println("WARNING: JWT_SECRET not set; generated ephemeral dev secret")
	}

	return Config{
		Port:       port,
		JWTSecret:  jwtSecret,
		CORSOrigin: corsOrigin,
		DataFile:   dataFile,
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func generateDevSecret() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "karyaflow-dev-fallback-secret-change-in-prod"
	}
	return hex.EncodeToString(buf)
}
