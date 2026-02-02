// ============================================================
// @file: user_repository.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Interfaz del repositorio de usuarios.
// ============================================================
package repository

import (
	"context"

	"github.com/skaotico/auth-api/internal/auth/domain/entity"
)

type UserRepository interface {
	Save(ctx context.Context, user *entity.User) error
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	FindByID(ctx context.Context, id string) (*entity.User, error)
	FindByEmailAndPassword(ctx context.Context, email, password string) (*entity.User, error)
}
