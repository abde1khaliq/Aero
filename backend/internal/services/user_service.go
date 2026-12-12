package services

import (
	"errors"
	"net/http"

	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/security"
	utils "github.com/abde1khaliq/aero/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

type registerRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func CreateUser(q *sqlc.Queries) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var payload registerRequest

		if err := ctx.ShouldBindJSON(&payload); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Incorrect email or password."})
			return
		}

		hash, err := security.HashPassword(payload.Password)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create a user, try again another time."})
			return
		}

		if len(payload.Username) < 8 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Username has to be a minimum of 8 characters."})
			return
		}

		if len(payload.Password) < 8 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Password has to be a minimum of 8 characters."})
			return
		}

		if !utils.IsValidEmail(payload.Email) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Email format is incorrect."})
			return
		}

		user, err := q.CreateUser(ctx.Request.Context(), sqlc.CreateUserParams{
			Username: payload.Username,
			Email:    payload.Email,
			Password: string(hash),
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				ctx.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		user.Password = ""
		ctx.JSON(http.StatusCreated, user)

	}
}
