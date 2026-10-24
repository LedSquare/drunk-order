package errors

import (
	"fmt"
	"sync"
)

type Dictionary map[string]string

var (
	Registry = Dictionary{}
	once     sync.Once
)

// Использовать только при инициализации приложения
// Паникует из-за дубликатов кодов ошибок
func Register(dicts ...Dictionary) {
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
}
