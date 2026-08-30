package config

import "os"

type Config struct {
	Port           string
	DatabaseURL    string
	RedisURL       string
	RoomServiceURL string
	JWTSecret      string
}

func Load() Config {
	return Config{
		Port:           valueOrDefault("PORT", "8083"),
		DatabaseURL:    valueOrDefault("DATABASE_URL", "postgres://room_booking:room_booking_password@localhost:5432/room_booking?sslmode=disable"),
		RedisURL:       valueOrDefault("REDIS_URL", "redis://localhost:6379/0"),
		RoomServiceURL: valueOrDefault("ROOM_SERVICE_URL", "http://localhost:8082"),
		JWTSecret:      valueOrDefault("JWT_SECRET", "development-only-secret-change-me"),
	}
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" { return value }
	return fallback
}
