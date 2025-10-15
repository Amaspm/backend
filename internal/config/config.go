package config

import "os"

type Config struct {
	DatabaseURL string
	APIUrl      string
	JWTSecret   string
	Port        string
}

func Load() *Config {
	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres123@db:5432/om?sslmode=disable"),
		APIUrl:      getEnv("API_URL", "http://localhost:8000"),
		JWTSecret:   getEnv("JWT_SECRET", "your-secret-key-here"),
		Port:        getEnv("PORT", "8000"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}