// ============================================================
// @file: user.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Entidad de dominio User y sus métodos.
// ============================================================
package entity

import (
	"github.com/skaotico/auth-api/internal/auth/domain/valueobject"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	id             string
	email          valueobject.Email
	hashedPassword string
}

func NewUser(id, emailRaw, passwordHash string) (*User, error) {
	email, err := valueobject.NewEmail(emailRaw)
	if err != nil {
		return nil, err
	}

	return &User{
		id:             id,
		email:          email,
		hashedPassword: passwordHash,
	}, nil
}

func (u *User) ID() string {
	return u.id
}

func (u *User) Email() valueobject.Email {
	return u.email
}

func (u *User) HashedPassword() string {
	return u.hashedPassword
}

func (u *User) CheckPassword(plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.hashedPassword), []byte(plainPassword))
	return err == nil
}

func (u *User) SetID(id string) {
	u.id = id
}
