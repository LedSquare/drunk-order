package errors

import pkgErrors "drunk-order/pkg/errors"

// Проверка на этапе компиляции: тип реализует полный контракт pkg/errors.
var _ pkgErrors.AppError = (*IdentityError)(nil)

type IdentityError struct {
	error
	code      string
	status    int
	args      []any
	logFields map[string]any
}

func New(err error, code string, status int, args []any, logFeilds map[string]any) *IdentityError {
	return &IdentityError{
		error:     err,
		code:      code,
		status:    status,
		args:      args,
		logFields: logFeilds,
	}
}

func (ie *IdentityError) Error() string {
	return ie.error.Error()
}

// Unwrap открывает исходную ошибку для errors.Is/errors.As.
// Сам по себе встроенный интерфейс error даёт только Error().
func (ie *IdentityError) Unwrap() error {
	return ie.error
}

func (ie *IdentityError) Code() string {
	return ie.code
}

func (ie *IdentityError) HTTPStatus() int {
	return ie.status
}

func (ie *IdentityError) Args() []any {
	return ie.args
}

func (ie *IdentityError) LogFields() map[string]any {
	return ie.logFields
}
