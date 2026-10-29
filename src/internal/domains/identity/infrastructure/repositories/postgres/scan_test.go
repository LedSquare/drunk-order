package postgres

import (
	"testing"

	"drunk-order/internal/domains/identity/models/vo"
	"github.com/jackc/pgx/v5/pgtype"
)

// Проверяет, что VO корректно сканируются через pgx:
// **VO даёт nil на NULL и вызывает sql.Scanner на значении.
func TestVOScan(t *testing.T) {
	m := pgtype.NewMap()

	scanText := func(src []byte, dst any) error {
		return m.Scan(pgtype.TextOID, pgtype.TextFormatCode, src, dst)
	}

	t.Run("email", func(t *testing.T) {
		var email *vo.Email

		if err := scanText([]byte(" User@Mail.RU "), &email); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if email == nil || email.String() != "user@mail.ru" {
			t.Fatalf("email = %v, want normalized user@mail.ru", email)
		}

		if err := scanText(nil, &email); err != nil {
			t.Fatalf("scan null: %v", err)
		}
		if email != nil {
			t.Fatalf("email = %v, want nil after NULL", email)
		}
	})

	t.Run("email invalid", func(t *testing.T) {
		var email *vo.Email

		if err := scanText([]byte("not-an-email"), &email); err == nil {
			t.Fatal("scan of invalid email must fail")
		}
	})

	t.Run("password hash", func(t *testing.T) {
		var hash *vo.PasswordHash

		if err := scanText([]byte("$2a$10$abcdefghijklmnopqrstuv"), &hash); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if hash == nil || hash.String() != "$2a$10$abcdefghijklmnopqrstuv" {
			t.Fatalf("hash = %v", hash)
		}

		if err := scanText(nil, &hash); err != nil {
			t.Fatalf("scan null: %v", err)
		}
		if hash != nil {
			t.Fatalf("hash = %v, want nil after NULL", hash)
		}
	})

	t.Run("phone", func(t *testing.T) {
		var phone *vo.Phone

		if err := scanText([]byte("+79990001122"), &phone); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if phone == nil || phone.String() != "+79990001122" {
			t.Fatalf("phone = %v", phone)
		}
	})
}
