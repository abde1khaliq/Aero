package tests

import (
	"net/http"
	"testing"
)

var tinyPNG = []byte{
	0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A,
	0, 0, 0, 0x0D, 'I', 'H', 'D', 'R', 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0,
}

func TestUserUploadImage_WithValidImage(t *testing.T) {
	app := NewTestApp(t)
	u := app.CreateAuthenticatedUser(t)

	body, ct := multipartImage(t, "image", "cat.png", tinyPNG)
	w := app.MakeAuthRequest(t, u.Token, http.MethodPost, "/api/v1/images/", ct, body)

	if w.Code != http.StatusCreated {
		t.Fatalf("got %d: %s", w.Code, w.Body.String())
	}
}

func TestUserUploadImage_WithInvalidContent(t *testing.T) {
	app := NewTestApp(t)
	u := app.CreateAuthenticatedUser(t)

	body, ct := multipartImage(t, "image", "cat.png", []byte("this is not an image"))
	w := app.MakeAuthRequest(t, u.Token, http.MethodPost, "/api/v1/images/", ct, body)

	if w.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("want 415, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUserUploadImage_WithWrongFieldName(t *testing.T) {
	app := NewTestApp(t)
	u := app.CreateAuthenticatedUser(t)

	body, ct := multipartImage(t, "file", "cat.png", tinyPNG)
	w := app.MakeAuthRequest(t, u.Token, http.MethodPost, "/api/v1/images/", ct, body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}
