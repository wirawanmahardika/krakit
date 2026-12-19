package helper

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func ErrorIsForeignKeyConstraintFail(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23503" { // foreign_key_violation
			return true
		}
	}
	return false
}
