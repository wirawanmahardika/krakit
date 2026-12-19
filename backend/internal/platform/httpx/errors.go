package httpx

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func ErrorIsForeignKeyConstraintFail(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return true
	}
	return false
}
