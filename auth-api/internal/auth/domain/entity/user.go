// ============================================================
// @file: user.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Entidad de dominio User y sus métodos.
// ============================================================
package entity

import "github.com/skaotico/auth-api/internal/auth/domain/valueobject"

type User struct {
	id              string
	correo          valueobject.Email
	hash_contrasena valueobject.Password
}

func NewUser(emailRaw, passwordRaw string) (*User, error) {
	email, err := valueobject.NewEmail(emailRaw)
	if err != nil {
		return nil, err
	}

	password, err := valueobject.NewPassword(passwordRaw)
	if err != nil {
		return nil, err
	}

	return &User{
		id:              "",
		correo:          email,
		hash_contrasena: password,
	}, nil
}

func (u *User) ID() string {
	return u.id
}

func (u *User) Correo() valueobject.Email {
	return u.correo
}

func (u *User) HashContrasena() valueobject.Password {
	return u.hash_contrasena
}

func (u *User) SetID(id string) {
	u.id = id
}
