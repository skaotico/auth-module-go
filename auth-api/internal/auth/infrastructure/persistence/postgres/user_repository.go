package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skaotico/auth-api/internal/auth/domain/entity"
	"github.com/skaotico/auth-api/internal/auth/domain/repository"
)

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) repository.UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) Save(ctx context.Context, user *entity.User) error {
	query := `
		INSERT INTO usuarios (correo, hash_contrasena)
		VALUES ($1, $2)
		ON CONFLICT (correo) DO UPDATE 
		SET hash_contrasena = EXCLUDED.hash_contrasena
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query, user.Email().Value(), user.HashedPassword()).Scan(&id)
	if err != nil {
		return err
	}

	user.SetID(strconv.FormatInt(id, 10))
	return nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `SELECT id, correo, hash_contrasena FROM usuarios WHERE correo = $1 AND esta_activo = TRUE`

	var id int64
	var emailStr, passwordHash string
	err := r.db.QueryRow(ctx, query, email).Scan(&id, &emailStr, &passwordHash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return entity.NewUser(strconv.FormatInt(id, 10), emailStr, passwordHash)
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*entity.User, error) {
	query := `SELECT id, correo, hash_contrasena FROM usuarios WHERE id = $1 AND esta_activo = TRUE`

	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}

	var emailStr, passwordHash string
	err = r.db.QueryRow(ctx, query, idInt).Scan(&idInt, &emailStr, &passwordHash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return entity.NewUser(strconv.FormatInt(idInt, 10), emailStr, passwordHash)
}
