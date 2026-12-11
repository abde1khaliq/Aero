package tests

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestUserRegistrationWithValidData(t *testing.T) {
	app := NewTestApp(t)

	body, err := json.Marshal(map[string]string{
		"username": "testuser",
		"email":    "testuser@gmail.com",
		"password": "testuser",
	})
	if err != nil {
		t.Fatalf("Error occured in the TestUserRegistrationWithValidData unit test.")
	}

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)

	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", res.Code, res.Body.String())
	}
}

func TestUserRegistrationWithInvalidData(t *testing.T) {
	app := NewTestApp(t)

	body, err := json.Marshal(map[string]string{
		"username": "",
		"email":    "",
		"password": "",
	})
	if err != nil {
		t.Fatalf("An error occured in TestUserRegistrationWithInvalidData unit test.")
	}

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", res.Code, res.Body.String())
	}
}

func TestUserRegistrationWithInvalidEmail(t *testing.T) {
	app := NewTestApp(t)

	body, err := json.Marshal(map[string]string{
		"username": "testuser",
		"email":    "testuseremail",
		"password": "testuserpassword",
	})
	if err != nil {
		t.Fatalf("An error occured in TestUserRegistrationWithInvalidData unit test.")
	}

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", res.Code, res.Body.String())
	}
}

func TestUserRegistrationWithInvalidPassword(t *testing.T) {
	app := NewTestApp(t)

	body, err := json.Marshal(map[string]string{
		"username": "testuser",
		"email":    "testuseremail",
		"password": "lol",
	})
	if err != nil {
		t.Fatalf("An error occured in TestUserRegistrationWithInvalidData unit test.")
	}

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", res.Code, res.Body.String())
	}
}

func TestUserRegistrationWithInvalidUsername(t *testing.T) {
	app := NewTestApp(t)

	body, err := json.Marshal(map[string]string{
		"username": "d",
		"email":    "testuseremail",
		"password": "testuserpassword",
	})
	if err != nil {
		t.Fatalf("An error occured in TestUserRegistrationWithInvalidData unit test.")
	}

	res := app.MakeRequest(t, http.MethodPost, "/api/v1/users/", body)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", res.Code, res.Body.String())
	}
}
