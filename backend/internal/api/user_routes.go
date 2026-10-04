package api

import (
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/services"
	"github.com/gin-gonic/gin"
)

func UserRoutes(router *gin.RouterGroup, queries *sqlc.Queries) {
	users := router.Group("/users")
	{
		users.POST("/register", services.RegisterUser(queries))
		users.POST("/login", services.LoginUser(queries))
		users.POST("/refresh", services.RefreshToken(queries))
		users.POST("/forgot-password", services.ForgotPassword(queries))
		users.POST("/reset-password", services.ResetPassword(queries))
	}
}
