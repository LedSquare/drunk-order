package vo

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var (
	_ sql.Scanner = (*PasswordHash)(nil)

	passCharsLimit = 8
	bcryptCost     = 10
)

type PasswordHash struct {
	hash string
}

func NewPasswordHash(pass string) (*PasswordHash, error) {
	if len(pass) < passCharsLimit {
		return &PasswordHash{}, errors.New("password must be at least 8 characters long")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcryptCost)
	if err != nil {
		return &PasswordHash{}, err
	}

	return &PasswordHash{hash: string(hash)}, nil
}

func (ph *PasswordHash) String() string {
	return ph.hash
}

func PasswordFromDB(hash string) *PasswordHash {
	return &PasswordHash{hash: hash}
}

// Scan реализует sql.Scanner: из БД приходит уже готовый bcrypt-хеш,
// пересчитывать или валидировать его не нужно.
func (ph *PasswordHash) Scan(src any) error {
	raw, err := scanString(src)
	if err != nil {
		return err
	}

	ph.hash = raw

	return nil
}

func (p *PasswordHash) Compare(pass string) error {
	err := bcrypt.CompareHashAndPassword([]byte(p.hash), []byte(pass))
	if err != nil {
		return err
	}

	return nil
}
