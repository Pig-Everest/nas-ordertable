package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort  string
	DBPath      string
	JWTSecret   string
	CORSOrigins string
}

func Load() *Config {
	return &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		DBPath:      getEnv("DB_PATH", "./data/ordertable.db"),
		JWTSecret:   getEnv("JWT_SECRET", "change-me-in-production-please"),
		CORSOrigins: getEnv("CORS_ORIGINS", "*"),
	}
}

func (c *Config) JWTAccessExpiry() int {
	return getEnvInt("JWT_ACCESS_EXPIRY", 900) // 15 minutes
}

func (c *Config) JWTRefreshExpiry() int {
	return getEnvInt("JWT_REFRESH_EXPIRY", 2592000) // 30 days
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
