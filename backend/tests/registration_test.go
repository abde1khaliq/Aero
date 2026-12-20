package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/abde1khaliq/aero/internal/database/sqlc"
)

func TestUserRegistration_WithValidData(t *testing.T) {
	app := NewTestApp(t)
	q := sqlc.New(app.Pool)

	body, err := json.Marshal(map[string]string{
		"username": "testuser",
		"email":    "testuser@gmail.com",
		"password": "testuserpassword",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := q.DeleteUserByEmail(context.Background(), "testuser@gmail.com"); err != nil {
			t.Errorf("delete test user: %v", err)
		}
	})

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)
	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", res.Code, res.Body.String())
	}
}

func TestUserRegistration_WithInvalidData(t *testing.T) {
	app := NewTestApp(t)

	body, err := json.Marshal(map[string]string{
		"username": "",
		"email":    "",
		"password": "",
	})
	if err != nil {
		t.Fatalf("An error occured in TestUserRegistration_WithInvalidData unit test.")
	}

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", res.Code, res.Body.String())
	}
}

func TestUserRegistration_WithInvalidEmail(t *testing.T) {
	app := NewTestApp(t)

	body, err := json.Marshal(map[string]string{
		"username": "testuser",
		"email":    "testuseremail",
		"password": "testuserpassword",
	})
	if err != nil {
		t.Fatalf("An error occured in TestUserRegistration_WithInvalidData unit test.")
	}

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", res.Code, res.Body.String())
	}
}

func TestUserRegistration_WithInvalidPassword(t *testing.T) {
	app := NewTestApp(t)

	body, err := json.Marshal(map[string]string{
		"username": "testuser",
		"email":    "testuseremail",
		"password": "lol",
	})
	if err != nil {
		t.Fatalf("An error occured in TestUserRegistration_WithInvalidData unit test.")
	}

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", res.Code, res.Body.String())
	}
}

func TestUserRegistration_WithInvalidUsername(t *testing.T) {
	app := NewTestApp(t)

	body, err := json.Marshal(map[string]string{
		"username": "d",
		"email":    "testuseremail",
		"password": "testuserpassword",
	})
	if err != nil {
		t.Fatalf("An error occured in TestUserRegistration_WithInvalidData unit test.")
	}

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", res.Code, res.Body.String())
	}
}
