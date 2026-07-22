package repository

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("record not found")
var ErrInvalidArgument = errors.New("invalid argument")
var ErrDeviceSerialConflict = errors.New("device serial conflict")
var ErrDeviceIdentityConflict = errors.New("device identity conflict")
var ErrMapProviderDisabled = errors.New("map provider is disabled")
var ErrMapProviderCredentialRequired = errors.New("map provider credential is required")
var ErrOrganizationCodeConflict = errors.New("organization code conflict")
var ErrOrganizationRootProtected = errors.New("organization root is protected")
var ErrOrganizationParentInactive = errors.New("organization parent is inactive")
var ErrOrganizationHasActiveChildren = errors.New("organization has active children")
var ErrOrganizationHasChildren = errors.New("organization has children")
var ErrOrganizationInUse = errors.New("organization is in use")
var ErrOrganizationArchived = errors.New("organization is archived")
var ErrAccountUsernameConflict = errors.New("account username conflict")
var ErrAccountEmailConflict = errors.New("account email conflict")
var ErrAccountSelfProtected = errors.New("current account is protected")
var ErrLastTenantAdministrator = errors.New("last tenant administrator is protected")
var ErrAccountLocked = errors.New("locked account requires an explicit unlock flow")
var ErrInvalidAccountStatus = errors.New("invalid account status transition")
var ErrRoleCodeConflict = errors.New("role code conflict")
var ErrSystemRoleProtected = errors.New("system role is protected")
var ErrRoleArchived = errors.New("role is archived")
var ErrRoleInUse = errors.New("role is assigned to accounts")
var ErrInvalidRoleBinding = errors.New("invalid role binding")
var ErrDriverEmployeeNoConflict = errors.New("driver employee number conflict")
var ErrDriverLicenseNoConflict = errors.New("driver license number conflict")
var ErrDriverOrganizationInactive = errors.New("driver organization is inactive")
var ErrInvalidDriverStatus = errors.New("invalid driver status transition")
var ErrDriverOutOfScope = errors.New("driver is outside account scope")
var ErrAssignmentOutOfScope = errors.New("driver assignment is outside account scope")
var ErrInvalidAssignmentType = errors.New("invalid driver assignment type")
var ErrInvalidAssignmentTime = errors.New("invalid driver assignment time")
var ErrAssignmentDriverInactive = errors.New("driver is inactive for assignment")
var ErrAssignmentAssetInactive = errors.New("asset is inactive for assignment")
var ErrAssignmentDriverTimeConflict = errors.New("driver assignment time conflicts with another assignment")
var ErrAssignmentAssetTimeConflict = errors.New("asset assignment time conflicts with another assignment")
var ErrAssignmentAlreadyEnded = errors.New("driver assignment is already ended")
var ErrCommandUnavailable = errors.New("command is unavailable")
var ErrInvalidCommandStatus = errors.New("invalid command status transition")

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
