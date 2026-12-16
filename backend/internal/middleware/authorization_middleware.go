package middleware

import (
	"net/http"
	"strings"

	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/security"
	"github.com/gin-gonic/gin"
)

func RequireAuthentication(q *sqlc.Queries, maker *security.Maker) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeaderToken := ctx.GetHeader("Authorization")
		if authHeaderToken == "" || !strings.HasPrefix(authHeaderToken, "Bearer ") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization key"})
			return
		}
		token := strings.TrimPrefix(authHeaderToken, "Bearer ")
		claims, err := maker.Verify(token)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		}
		ctx.Set("claims", claims)
		ctx.Next()
	}
}
