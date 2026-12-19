package main

import (
	"context"
	"log"
	"os"

	"github.com/abde1khaliq/aero/config"
	db "github.com/abde1khaliq/aero/internal/database"
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/router"
	"github.com/abde1khaliq/aero/internal/security"
)

func main() {
	config.Load()

	wd, _ := os.Getwd()
	log.Printf("cwd=%s storage=%q", wd, config.App.StoragePath)

	uploadDir := config.App.StoragePath
	if uploadDir == "" {
		log.Fatal("STORAGE_FILE not set")
	}
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		log.Fatal(err)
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

	r := router.RouterSetup(queries, maker, uploadDir)

	if err := r.Run(":" + config.App.Port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
