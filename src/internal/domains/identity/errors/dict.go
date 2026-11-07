package errors

import pkgErrors "drunk-order/pkg/errors"

var dict = pkgErrors.Dictionary{
	"identity.email.is_invalid":    "email format is invalid",
	"identity.email.already_taken": "email already taken",
}

func GetDict() pkgErrors.Dictionary {
	return dict
}
