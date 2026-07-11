package repository

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("record not found")
var ErrInvalidArgument = errors.New("invalid argument")

func checkRowsAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
