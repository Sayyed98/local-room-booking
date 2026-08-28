package config

import "os"

const (
	defaultPort        = "8081"
	defaultDatabaseURL = "postgres://room_booking:room_booking_password@localhost:5432/room_booking?sslmode=disable"
	defaultJWTSecret   = "development-only-secret-change-me"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
}

func Load() Config {
	return Config{
		Port:        valueOrDefault("PORT", defaultPort),
		DatabaseURL: valueOrDefault("DATABASE_URL", defaultDatabaseURL),
		JWTSecret:   valueOrDefault("JWT_SECRET", defaultJWTSecret),
	}
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
