package services

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/security"
	"github.com/abde1khaliq/aero/internal/types"
	"github.com/gin-gonic/gin"
)

func AuthenticateUser(q *sqlc.Queries, maker *security.Maker) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req types.AuthenticationRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		user, err := q.GetUserByEmail(ctx.Request.Context(), req.Email)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Incorrect email."})
			return
		}

		if !security.CheckPassword(req.Password, user.Password) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "incorrect email or password"})
			return
		}

		accessToken, _, err := maker.Create(strconv.Itoa(int(user.ID)), user.Email, 15*time.Minute)
		if err != nil {
			log.Printf("create token: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"access_token": accessToken,
		})
	}
}
