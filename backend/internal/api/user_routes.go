package api

import (
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/services"
	"github.com/gin-gonic/gin"
)

func UserRouter(router *gin.RouterGroup, q *sqlc.Queries) {
	users := router.Group("/users")
	{
		users.POST("/", services.CreateUser(q))
	}
}
