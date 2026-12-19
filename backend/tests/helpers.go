package tests

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	db "github.com/abde1khaliq/aero/internal/database"
	"github.com/abde1khaliq/aero/internal/database/sqlc"
	"github.com/abde1khaliq/aero/internal/router"
	"github.com/abde1khaliq/aero/internal/security"
	"github.com/abde1khaliq/aero/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TestApp struct {
	Router http.Handler
	Pool   *pgxpool.Pool
}

func NewTestApp(t *testing.T) *TestApp {
	t.Helper()

	uploadDir := t.TempDir()

	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	maker, err := security.NewJWTMaker([]byte("DPXrCXwZjPdEUf8EUHmvmZPREb91Nw+VkQY/+wmPAUw="), "Aero-test")
	if err != nil {
		t.Fatalf("create jwt maker: %v", err)
	}
	pool, err := db.NewPool(ctx, "postgresql://postgres:zARrUaKBHxmCcFUIPlcJxpYXvjHfGDPG@altaria.proxy.rlwy.net:24677/railway")
	if err != nil {
		t.Fatalf("Database connection failed %v", err.Error())
	}

	return &TestApp{
		Router: router.RouterSetup(sqlc.New(pool), maker, uploadDir),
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

func (a *TestApp) CreateTestUser(t *testing.T) types.User {
	t.Helper()

	q := sqlc.New(a.Pool)

	email := fmt.Sprintf("test-%s@example.com", uuid.NewString())
	password := "testuserpassword"

	hash, err := security.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user, err := q.CreateUser(context.Background(), sqlc.CreateUserParams{
		Email:    email,
		Password: hash,
	})
	if err != nil {
		t.Fatalf("create test user: %v", err)
	}

	t.Cleanup(func() {
		if err := q.DeleteUser(context.Background(), user.ID); err != nil {
			t.Errorf("delete test user: %v", err)
		}
	})

	return types.User{ID: user.ID, Email: email, Password: password}
}
