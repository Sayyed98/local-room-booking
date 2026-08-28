package main

import (
	"context"
	"log"

	"github.com/local-room-booking/user-service/internal/auth"
	"github.com/local-room-booking/user-service/internal/config"
	"github.com/local-room-booking/user-service/internal/database"
	"github.com/local-room-booking/user-service/internal/repository"
	"github.com/local-room-booking/user-service/internal/server"
	"github.com/local-room-booking/user-service/internal/service"
	"github.com/local-room-booking/user-service/migrations"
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

	repository := repository.NewPostgresUserRepository(pool)
	authManager := auth.NewManager(cfg.JWTSecret)
	userService := service.NewUserService(repository, authManager)
	if err := server.New(cfg, userService, authManager).Run(); err != nil {
		log.Fatal(err)
	}
}
