package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	JWTSecret        string
	JWTRefreshSecret string
	DBUrl            string
	StoragePath      string
}

var App Config

func Load() {
	if err := godotenv.Load(); err != nil {
		wd, _ := os.Getwd()
		log.Printf("godotenv: %v (cwd: %s)", err, wd)
	}

	App = Config{
		Port:             getEnv("PORT", "8080"),
		JWTSecret:        getEnv("JWT_SECRET", ""),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", ""),
		DBUrl:            getEnv("DBUrl", ""),
		StoragePath:      getEnv("STORAGE_PATH", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
