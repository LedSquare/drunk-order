package postgres

import (
	"github.com/jackc/pgx/v5/pgtype"
)

func ToNullString(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}

func FromNullString(ns pgtype.Text) string {
	if !ns.Valid {
		return ""
	}
	return ns.String
}
