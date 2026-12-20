package tests

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestAuthenticateUser_WithValidData(t *testing.T) {
	app := NewTestApp(t)
	u := app.CreateTestUser(t)

	body, err := json.Marshal(map[string]string{"email": u.Email, "password": u.Password})
	if err != nil {
		t.Fatal(err)
	}

	res := app.MakeRequest(t, http.MethodPost, "/auth/jwt/create", body)
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", res.Code, res.Body.String())
	}
}

func TestAuthenticateUser_WithInvalidEmailOrPassword(t *testing.T) {
	app := NewTestApp(t)
	_ = app.CreateTestUser(t)

	body, err := json.Marshal(map[string]string{"email": "testuser@gmail.com", "password": "9109idw09iaw"})
	if err != nil {
		t.Fatal(err)
	}

	res := app.MakeRequest(t, http.MethodPost, "/auth/jwt/create", body)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected 200, got %d: %s", res.Code, res.Body.String())
	}
}

func TestAuthenticateUser_WithInvalidData(t *testing.T) {
	app := NewTestApp(t)
	u := app.CreateTestUser(t)

	body, err := json.Marshal(map[string]string{"emai": u.Email, "passwd": u.Password})
	if err != nil {
		t.Fatal(err)
	}

	res := app.MakeRequest(t, http.MethodPost, "/auth/jwt/create", body)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 200, got %d: %s", res.Code, res.Body.String())
	}
}
