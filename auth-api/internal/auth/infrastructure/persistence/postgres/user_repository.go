// ============================================================
// @file: user_repository.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Implementación del repositorio de usuarios para PostgreSQL.
// ============================================================
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skaotico/auth-api/internal/auth/domain/entity"
	"github.com/skaotico/auth-api/internal/auth/domain/repository"
	"golang.org/x/crypto/bcrypt"
)

type userRepository struct {
	db         *pgxpool.Pool
	bcryptCost int
}

func NewUserRepository(db *pgxpool.Pool, cost int) repository.UserRepository {

	if cost < bcrypt.MinCost {
		cost = bcrypt.DefaultCost
	}
	return &userRepository{
		db:         db,
		bcryptCost: cost,
	}
}

func (r *userRepository) Save(ctx context.Context, user *entity.User) error {

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.HashContrasena().Value()), r.bcryptCost)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO usuarios (correo, hash_contrasena)
		VALUES ($1, $2)
		ON CONFLICT (correo) DO UPDATE 
		SET hash_contrasena = EXCLUDED.hash_contrasena
		RETURNING id
	`
	var id int64
	err = r.db.QueryRow(ctx, query, user.Correo().Value(), string(hashedPassword)).Scan(&id)
	if err != nil {
		return err
	}

	user.SetID(string(rune(id)))
	return nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `SELECT id, email, password_hash FROM users WHERE email = $1 AND is_active = TRUE`

	var id int64
	var emailStr, passwordHash string
	err := r.db.QueryRow(ctx, query, email).Scan(&id, &emailStr, &passwordHash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	user, err := entity.NewUser(emailStr, passwordHash)
	if err != nil {
		return nil, err
	}
	user.SetID(string(rune(id)))

	return user, nil
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*entity.User, error) {
	query := `SELECT id, email, password_hash FROM users WHERE id = $1 AND is_active = TRUE`

	var idInt int64
	var emailStr, passwordHash string
	err := r.db.QueryRow(ctx, query, id).Scan(&idInt, &emailStr, &passwordHash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	user, err := entity.NewUser(emailStr, passwordHash)
	if err != nil {
		return nil, err
	}
	user.SetID(string(rune(idInt)))

	return user, nil
}

func (r *userRepository) FindByEmailAndPassword(ctx context.Context, correo, password string) (*entity.User, error) {

	query := `SELECT id, correo, hash_contrasena FROM usuarios WHERE correo = $1 AND esta_activo = TRUE`

	var id int64
	var emailStr, hashContrasena string
	err := r.db.QueryRow(ctx, query, correo).Scan(&id, &emailStr, &hashContrasena)

	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("email no encontrado")
		}
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashContrasena), []byte(password))
	if err != nil {

		return nil, errors.New("contraseña inválida")
	}

	user, err := entity.NewUser(emailStr, password)
	if err != nil {
		return nil, err
	}
	user.SetID(string(rune(id)))

	return user, nil
}
