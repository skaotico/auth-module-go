package service

import (
	"context"
	"time"
)

type TokenService interface {
	GenerateToken(ctx context.Context, userID string) (string, error)
	GenerateRefreshToken(ctx context.Context, userID string) (string, error)
	ValidateToken(ctx context.Context, token string) (string, error)
	GetAccessExpiration() time.Duration
	GetRefreshExpiration() time.Duration
}
