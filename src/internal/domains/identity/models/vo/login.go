package vo

import (
	"database/sql"
	"fmt"

	"github.com/goware/emailx"
)

var _ sql.Scanner = (*Email)(nil)

type Login interface {
	Value() string
	String() string
}

type Email struct {
	value string
}

func NewEmailVO(value string) (Email, error) {
	value = emailx.Normalize(value)
	err := emailx.Validate(value)
	if err != nil {
		return Email{}, err
	}
	return Email{value: value}, nil
}

func (e Email) Value() string {
	return e.value
}

func (e Email) String() string {
	return e.Value()
}

// Scan реализует sql.Scanner. NULL приходит как nil (и на уровне pgx
// обрабатывается разыменованием указателя), строка — как string или []byte.
func (e *Email) Scan(src any) error {
	raw, err := scanString(src)
	if err != nil {
		return err
	}

	if raw == "" {
		*e = Email{}
		return nil
	}

	parsed, err := NewEmailVO(raw)
	if err != nil {
		return fmt.Errorf("vo: email scan: %w", err)
	}

	*e = parsed

	return nil
}
