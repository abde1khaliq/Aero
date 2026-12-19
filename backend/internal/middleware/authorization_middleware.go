package middleware

import (
	"net/http"
	"strings"

	"github.com/abde1khaliq/aero/internal/security"
	"github.com/gin-gonic/gin"
)

const userIDKey = "userID"

func RequireAuthentication(maker *security.Maker) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, ok := strings.CutPrefix(ctx.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization key"})
			return
		}

		claims, err := maker.Verify(token)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		ctx.Set(userIDKey, claims.UserID)
		ctx.Next()
	}
}

func UserID(ctx *gin.Context) int32 {
	return ctx.MustGet(userIDKey).(int32)
}
