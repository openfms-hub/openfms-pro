package repository

import (
	"testing"

	"github.com/google/uuid"
)

func TestAccountScopeHasBusinessScope(t *testing.T) {
	orgID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()

	tests := []struct {
		name  string
		scope *AccountScope
		want  bool
	}{
		{name: "nil scope", scope: nil, want: false},
		{name: "empty scope", scope: &AccountScope{}, want: false},
		{name: "tenant scope", scope: &AccountScope{HasTenantScope: true}, want: true},
		{name: "organization scope", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, want: true},
		{name: "direct asset scope", scope: &AccountScope{AssetIDs: []uuid.UUID{assetID}}, want: true},
		{name: "direct device scope", scope: &AccountScope{DeviceIDs: []uuid.UUID{deviceID}}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.scope.HasBusinessScope(); got != tt.want {
				t.Fatalf("HasBusinessScope() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountScopeCanSeeAsset(t *testing.T) {
	orgID := uuid.New()
	otherOrgID := uuid.New()
	assetID := uuid.New()
	otherAssetID := uuid.New()

	tests := []struct {
		name    string
		scope   *AccountScope
		assetID *uuid.UUID
		orgID   *uuid.UUID
		want    bool
	}{
		{name: "nil scope", scope: nil, assetID: &assetID, orgID: &orgID, want: false},
		{name: "empty scope", scope: &AccountScope{}, assetID: &assetID, orgID: &orgID, want: false},
		{name: "tenant sees assigned asset", scope: &AccountScope{HasTenantScope: true}, assetID: &assetID, orgID: &orgID, want: true},
		{name: "tenant sees unassigned asset", scope: &AccountScope{HasTenantScope: true}, assetID: &assetID, orgID: nil, want: true},
		{name: "organization sees asset in scoped org", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, assetID: &assetID, orgID: &orgID, want: true},
		{name: "organization does not see other org asset", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, assetID: &assetID, orgID: &otherOrgID, want: false},
		{name: "organization does not see unassigned asset", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, assetID: &assetID, orgID: nil, want: false},
		{name: "direct asset is visible without org", scope: &AccountScope{AssetIDs: []uuid.UUID{assetID}}, assetID: &assetID, orgID: nil, want: true},
		{name: "direct asset is visible outside scoped org", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}, AssetIDs: []uuid.UUID{assetID}}, assetID: &assetID, orgID: &otherOrgID, want: true},
		{name: "other direct asset is hidden", scope: &AccountScope{AssetIDs: []uuid.UUID{assetID}}, assetID: &otherAssetID, orgID: nil, want: false},
		{name: "nil asset cannot be seen by direct asset scope", scope: &AccountScope{AssetIDs: []uuid.UUID{assetID}}, assetID: nil, orgID: &orgID, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.scope.CanSeeAsset(tt.assetID, tt.orgID); got != tt.want {
				t.Fatalf("CanSeeAsset() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountScopeCanSeeAssetOrg(t *testing.T) {
	orgID := uuid.New()
	otherOrgID := uuid.New()

	tests := []struct {
		name  string
		scope *AccountScope
		orgID *uuid.UUID
		want  bool
	}{
		{name: "nil scope", scope: nil, orgID: &orgID, want: false},
		{name: "empty scope", scope: &AccountScope{}, orgID: &orgID, want: false},
		{name: "tenant sees any org", scope: &AccountScope{HasTenantScope: true}, orgID: &orgID, want: true},
		{name: "tenant sees unassigned org", scope: &AccountScope{HasTenantScope: true}, orgID: nil, want: true},
		{name: "organization sees scoped org", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, orgID: &orgID, want: true},
		{name: "organization does not see other org", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, orgID: &otherOrgID, want: false},
		{name: "organization does not see unassigned org", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, orgID: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.scope.CanSeeAssetOrg(tt.orgID); got != tt.want {
				t.Fatalf("CanSeeAssetOrg() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountScopeCanUseOrganizationFilter(t *testing.T) {
	visibleOrgID := uuid.New()
	hiddenOrgID := uuid.New()

	tests := []struct {
		name  string
		scope *AccountScope
		orgID *uuid.UUID
		want  bool
	}{
		{name: "tenant scope can use any explicit organization filter", scope: &AccountScope{HasTenantScope: true}, orgID: &hiddenOrgID, want: true},
		{name: "org scope can use visible organization filter", scope: &AccountScope{OrganizationIDs: []uuid.UUID{visibleOrgID}}, orgID: &visibleOrgID, want: true},
		{name: "org scope rejects hidden organization filter", scope: &AccountScope{OrganizationIDs: []uuid.UUID{visibleOrgID}}, orgID: &hiddenOrgID, want: false},
		{name: "nil organization filter is allowed", scope: &AccountScope{OrganizationIDs: []uuid.UUID{visibleOrgID}}, orgID: nil, want: true},
		{name: "no-scope account rejects explicit organization filter", scope: &AccountScope{}, orgID: &hiddenOrgID, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.scope.CanUseOrganizationFilter(tt.orgID); got != tt.want {
				t.Fatalf("CanUseOrganizationFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountScopeCanSeeDevice(t *testing.T) {
	orgID := uuid.New()
	otherOrgID := uuid.New()
	deviceID := uuid.New()
	otherDeviceID := uuid.New()

	tests := []struct {
		name            string
		scope           *AccountScope
		deviceID        *uuid.UUID
		boundAssetOrgID *uuid.UUID
		want            bool
	}{
		{name: "nil scope", scope: nil, deviceID: &deviceID, boundAssetOrgID: &orgID, want: false},
		{name: "empty scope", scope: &AccountScope{}, deviceID: &deviceID, boundAssetOrgID: &orgID, want: false},
		{name: "tenant sees bound device", scope: &AccountScope{HasTenantScope: true}, deviceID: &deviceID, boundAssetOrgID: &orgID, want: true},
		{name: "tenant sees unbound device", scope: &AccountScope{HasTenantScope: true}, deviceID: &deviceID, boundAssetOrgID: nil, want: true},
		{name: "organization sees device bound to scoped org asset", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, deviceID: &deviceID, boundAssetOrgID: &orgID, want: true},
		{name: "organization does not see device bound to other org asset", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, deviceID: &deviceID, boundAssetOrgID: &otherOrgID, want: false},
		{name: "organization does not see unbound device", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}}, deviceID: &deviceID, boundAssetOrgID: nil, want: false},
		{name: "direct device is visible without binding", scope: &AccountScope{DeviceIDs: []uuid.UUID{deviceID}}, deviceID: &deviceID, boundAssetOrgID: nil, want: true},
		{name: "direct device is visible outside scoped org", scope: &AccountScope{OrganizationIDs: []uuid.UUID{orgID}, DeviceIDs: []uuid.UUID{deviceID}}, deviceID: &deviceID, boundAssetOrgID: &otherOrgID, want: true},
		{name: "other direct device is hidden", scope: &AccountScope{DeviceIDs: []uuid.UUID{deviceID}}, deviceID: &otherDeviceID, boundAssetOrgID: nil, want: false},
		{name: "nil device cannot be seen by direct device scope", scope: &AccountScope{DeviceIDs: []uuid.UUID{deviceID}}, deviceID: nil, boundAssetOrgID: &orgID, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.scope.CanSeeDevice(tt.deviceID, tt.boundAssetOrgID); got != tt.want {
				t.Fatalf("CanSeeDevice() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountScopeCanSeeUnknownDevices(t *testing.T) {
	tests := []struct {
		name  string
		scope *AccountScope
		want  bool
	}{
		{name: "nil scope", scope: nil, want: false},
		{name: "empty scope", scope: &AccountScope{}, want: false},
		{name: "organization scope", scope: &AccountScope{OrganizationIDs: []uuid.UUID{uuid.New()}}, want: false},
		{name: "allow flag without tenant scope does not grant unknown devices", scope: &AccountScope{AllowUnknownDevices: true}, want: false},
		{name: "tenant scope", scope: &AccountScope{HasTenantScope: true}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.scope.CanSeeUnknownDevices(); got != tt.want {
				t.Fatalf("CanSeeUnknownDevices() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccountScopeCanManageTenantConfiguration(t *testing.T) {
	tests := []struct {
		name  string
		scope *AccountScope
		want  bool
	}{
		{name: "nil scope", scope: nil, want: false},
		{name: "empty scope", scope: &AccountScope{}, want: false},
		{name: "organization scope", scope: &AccountScope{OrganizationIDs: []uuid.UUID{uuid.New()}}, want: false},
		{name: "tenant scope", scope: &AccountScope{HasTenantScope: true}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.scope.CanManageTenantConfiguration(); got != tt.want {
				t.Fatalf("CanManageTenantConfiguration() = %v, want %v", got, tt.want)
			}
		})
	}
}
