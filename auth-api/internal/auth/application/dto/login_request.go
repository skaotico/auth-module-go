// ============================================================
// @file: login_request.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Estructura de datos para la solicitud de inicio de sesión.
// ============================================================
package dto

type LoginRequest struct {
	Email    string `json:"email" example:"admin@test.com"`
	Password string `json:"password" example:"12345678"`
}
