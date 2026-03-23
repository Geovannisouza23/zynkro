package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv       string
	Port         string
	JWTSecret    string
	JWTIssuer    string
	JWTTTLHours  int
	DatabaseHost string
	DatabasePort string
	DatabaseUser string
	DatabasePass string
	DatabaseName string
	DatabaseSSL  string
	FrontendURL  string
}

func Load() Config {
	_ = godotenv.Load()

	jwtTTLHours, err := strconv.Atoi(getEnv("JWT_TTL_HOURS", "24"))
	if err != nil {
		jwtTTLHours = 24
	}

	return Config{
		AppEnv:       getEnv("APP_ENV", "development"),
		Port:         getEnv("PORT", "8080"),
		JWTSecret:    getEnv("JWT_SECRET", "dev-secret-change-me"),
		JWTIssuer:    getEnv("JWT_ISSUER", "zynkro-tech"),
		JWTTTLHours:  jwtTTLHours,
		DatabaseHost: getEnv("DB_HOST", "localhost"),
		DatabasePort: getEnv("DB_PORT", "5432"),
		DatabaseUser: getEnv("DB_USER", "postgres"),
		DatabasePass: getEnv("DB_PASSWORD", "postgres"),
		DatabaseName: getEnv("DB_NAME", "zynkro"),
		DatabaseSSL:  getEnv("DB_SSLMODE", "disable"),
		FrontendURL:  getEnv("FRONTEND_URL", "http://localhost:3000"),
	}
}

func (c Config) JWTTTL() time.Duration {
	return time.Duration(c.JWTTTLHours) * time.Hour
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
