package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// SQLSTATE-коды, при которых транзакцию имеет смысл повторить целиком.
const (
	codeSerializationFailure = "40001" // serialization_failure
	codeDeadlockDetected     = "40P01" // deadlock_detected
	codeLockNotAvailable     = "55P03" // lock_not_available
)

// IsRetryable сообщает, является ли ошибка временной для повтора всей транзакции.
// Повторять отдельный запрос внутри транзакции нельзя: после ошибки она aborted.
func IsRetryable(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}

	switch pgErr.Code {
	case codeSerializationFailure, codeDeadlockDetected, codeLockNotAvailable:
		return true
	default:
		return false
	}
}
