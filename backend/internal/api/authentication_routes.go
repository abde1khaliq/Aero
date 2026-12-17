package api

import (
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/security"
	"github.com/abde1khaliq/aero/internal/services"
	"github.com/gin-gonic/gin"
)

func AuthenticationRouter(r *gin.RouterGroup, q *sqlc.Queries, maker *security.Maker) {
	router := r.Group("/")
	{
		router.POST("/jwt/create", services.AuthenticateUser(q, maker))
	}
}
