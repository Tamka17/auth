package service

import (
	"encoding/json"
	"log"
	"net/http"
)

type LoginHandler struct {
	userService UserService
}

func NewLoginHandler(userService UserService) *LoginHandler {
	return &LoginHandler{
		userService: userService,
	}
}

type LoginResponse struct {
	Message   string `json:"message"`
	TokenType string `json:"token_type"`
}

func (h *LoginHandler) Handle(w http.ResponseWriter, r *http.Request) {
	username, password, ok := r.BasicAuth()
	if !ok {
		w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(w, "Authorization header required", http.StatusUnauthorized)
		return
	}

	valid, err := h.userService.ValidateCredentials(username, password)
	if err != nil || !valid {
		w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	token, err := h.userService.GenerateToken(username)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Authorization", "Bearer "+token)

	w.WriteHeader(http.StatusOK)
	response := LoginResponse{
		Message:   "Login successful",
		TokenType: "Bearer",
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
		return
	}
}
