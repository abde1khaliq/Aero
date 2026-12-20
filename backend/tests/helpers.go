package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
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

func (a *TestApp) CreateAuthenticatedUser(t *testing.T) types.AuthUser {
	t.Helper()

	user := a.CreateTestUser(t)

	body, err := json.Marshal(map[string]string{"email": user.Email, "password": user.Password})
	if err != nil {
		t.Fatalf("marshal login body: %v", err)
	}

	w := a.MakeRequest(t, http.MethodPost, "/auth/jwt/create", body)
	if w.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", w.Code, w.Body.String())
	}

	var resp struct {
		Access string `json:"access_token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.Access == "" {
		t.Fatalf("no token in login response: %v %s", err, w.Body.String())
	}

	return types.AuthUser{User: user, Token: resp.Access}
}

func (a *TestApp) MakeAuthRequest(t *testing.T, token, method, path, contentType string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	a.Router.ServeHTTP(w, req)
	return w
}

func multipartImage(t *testing.T, field, filename string, data []byte) (body []byte, contentType string) {
	t.Helper()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	part, err := w.CreateFormFile(field, filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write image bytes: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	return buf.Bytes(), w.FormDataContentType()
}
