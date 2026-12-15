package services

import (
	"errors"
	"log"
	"net/http"

	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/security"
	"github.com/abde1khaliq/aero/internal/types"
	utils "github.com/abde1khaliq/aero/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func CreateUser(q *sqlc.Queries) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req types.RegisterRequest

		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Incorrect email or password."})
			return
		}

		hash, err := security.HashPassword(req.Password)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create a user, try again another time."})
			return
		}

		if len(req.Username) < 8 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Username has to be a minimum of 8 characters."})
			return
		}

		if len(req.Password) < 8 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Password has to be a minimum of 8 characters."})
			return
		}

		if !utils.IsValidEmail(req.Email) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Email format is incorrect."})
			return
		}

		_, err = q.GetUserByEmail(ctx.Request.Context(), req.Email)
		if err == nil {
			ctx.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
			return
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("get user by email: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		user, err := q.CreateUser(ctx.Request.Context(), sqlc.CreateUserParams{
			Username: req.Username,
			Email:    req.Email,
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
