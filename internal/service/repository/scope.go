package repository

import "github.com/google/uuid"

func (scope *AccountScope) HasBusinessScope() bool {
	if scope == nil {
		return false
	}
	return scope.HasTenantScope ||
		len(scope.OrganizationIDs) > 0 ||
		len(scope.AssetIDs) > 0 ||
		len(scope.DeviceIDs) > 0
}

func (scope *AccountScope) CanSeeAsset(assetID *uuid.UUID, orgID *uuid.UUID) bool {
	if scope == nil {
		return false
	}
	if scope.HasTenantScope {
		return true
	}
	if assetID != nil && uuidSliceContains(scope.AssetIDs, *assetID) {
		return true
	}
	return scope.CanSeeAssetOrg(orgID)
}

func (scope *AccountScope) CanSeeAssetOrg(orgID *uuid.UUID) bool {
	if scope == nil {
		return false
	}
	if scope.HasTenantScope {
		return true
	}
	return orgID != nil && uuidSliceContains(scope.OrganizationIDs, *orgID)
}

func (scope *AccountScope) CanUseOrganizationFilter(orgID *uuid.UUID) bool {
	if orgID == nil {
		return true
	}
	if scope == nil {
		return false
	}
	if scope.HasTenantScope {
		return true
	}
	return uuidSliceContains(scope.OrganizationIDs, *orgID)
}

func (scope *AccountScope) CanSeeDevice(deviceID *uuid.UUID, boundAssetOrgID *uuid.UUID) bool {
	if scope == nil {
		return false
	}
	if scope.HasTenantScope {
		return true
	}
	if deviceID != nil && uuidSliceContains(scope.DeviceIDs, *deviceID) {
		return true
	}
	return boundAssetOrgID != nil && uuidSliceContains(scope.OrganizationIDs, *boundAssetOrgID)
}

func (scope *AccountScope) CanSeeUnknownDevices() bool {
	if scope == nil {
		return false
	}
	return scope.HasTenantScope
}

func (scope *AccountScope) CanManageTenantConfiguration() bool {
	if scope == nil {
		return false
	}
	return scope.HasTenantScope
}

func uuidSliceContains(ids []uuid.UUID, id uuid.UUID) bool {
	for _, existing := range ids {
		if existing == id {
			return true
		}
	}
	return false
}
