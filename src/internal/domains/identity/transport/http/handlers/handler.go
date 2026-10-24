package handlers

import (
	"drunk-order/internal/domains/identity/usecases"
	pkgErrors "drunk-order/pkg/errors"

	"github.com/go-playground/validator/v10"
)

type Handler struct {
	validator  *validator.Validate
	errWriter  pkgErrors.ErrorWriter
	registerUC *usecases.Register
}

func NewHandler(ew pkgErrors.ErrorWriter, registerUC *usecases.Register) *Handler {
	return &Handler{validator: validator.New(), errWriter: ew, registerUC: registerUC}
}
