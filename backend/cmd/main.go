package main

import (
	"context"
	"log"

	"github.com/abde1khaliq/aero/config"
	db "github.com/abde1khaliq/aero/internal/database"
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/router"
	"github.com/abde1khaliq/aero/internal/security"
	"github.com/abde1khaliq/aero/internal/utils"
)

func main() {
	config.Load()

	err := utils.CreateDir("uploads")
	if err != nil {
		log.Fatalf("Error occured during directory creation.")
	}

	ctx := context.Background()

	maker, err := security.NewJWTMaker([]byte(config.App.JWTSecret), "Aero")
	if err != nil {
		log.Fatalf("JWT maker error: %v", err)
	}

	pool, err := db.NewPool(ctx, config.App.DBUrl)
	if err != nil {
		log.Fatalf("Database error: %v", err)
	}
	defer pool.Close()

	queries := sqlc.New(pool)

	r := router.RouterSetup(queries, maker)

	if err := r.Run(":" + config.App.Port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
