package vo

import (
	"database/sql"
	"fmt"
	"strings"
)

const (
	// E.164: от 8 до 15 цифр после плюса.
	phoneMinDigits = 8
	phoneMaxDigits = 15

	// Российские правила ввода: 8 (999) 123-45-67 и 9991234567 → +79991234567.
	ruCountryCode   = "7"
	ruTrunkPrefix   = "8"
	ruNationalDigit = 10
)

var _ sql.Scanner = (*Phone)(nil)

// Phone — логин в виде телефона. Хранится всегда в E.164 (+79991234567),
// поэтому одинаковые номера, введённые по-разному, получают один и тот же вид.
type Phone struct {
	value string
}

// NewPhone нормализует номер к E.164 и проверяет формат.
func NewPhone(raw string) (Phone, error) {
	normalized, err := normalizePhone(raw)
	if err != nil {
		return Phone{}, err
	}

	if normalized == "" {
		return Phone{}, fmt.Errorf("vo: phone is empty")
	}

	return Phone{value: normalized}, nil
}

// Пустая строка даёт пустой VO — телефон в схеме nullable.
func PhoneFromDB(raw string) (Phone, error) {
	if raw == "" {
		return Phone{}, nil
	}

	return NewPhone(raw)
}

func (p Phone) Value() string {
	return p.value
}

func (p Phone) String() string {
	return p.Value()
}

func (p Phone) IsZero() bool {
	return p.value == ""
}

// Scan реализует sql.Scanner и нормализует значение из БД:
// строки, записанные до нормализации, тоже приходят в единый вид.
func (p *Phone) Scan(src any) error {
	raw, err := scanString(src)
	if err != nil {
		return err
	}

	parsed, err := PhoneFromDB(raw)
	if err != nil {
		return fmt.Errorf("vo: phone scan: %w", err)
	}

	*p = parsed

	return nil
}

// Приводит номер к виду +<код страны><национальный номер>.
// Принимает "+7 999 123-45-67", "8 (999) 123-45-67", "79991234567",
// Итог: "9991234567"
func normalizePhone(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", nil
	}

	hasPlus := strings.HasPrefix(s, "+")
	if hasPlus {
		s = s[1:]
	}

	digits := make([]byte, 0, len(s))
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits = append(digits, byte(r))
		case r == ' ' || r == '-' || r == '.' || r == '(' || r == ')':
		default:
			return "", fmt.Errorf("vo: phone contains invalid character %q", r)
		}
	}

	national := string(digits)

	// Без плюса доводим до кода страны по российским правилам ввода.
	if !hasPlus {
		switch {
		case len(national) == ruNationalDigit:
			national = ruCountryCode + national
		case len(national) == ruNationalDigit+1 &&
			(national[0] == ruTrunkPrefix[0] || national[0] == ruCountryCode[0]):
			national = ruCountryCode + national[1:]
		}
	}

	if len(national) < phoneMinDigits || len(national) > phoneMaxDigits {
		return "", fmt.Errorf(
			"vo: phone must contain %d..%d digits, got %d",
			phoneMinDigits, phoneMaxDigits, len(national),
		)
	}

	return "+" + national, nil
}
