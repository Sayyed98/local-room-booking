package main

import (
	"context"
	"log"

	"github.com/local-room-booking/booking-service/internal/auth"
	"github.com/local-room-booking/booking-service/internal/config"
	"github.com/local-room-booking/booking-service/internal/database"
	"github.com/local-room-booking/booking-service/internal/repository"
	"github.com/local-room-booking/booking-service/internal/server"
	"github.com/local-room-booking/booking-service/internal/service"
	"github.com/local-room-booking/booking-service/migrations"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := migrations.Apply(ctx, pool); err != nil {
		log.Fatal(err)
	}

	authManager := auth.NewManager(cfg.JWTSecret)
	roomService := service.NewBo(repository.NewPostgresRoomRepository(pool))
	if err := server.New(cfg, roomService, authManager).Run(); err != nil {
		log.Fatal(err)
	}
}
