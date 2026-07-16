package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const (
	SearchTypeAsset  = "asset"
	SearchTypeDevice = "device"
	SearchTypeDriver = "driver"
	SearchTypeAlert  = "alert"
)

type SearchRepository interface {
	Search(ctx context.Context, tenantID uuid.UUID, filter SearchFilter, scope *AccountScope) (*SearchResult, error)
}

type SearchFilter struct {
	Query          string
	Limit          int
	Types          []string
	OrganizationID *uuid.UUID
}

type SearchResult struct {
	Query string
	Items []SearchItem
}

type SearchItem struct {
	Type         string
	ID           uuid.UUID
	Title        string
	Subtitle     string
	Status       string
	MatchedField string
	Href         string
}

type pgSearchRepository struct {
	assets  AssetRepository
	devices DeviceRepository
	drivers DriverRepository
	alerts  AlertRepository
}

func NewSearchRepository(db *sql.DB) SearchRepository {
	return &pgSearchRepository{
		assets:  NewAssetRepository(db),
		devices: NewDeviceRepository(db),
		drivers: NewDriverRepository(db),
		alerts:  NewAlertRepository(db),
	}
}

func (r *pgSearchRepository) Search(ctx context.Context, tenantID uuid.UUID, filter SearchFilter, scope *AccountScope) (*SearchResult, error) {
	filter.Query = strings.TrimSpace(filter.Query)
	filter.Limit = normalizeSearchLimit(filter.Limit)
	if scope == nil || !scope.HasBusinessScope() {
		return &SearchResult{Query: filter.Query, Items: []SearchItem{}}, nil
	}
	items := make([]SearchItem, 0, filter.Limit)
	for _, typ := range normalizeSearchTypes(filter.Types) {
		if len(items) >= filter.Limit {
			break
		}
		remaining := filter.Limit - len(items)
		var chunk []SearchItem
		var err error
		switch typ {
		case SearchTypeAsset:
			chunk, err = r.searchAssets(ctx, tenantID, filter, scope, remaining)
		case SearchTypeDevice:
			chunk, err = r.searchDevices(ctx, tenantID, filter, scope, remaining)
		case SearchTypeDriver:
			chunk, err = r.searchDrivers(ctx, tenantID, filter, scope, remaining)
		case SearchTypeAlert:
			chunk, err = r.searchAlerts(ctx, tenantID, filter, scope, remaining)
		default:
			continue
		}
		if err != nil {
			return nil, err
		}
		items = append(items, chunk...)
	}
	if len(items) > filter.Limit {
		items = items[:filter.Limit]
	}
	return &SearchResult{Query: filter.Query, Items: items}, nil
}

func (r *pgSearchRepository) searchAssets(ctx context.Context, tenantID uuid.UUID, filter SearchFilter, scope *AccountScope, limit int) ([]SearchItem, error) {
	result, err := r.assets.ListVehiclesWorkspace(ctx, tenantID, AssetListFilter{
		Keyword:        filter.Query,
		OrganizationID: filter.OrganizationID,
		Page:           PageRequest{Page: 1, PageSize: limit},
		Sort:           "last_seen_at:desc",
	}, scope)
	if err != nil {
		return nil, fmt.Errorf("search assets: %w", err)
	}
	items := make([]SearchItem, 0, len(result.Items))
	for _, asset := range result.Items {
		title := firstSearchText(asset.PlateNo, asset.Name, asset.Code)
		subtitle := joinSearchSubtitle(asset.Code, asset.OrgName)
		items = append(items, SearchItem{
			Type:         SearchTypeAsset,
			ID:           asset.ID,
			Title:        title,
			Subtitle:     subtitle,
			Status:       firstSearchText(asset.OnlineStatus, asset.Status),
			MatchedField: matchedSearchField(filter.Query, []searchField{{"plate_no", asset.PlateNo}, {"name", asset.Name}, {"code", asset.Code}, {"vin", asset.VIN}}),
			Href:         "/assets/" + asset.ID.String(),
		})
	}
	return items, nil
}

func (r *pgSearchRepository) searchDevices(ctx context.Context, tenantID uuid.UUID, filter SearchFilter, scope *AccountScope, limit int) ([]SearchItem, error) {
	result, err := r.devices.ListDevicesWorkspace(ctx, tenantID.String(), DeviceListFilter{
		Keyword:        filter.Query,
		OrganizationID: filter.OrganizationID,
		Page:           PageRequest{Page: 1, PageSize: limit},
		Sort:           "created_at:desc",
	}, scope)
	if err != nil {
		return nil, fmt.Errorf("search devices: %w", err)
	}
	items := make([]SearchItem, 0, len(result.Items))
	for _, device := range result.Items {
		subtitle := joinSearchSubtitle(firstSearchText(device.SerialNo, device.IMEI, device.Phone), firstSearchText(device.ProtocolHint, device.Protocol), boundAssetLabel(device.BoundAsset))
		items = append(items, SearchItem{
			Type:         SearchTypeDevice,
			ID:           device.ID,
			Title:        firstSearchText(device.Name, device.SerialNo, device.IMEI, device.ID.String()),
			Subtitle:     subtitle,
			Status:       device.Status,
			MatchedField: matchedSearchField(filter.Query, []searchField{{"name", device.Name}, {"serial_no", device.SerialNo}, {"identity", firstSearchText(device.IMEI, device.Phone)}, {"protocol_hint", device.ProtocolHint}}),
			Href:         "/devices/" + device.ID.String(),
		})
	}
	return items, nil
}

func (r *pgSearchRepository) searchDrivers(ctx context.Context, tenantID uuid.UUID, filter SearchFilter, scope *AccountScope, limit int) ([]SearchItem, error) {
	result, err := r.drivers.ListManagement(ctx, tenantID, DriverListFilter{
		Keyword:        filter.Query,
		OrganizationID: filter.OrganizationID,
		Page:           PageRequest{Page: 1, PageSize: limit},
		Sort:           "name:asc",
	}, scope)
	if err != nil {
		return nil, fmt.Errorf("search drivers: %w", err)
	}
	items := make([]SearchItem, 0, len(result.Items))
	for _, driver := range result.Items {
		items = append(items, SearchItem{
			Type:         SearchTypeDriver,
			ID:           driver.ID,
			Title:        firstSearchText(driver.Name, driver.EmployeeNo, driver.ID.String()),
			Subtitle:     joinSearchSubtitle(driver.EmployeeNo, driver.OrgName, driver.Phone),
			Status:       driver.DriverStatus,
			MatchedField: matchedSearchField(filter.Query, []searchField{{"name", driver.Name}, {"employee_no", driver.EmployeeNo}, {"phone", driver.Phone}, {"email", driver.Email}, {"license_no", driver.LicenseNo}}),
			Href:         "/drivers?driver_id=" + driver.ID.String(),
		})
	}
	return items, nil
}

func (r *pgSearchRepository) searchAlerts(ctx context.Context, tenantID uuid.UUID, filter SearchFilter, scope *AccountScope, limit int) ([]SearchItem, error) {
	result, err := r.alerts.ListWorkspace(ctx, tenantID.String(), AlertListFilter{
		Keyword:        filter.Query,
		OrganizationID: filter.OrganizationID,
		Page:           PageRequest{Page: 1, PageSize: limit},
		Sort:           "last_seen_at:desc",
	}, scope)
	if err != nil {
		return nil, fmt.Errorf("search alerts: %w", err)
	}
	items := make([]SearchItem, 0, len(result.Items))
	for _, alert := range result.Items {
		items = append(items, SearchItem{
			Type:         SearchTypeAlert,
			ID:           alert.ID,
			Title:        firstSearchText(alert.Title, alert.Type, alert.ID.String()),
			Subtitle:     joinSearchSubtitle(alert.AssetName, alert.AssetCode, alert.DeviceName),
			Status:       alert.Status,
			MatchedField: matchedSearchField(filter.Query, []searchField{{"title", alert.Title}, {"detail", alert.Detail}, {"type", alert.Type}, {"asset", firstSearchText(alert.AssetName, alert.AssetCode)}, {"device", alert.DeviceName}}),
			Href:         "/alerts?alert_id=" + alert.ID.String(),
		})
	}
	return items, nil
}

func normalizeSearchLimit(limit int) int {
	if limit < 1 {
		return 8
	}
	if limit > 20 {
		return 20
	}
	return limit
}

func normalizeSearchTypes(types []string) []string {
	if len(types) == 0 {
		return []string{SearchTypeAsset, SearchTypeDevice, SearchTypeDriver, SearchTypeAlert}
	}
	out := make([]string, 0, len(types))
	seen := map[string]bool{}
	for _, typ := range types {
		typ = strings.TrimSpace(typ)
		if typ == "" || seen[typ] {
			continue
		}
		seen[typ] = true
		out = append(out, typ)
	}
	return out
}

func firstSearchText(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func joinSearchSubtitle(values ...string) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, " · ")
}

func boundAssetLabel(asset *BoundAssetSummary) string {
	if asset == nil {
		return ""
	}
	return firstSearchText(asset.Name, asset.Code)
}

type searchField struct {
	name  string
	value string
}

func matchedSearchField(query string, fields []searchField) string {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return ""
	}
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field.value), query) {
			return field.name
		}
	}
	return ""
}
