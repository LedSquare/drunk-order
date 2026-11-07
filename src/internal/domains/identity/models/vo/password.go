package vo

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var (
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

func (ph PasswordHash) String() string {
	return ph.hash
}

func PasswordFromDB(hash string) *PasswordHash {
	return &PasswordHash{hash: hash}
}
