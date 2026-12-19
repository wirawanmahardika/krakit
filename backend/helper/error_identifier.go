package helper

import (
	"errors"

	"github.com/go-sql-driver/mysql"
)

func ErrorIsForeignKeyConstraintFail(err error) bool {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		if mysqlErr.Number == 1451 { // Cannot delete or update a parent row
			return true
		}
	}
	return false
}
