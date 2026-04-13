// ============================================================
// @file: refresh_token_request.go
// @author: Yosemar Andrade
// @date: 2026-02-05
// @description: Estructura de datos para la petición de refresco de token.
// ============================================================
package dto

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
