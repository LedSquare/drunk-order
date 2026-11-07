package errors

import (
	"fmt"
	"log/slog"

	"drunk-order/config"
)

type Dictionary map[string]string

var Registry = Dictionary{}

// Использовать только при инициализации приложения
// Паникует из-за дубликатов кодов ошибок
func Register(cfg config.AppConfig, dicts ...Dictionary) {
	for _, d := range dicts {
		for code, msg := range d {
			if existing, exists := Registry[code]; exists {
				panic(fmt.Sprintf(
					"errors: duplicate code %q (existing: %q, new: %q)",
					code, existing, msg,
				))
			}
			Registry[code] = msg
		}
	}
	l := slog.Default()
	l.Info("error codes registered")
	l.Debug(fmt.Sprintf("%v", Registry))
}
