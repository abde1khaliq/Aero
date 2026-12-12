package services

import (
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/gin-gonic/gin"
)

type AuthenticationRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func AuthenticateUser(q *sqlc.Queries) gin.HandlerFunc {
	return func(ctx *gin.Context) {

	}
}
