package router

import (
	"github.com/abde1khaliq/aero/internal/api"
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/security"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func RouterSetup(q *sqlc.Queries, maker *security.Maker, dir string) *gin.Engine {
	conf := cors.DefaultConfig()
	conf.AllowOrigins = []string{"http://localhost:3000"}
	conf.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	conf.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	conf.AllowCredentials = true

	router := gin.Default()
	router.Use(cors.New(conf))

	authGroup := router.Group("/auth")
	{
		api.AuthenticationRouter(authGroup, q, maker)
	}

	apiGroup := router.Group("/api/v1")
	{
		api.UserRouter(apiGroup, q, maker)
		api.ImageRouter(apiGroup, q, maker, dir)
	}

	return router
}
