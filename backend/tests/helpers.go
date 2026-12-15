package tests

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	db "github.com/abde1khaliq/aero/internal/database"
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/router"
	"github.com/abde1khaliq/aero/internal/security"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TestApp struct {
	Router http.Handler
	Pool   *pgxpool.Pool
}

func NewTestApp(t *testing.T) *TestApp {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	maker, err := security.NewJWTMaker([]byte("1DW90KA8DJ93J923J723H7SZCDWA"), "Aero")

	pool, err := db.NewPool(ctx, "postgresql://postgres:zARrUaKBHxmCcFUIPlcJxpYXvjHfGDPG@altaria.proxy.rlwy.net:24677/railway")
	if err != nil {
		t.Fatalf("Database connection failed %v", err.Error())
	}

	return &TestApp{
		Router: router.RouterSetup(sqlc.New(pool), maker),
		Pool:   pool,
	}
}

func (a *TestApp) MakeRequest(t *testing.T, method, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	a.Router.ServeHTTP(w, req)
	return w
}
