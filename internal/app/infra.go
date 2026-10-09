package app

import (
	"database/sql"
	"log/slog"
)

type Infrastructure struct {
	db     *sql.DB
	logger *slog.Logger
}
