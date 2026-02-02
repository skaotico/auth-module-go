package repository

import (
	"context"
	"time"
)

type TokenRepository interface {
	SaveSession(ctx context.Context, userID string, accessToken string, refreshToken string, accessTTL time.Duration, refreshTTL time.Duration) error
	GetUserIDByRefreshToken(ctx context.Context, refreshToken string) (string, error)
	InvalidateRefreshToken(ctx context.Context, refreshToken string) error
}
