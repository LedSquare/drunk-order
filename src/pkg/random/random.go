package random

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// String возвращает криптостойкую случайную строку из n байт энтропии,
// закодированную в URL-safe base64 без паддинга.
func String(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("random: read: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
