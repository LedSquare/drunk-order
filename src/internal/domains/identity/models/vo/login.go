package vo

import (
	"github.com/goware/emailx"
)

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
