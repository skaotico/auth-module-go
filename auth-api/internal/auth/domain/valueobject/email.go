// ============================================================
// @file: email.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Objeto de valor Email con validaciones.
// ============================================================
package valueobject

import (
	"errors"
	"strings"
)

type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	if !strings.Contains(value, "@") {
		return Email{}, errors.New("email inválido")
	}
	return Email{value: value}, nil
}

func (e Email) Value() string {
	return e.value
}
