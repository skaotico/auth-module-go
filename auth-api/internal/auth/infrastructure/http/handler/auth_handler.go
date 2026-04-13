package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/skaotico/auth-api/internal/auth/application/dto"
	"github.com/skaotico/auth-api/internal/auth/application/usecase"
	"github.com/skaotico/auth-api/internal/auth/domain/exception"
)

type AuthHandler struct {
	loginUseCase        *usecase.LoginUseCase
	refreshTokenUseCase *usecase.RefreshTokenUseCase
}

func NewAuthHandler(loginUC *usecase.LoginUseCase, refreshUC *usecase.RefreshTokenUseCase) *AuthHandler {
	return &AuthHandler{
		loginUseCase:        loginUC,
		refreshTokenUseCase: refreshUC,
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var reqLogin dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&reqLogin); err != nil {
		h.errorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.loginUseCase.Execute(r.Context(), reqLogin)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.setRefreshCookie(w, resp.RefreshToken)
	h.jsonResponse(w, http.StatusOK, resp)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		h.errorResponse(w, http.StatusUnauthorized, "refresh token not found")
		return
	}

	resp, err := h.refreshTokenUseCase.Execute(r.Context(), dto.RefreshTokenRequest{RefreshToken: cookie.Value})
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.setRefreshCookie(w, resp.RefreshToken)
	resp.RefreshToken = "" // Hide refresh token in JSON response if using cookies
	h.jsonResponse(w, http.StatusOK, resp)
}

func (h *AuthHandler) setRefreshCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // Set to true in production
		SameSite: http.SameSiteStrictMode,
		MaxAge:   3600 * 24 * 7,
	})
}

func (h *AuthHandler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, exception.ErrInvalidCredentials):
		h.errorResponse(w, http.StatusUnauthorized, "invalid credentials")
	case errors.Is(err, exception.ErrTokenInvalid):
		h.errorResponse(w, http.StatusUnauthorized, "invalid or expired token")
	case errors.Is(err, exception.ErrUserNotFound):
		h.errorResponse(w, http.StatusNotFound, "user not found")
	default:
		h.errorResponse(w, http.StatusInternalServerError, "internal server error")
	}
}

func (h *AuthHandler) jsonResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *AuthHandler) errorResponse(w http.ResponseWriter, status int, message string) {
	h.jsonResponse(w, status, map[string]string{"error": message})
}
