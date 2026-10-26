package errors

import "net/http"

// ошибка с кодом для словаря и ответа клиенту.
type Coded interface {
	error
	Code() string
}

// Status — ошибка со статусом HTTP и признаком клиентская.
type Status interface {
	error
	HTTPStatus() int
}

// Localizable — ошибка с аргументами для локализации.
type Localizable interface {
	error
	Coded
	Args() []any
}

// Fielded — ошибка с доп. полями для лога.
type Fielded interface {
	error
	LogFields() map[string]any
}

// AppError — полный интерфейс, которому соответствует наш тип.
// Handler проверяет именно его (или минимально нужный набор).
type AppError interface {
	error
	Coded
	Status
	Localizable
	Fielded
	Unwrap() error
}

// ErrorWriter - интерфейс для записи ошибки в ответ клиенту.
// Использовать в http handler
type ErrorWriter interface {
	WriteError(w http.ResponseWriter, err error)
}

type ValidationErrorWriter interface {
	WriteValidationError(w http.ResponseWriter, err error)
}
