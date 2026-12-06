package router

import (
	"github.com/abde1khaliq/aero/internal/api"
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func RouterSetup(q *sqlc.Queries) *gin.Engine {
	conf := cors.DefaultConfig()
	conf.AllowOrigins = []string{"http://localhost:3000"}
	conf.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	conf.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	conf.AllowCredentials = true

	router := gin.Default()
	router.Use(cors.New(conf))

	apiGroup := router.Group("/api/v1")
	api.UserRouter(apiGroup, q)

	return router
}
