package tests

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Tamka17/auth/internal/handler"
)

type mockUserService struct{}

func (m *mockUserService) ValidateCredentials(username, password string) (bool, error) {
	if username == "testuser" && password == "testpass" {
		return true, nil
	}
	return false, nil
}

func (m *mockUserService) GenerateToken(username string) (string, error) {
	return "mock-token", nil
}

func (m *mockUserService) RefreshToken(token string) (string, error) {
	return "", nil
}

func TestLoginHandler_Success(t *testing.T) {
	mockService := &mockUserService{}
	loginHandler := handler.NewLoginHandler(mockService)

	req := httptest.NewRequest("POST", "/login", nil)
	req.Header.Set("Authorization", "Basic "+basicAuth("testuser", "testpass"))

	rr := httptest.NewRecorder()
	loginHandler.Handle(rr, req)

	require.Equal(t, http.StatusOK, rr.Code, "expected status 200")

	authHeader := rr.Header().Get("Authorization")
	require.True(t, strings.HasPrefix(authHeader, "Bearer "),
		"expected Bearer token, got %v", authHeader)
}

func TestLoginHandler_InvalidAuth(t *testing.T) {
	mockService := &mockUserService{}
	loginHandler := handler.NewLoginHandler(mockService)

	req := httptest.NewRequest("POST", "/login", nil)
	req.Header.Set("Authorization", "Bearer token")

	rr := httptest.NewRecorder()
	loginHandler.Handle(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code, "expected status 400")
}

func basicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}
