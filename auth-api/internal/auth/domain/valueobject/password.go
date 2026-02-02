// ============================================================
// @file: password.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Objeto de valor Password con validaciones.
// ============================================================
package valueobject

import "errors"

type Password struct {
	value string
}

func NewPassword(value string) (Password, error) {
	if len(value) < 8 {
		return Password{}, errors.New("password muy corta")
	}
	return Password{value: value}, nil
}

func (p Password) Value() string {
	return p.value
}
