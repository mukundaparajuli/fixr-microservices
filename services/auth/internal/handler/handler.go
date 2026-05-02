package handler

import (
	"encoding/json"
	"net/http"

	"github.com/mukundaparajuli/fixr/auth/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// DTOs
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// LOGIN
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	res, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(res)
}

// LOGOUT
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// typically from auth middleware context
	http.Error(w, "not implemented", http.StatusOK)
}

// REFRESH TOKEN
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	res, err := h.authService.RefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(res)
}

// FORGOT PASSWORD
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusOK)
}

// RESET PASSWORD
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusOK)
}
