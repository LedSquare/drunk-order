package vo

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/goware/emailx"
)

type Email struct {
	value string
}

func NewEmailVO(value string) (Email, error) {
	value = emailx.Normalize(value)
	err := emailx.Validate(value)
	if err != nil {
		ok := errors.Is(err, emailx.ErrUnresolvableHost)
		if ok {
			l := slog.Default()
			l.Warn(fmt.Sprintf("email host are not resolved: %s", value))
			return Email{value: value}, nil
		}
		return Email{}, err
	}
	return Email{value: value}, nil
}

func NewEmailVOFromDB(value string) Email {
	return Email{value: value}
}

func (e Email) String() string {
	return e.value
}
