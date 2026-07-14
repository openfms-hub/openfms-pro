package repository

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("record not found")
var ErrInvalidArgument = errors.New("invalid argument")
var ErrOrganizationCodeConflict = errors.New("organization code conflict")
var ErrOrganizationRootProtected = errors.New("organization root is protected")
var ErrOrganizationParentInactive = errors.New("organization parent is inactive")
var ErrOrganizationHasActiveChildren = errors.New("organization has active children")
var ErrOrganizationHasChildren = errors.New("organization has children")
var ErrOrganizationInUse = errors.New("organization is in use")
var ErrOrganizationArchived = errors.New("organization is archived")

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
