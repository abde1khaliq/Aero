package api

import (
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/middleware"
	"github.com/abde1khaliq/aero/internal/security"
	"github.com/abde1khaliq/aero/internal/services"
	"github.com/gin-gonic/gin"
)

func ImageRouter(r *gin.RouterGroup, q *sqlc.Queries, maker *security.Maker, dir string) {
	router := r.Group("/images")
	router.Use(middleware.RequireAuthentication(maker))
	{
		router.POST("", services.UploadImage(q, dir))
		router.GET("", services.GetUserImages(q))
		router.GET("/:id", services.GetImage(q, dir))
		router.DELETE("/:id", services.DeleteImage(q, dir))
	}
}
