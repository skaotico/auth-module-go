// ============================================================
// @file: jwt_service.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Implementación del servicio JWT.
// ============================================================
package jwt

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/skaotico/auth-api/internal/auth/domain/exception"
	"github.com/skaotico/auth-api/internal/auth/domain/service"
)

type jwtService struct {
	secret     string
	exp        time.Duration
	refreshExp time.Duration
}

func NewJWTService(secret string) service.TokenService {
	exp := time.Hour * 1
	refreshExp := time.Hour * 24 * 7
	return &jwtService{
		secret:     secret,
		exp:        exp,
		refreshExp: refreshExp,
	}
}

func (s *jwtService) GenerateToken(ctx context.Context, userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(s.exp).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.secret))
	if err != nil {
		return "", err
	}

	return signed, nil
}

func (s *jwtService) GenerateRefreshToken(ctx context.Context, userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"type":    "refresh",
		"exp":     time.Now().Add(s.refreshExp).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.secret))
	if err != nil {
		return "", err
	}

	return signed, nil
}

func (s *jwtService) GetAccessExpiration() time.Duration {
	return s.exp
}

func (s *jwtService) GetRefreshExpiration() time.Duration {
	return s.refreshExp
}

func (s *jwtService) ValidateToken(ctx context.Context, tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma inválido")
		}
		return []byte(s.secret), nil
	})

	if err != nil || !token.Valid {
		return "", exception.ErrTokenInvalid
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["user_id"] == nil {
		return "", exception.ErrTokenInvalid
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return "", exception.ErrTokenInvalid
	}

	return userID, nil
}
