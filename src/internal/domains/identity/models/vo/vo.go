package vo

import "fmt"

// scanString приводит значение из драйвера БД (string | []byte | nil) к строке.
// Нужен реализациям sql.Scanner: pgx и database/sql передают сюда именно эти типы.
func scanString(src any) (string, error) {
	switch v := src.(type) {
	case nil:
		return "", nil
	case string:
		return v, nil
	case []byte:
		return string(v), nil
	default:
		return "", fmt.Errorf("vo: unsupported scan source %T", src)
	}
}
