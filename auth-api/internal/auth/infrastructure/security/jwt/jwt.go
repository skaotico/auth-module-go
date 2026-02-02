// ============================================================
// @file: jwt.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Interfaz para el servicio JWT.
// ============================================================
package jwt

import "time"

type JWTService interface {
	GenerateToken(userID string) (string, error)
	GenerateRefreshToken(userID string) (string, error)
	ValidateToken(token string) (string, error)
	GetAccessExpiration() time.Duration
	GetRefreshExpiration() time.Duration
}
