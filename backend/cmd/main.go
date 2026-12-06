package main

import (
	"context"
	"log"

	"github.com/abde1khaliq/aero/config"
	db "github.com/abde1khaliq/aero/internal/database"
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/router"
)

func main() {
	config.Load()

	ctx := context.Background()

	pool, err := db.NewPool(ctx, config.App.DBUrl)
	if err != nil {
		log.Fatalf("Database error: %v", err)
	}
	defer pool.Close()

	queries := sqlc.New(pool)

	router := router.RouterSetup(queries)

	if err := router.Run(":" + config.App.Port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
