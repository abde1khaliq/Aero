package services

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/middleware"
	"github.com/abde1khaliq/aero/internal/types"
	"github.com/abde1khaliq/aero/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

const maxUpload = 10 << 20

func UploadImage(q *sqlc.Queries, uploadDir string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID := middleware.UserID(ctx)

		ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxUpload)

		fh, err := ctx.FormFile("image")
		if err != nil {
			var mbe *http.MaxBytesError
			if errors.As(err, &mbe) {
				ctx.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "uploaded image is too large."})
				return
			}
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "missing image."})
			return
		}

		file, err := fh.Open()
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "an error has occured."})
		}
		defer file.Close()

		head := make([]byte, 512)
		n, err := io.ReadFull(file, head)
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "unreadable file"})
			return
		}
		ext, ok := map[string]string{
			"image/jpeg": ".jpg",
			"image/png":  ".png",
			"image/webp": ".webp",
		}[http.DetectContentType(head[:n])]
		if !ok {
			ctx.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "unsupported type"})
			return
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "an error has occured."})
			return
		}

		key := rand.Text() + ext
		if err := utils.SaveImage(uploadDir, key, file); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "could not store image"})
			return
		}

		image, err := q.CreateImage(ctx.Request.Context(), sqlc.CreateImageParams{
			StorageKey: key,
			UserID:     userID,
		})

		if err != nil {
			_ = utils.RemoveImage(uploadDir, key)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "could not store image"})
			return
		}

		ctx.JSON(http.StatusCreated, image)
	}
}

func GetImage(q *sqlc.Queries, uploadDir string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID := middleware.UserID(ctx)
		image_id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

		image, err := q.GetImageByIDAndUser(ctx.Request.Context(), sqlc.GetImageByIDAndUserParams{
			ID:     int32(image_id),
			UserID: userID,
		})
		if err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "image not found."})
		}

		ctx.File(filepath.Join(uploadDir, image.StorageKey))
	}
}

func GetUserImages(q *sqlc.Queries) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID := middleware.UserID(ctx)

		rows, err := q.GetImagesForUser(ctx.Request.Context(), userID)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "an error has occured while fetching images."})
		}

		images := make([]types.Image, 0, len(rows))
		for _, r := range rows {
			images = append(images, types.Image{
				ID:  r.ID,
				URL: fmt.Sprintf("/api/v1/images/%d", r.ID),
			})
		}

		ctx.JSON(http.StatusOK, images)
	}
}

func DeleteImage(q *sqlc.Queries, uploadDir string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
		if err != nil {
			ctx.AbortWithStatus(http.StatusNotFound)
			return
		}

		key, err := q.DeleteImageByIDAndUser(ctx.Request.Context(), sqlc.DeleteImageByIDAndUserParams{
			ID:     int32(id),
			UserID: middleware.UserID(ctx),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				ctx.AbortWithStatus(http.StatusNotFound)
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete image"})
			return
		}

		if err := utils.RemoveImage(uploadDir, key); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("remove image file %q: %v", key, err)
		}

		ctx.Status(http.StatusNoContent)
	}
}
