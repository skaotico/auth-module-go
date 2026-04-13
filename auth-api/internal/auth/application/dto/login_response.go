// ============================================================
// @file: login_response.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Estructura de datos para la respuesta de inicio de sesión.
// ============================================================
package dto

type LoginResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"-"` // No se incluye en el JSON
}
