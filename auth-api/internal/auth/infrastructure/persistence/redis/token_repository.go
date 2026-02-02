package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type TokenRepository struct {
	client *redis.Client
}

func NewTokenRepository(client *redis.Client) *TokenRepository {
	return &TokenRepository{
		client: client,
	}
}

// SaveSession guarda el access token y refresh token asociados al usuario
func (r *TokenRepository) SaveSession(ctx context.Context, userID string, accessToken string, refreshToken string, accessTTL time.Duration, refreshTTL time.Duration) error {
	pipe := r.client.Pipeline()

	// Guardar mapeo AccessToken -> UserID
	accessKey := fmt.Sprintf("access_token:%s", accessToken)
	pipe.Set(ctx, accessKey, userID, accessTTL)

	// Guardar mapeo RefreshToken -> UserID
	refreshKey := fmt.Sprintf("refresh_token:%s", refreshToken)
	pipe.Set(ctx, refreshKey, userID, refreshTTL)

	// Opcional: Guardar listado de tokens del usuario para poder invalidar todos (blacklist)
	// userSessionsKey := fmt.Sprintf("user_sessions:%s", userID)
	// pipe.SAdd(ctx, userSessionsKey, refreshToken)
	// pipe.Expire(ctx, userSessionsKey, refreshTTL) // Renovar TTL del set

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("error guardando sesión en redis: %w", err)
	}

	return nil
}

// GetUserIDByRefreshToken obtiene el ID de usuario dado un refresh token
func (r *TokenRepository) GetUserIDByRefreshToken(ctx context.Context, refreshToken string) (string, error) {
	key := fmt.Sprintf("refresh_token:%s", refreshToken)
	userID, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("refresh token no encontrado o expirado")
	} else if err != nil {
		return "", fmt.Errorf("error obteniendo token de redis: %w", err)
	}
	return userID, nil
}

// InvalidateRefreshToken elimina un refresh token (logout)
func (r *TokenRepository) InvalidateRefreshToken(ctx context.Context, refreshToken string) error {
	key := fmt.Sprintf("refresh_token:%s", refreshToken)
	return r.client.Del(ctx, key).Err()
}
