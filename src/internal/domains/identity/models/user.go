package models

import "drunk-order/internal/domains/identity/models/vo"

type User struct {
	ID           string
	Name         string
	Role         string
	PasswordHash *vo.PasswordHash
	Login        vo.Login
}
