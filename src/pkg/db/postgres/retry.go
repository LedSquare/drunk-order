package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// IsRetryable сообщает, является ли ошибка временной для повтора всей транзакции.
// Повторять отдельный запрос внутри транзакции нельзя: после ошибки она aborted.
func IsRetryable(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return false
	}

	switch pgErr.Code {
	case CodeSerializationFailure, CodeDeadlockDetected, CodeLockNotAvailable:
		return true
	default:
		return false
	}
}
