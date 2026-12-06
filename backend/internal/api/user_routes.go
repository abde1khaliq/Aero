package api

import (
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/services"
	"github.com/gin-gonic/gin"
)

func UserRouter(router *gin.RouterGroup, q *sqlc.Queries) {
	router.Group("/users")
	{
		router.POST("/users", services.CreateUser(q))
	}
}
