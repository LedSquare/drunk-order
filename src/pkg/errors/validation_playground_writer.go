package errors

import (
	"drunk-order/pkg/respond"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type PlaygroundValidationErrWriter struct {
}

func NewPlaygroundValidationErrWriter() *PlaygroundValidationErrWriter {
	return &PlaygroundValidationErrWriter{}
}

func (ew *PlaygroundValidationErrWriter) WriteValidationError(w http.ResponseWriter, err error) {
	verrs, err := parseValidationErrors(err)

	res := map[string]any{
		"message": "validation error",
		"errors":  verrs,
	}
	if err != nil {
		slog.Error("failed to parse validation errors", "err", err)
		respond.FatalError(w)
		return
	}

	respond.JSON(w, http.StatusUnprocessableEntity, res)
}

func parseValidationErrors(err error) (map[string]string, error) {
	ve, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok {
		// Если это не ошибка валидации
		return nil, fmt.Errorf("incorrect error type, expected *validator.ValidationErrors (type=%T)", err)
	}

	out := make(map[string]string, len(ve))
	for _, fe := range ve {
		// fe.Field() имя поля в структуре
		out[strings.ToLower(fe.Field())] = msgForTag(fe)
	}
	return out, nil
}

// msgForTag формирует человекочитаемое сообщение в зависимости от тега.
func msgForTag(fe validator.FieldError) string {
	lowerField := strings.ToLower(fe.Field())

	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", lowerField)
	case "max":
		return fmt.Sprintf("%s is max", lowerField)
	case "min":
		return fmt.Sprintf("%s is min", lowerField)
	// Сюда можно добавить другие теги по мере необходимости
	// case "email":
	//     return "Invalid email format"
	default:
		return fmt.Sprintf("%s is invalid", lowerField)
	}
}
