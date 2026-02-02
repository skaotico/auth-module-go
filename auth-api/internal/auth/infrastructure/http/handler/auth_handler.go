// ============================================================
// @file: auth_handler.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Manejador HTTP para autenticación y login.
// ============================================================
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/skaotico/auth-api/internal/auth/application/dto"
	"github.com/skaotico/auth-api/internal/auth/application/usecase"
	"github.com/skaotico/auth-api/internal/auth/domain/repository"
	"github.com/skaotico/auth-api/internal/auth/infrastructure/security/jwt"
)

type AuthHandler struct {
	loginUseCase *usecase.LoginUseCase
}

func NewAuthHandler(userRepo repository.UserRepository, tokenRepo repository.TokenRepository, jwtService jwt.JWTService) *AuthHandler {
	return &AuthHandler{
		loginUseCase: usecase.NewLoginUseCase(userRepo, tokenRepo, jwtService),
	}
}

// @Summary      Iniciar sesión de usuario
// @Description  Autentica un usuario con email y contraseña, retornando un token JWT.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginRequest true "Credenciales de usuario"
// @Success      200  {object}  dto.LoginResponse
// @Failure      400  {string}  string  "Solicitud incorrecta"
// @Failure      401  {string}  string  "Credenciales inválidas"
// @Router       /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var reqLogin dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&reqLogin); err != nil {
		writeJSONError(w, http.StatusBadRequest, "cuerpo de la petición inválido")
		return
	}

	resp, err := h.loginUseCase.Execute(reqLogin)
	if err != nil {
		writeJSONError(w, http.StatusUnauthorized, err.Error())
		return
	}

	json.NewEncoder(w).Encode(resp)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
