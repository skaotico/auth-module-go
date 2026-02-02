// ============================================================
// @file: register_request.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Estructura de datos para la solicitud de registro.
// ============================================================
package dto

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
