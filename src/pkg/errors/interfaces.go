package errors

// ошибка с кодом для словаря и ответа клиенту.
type Coded interface {
	error
	Code() string
}

// Classified — ошибка со статусом HTTP и признаком клиентская/серверная.
type Classified interface {
	error
	HTTPStatus() int
	IsClient() bool
}

// Localizable — ошибка с аргументами для локализации.
type Localizable interface {
	error
	Code() string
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
	Classified
	Localizable
	Fielded
	Unwrap() error
}
