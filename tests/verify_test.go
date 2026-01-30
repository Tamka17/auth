package tests

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Tamka17/auth/internal/handler"
)

type mockVerifyService struct {
	shouldFail bool
}

func (m *mockVerifyService) ValidateCredentials(username, password string) (bool, error) {
	return false, nil
}

func (m *mockVerifyService) GenerateToken(username string) (string, error) {
	return "", nil
}

func (m *mockVerifyService) RefreshToken(token string) (string, error) {
	if m.shouldFail {
		return "", errors.New("token expired")
	}
	return "new-token", nil
}

func TestVerifyHandler_Success(t *testing.T) {
	mockService := &mockVerifyService{shouldFail: false}
	verifyHandler := handler.NewVerifyHandler(mockService)

	req := httptest.NewRequest("POST", "/verify", nil)
	req.Header.Set("Authorization", "Bearer valid-token")

	rr := httptest.NewRecorder()
	verifyHandler.Handle(rr, req)

	require.Equal(t, http.StatusOK, rr.Code, "expected status 200")
}

func TestVerifyHandler_InvalidToken(t *testing.T) {
	mockService := &mockVerifyService{shouldFail: true}
	verifyHandler := handler.NewVerifyHandler(mockService)

	req := httptest.NewRequest("POST", "/verify", nil)
	req.Header.Set("Authorization", "Bearer expired-token")

	rr := httptest.NewRecorder()
	verifyHandler.Handle(rr, req)

	require.Equal(t, http.StatusUnauthorized, rr.Code, "expected status 401")
}

func TestVerifyHandler_NoAuthHeader(t *testing.T) {
	mockService := &mockVerifyService{shouldFail: false}
	verifyHandler := handler.NewVerifyHandler(mockService)

	req := httptest.NewRequest("POST", "/verify", nil)

	rr := httptest.NewRecorder()
	verifyHandler.Handle(rr, req)

	require.Equal(t, http.StatusUnauthorized, rr.Code,
		"should return 401 for invalid credentials")
}
