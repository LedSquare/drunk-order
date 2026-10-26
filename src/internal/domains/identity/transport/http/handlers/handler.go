package handlers

import (
	pkgErrors "drunk-order/pkg/errors"

	"github.com/go-playground/validator/v10"
)

type SharedDeps struct {
	validator           *validator.Validate
	errWriter           pkgErrors.ErrorWriter
	validationErrWriter pkgErrors.ValidationErrorWriter
}

func NewSharedDeps(ew pkgErrors.ErrorWriter, vew pkgErrors.ValidationErrorWriter) *SharedDeps {
	return &SharedDeps{validator: validator.New(), errWriter: ew, validationErrWriter: vew}
}
