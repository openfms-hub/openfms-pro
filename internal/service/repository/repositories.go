package repository

import "database/sql"

type Repositories struct {
	Tenants       TenantRepository
	Orgs          OrganizationRepository
	Assets        AssetRepository
	Bindings      AssetDeviceBindingRepository
	Devices       DeviceRepository
	DeviceCatalog DeviceCatalogRepository
	Vehicles      VehicleRepository
	Fleets        FleetRepository
	Telemetry     TelemetryRepository
	Events        EventRepository
	Alerts        AlertRepository
	Geofences     GeofenceRepository
	Unknowns      UnknownDeviceRepository
	Accounts      AccountRepository
	Users         UserRepository
	Roles         RoleRepository
	MapSettings   MapSettingsRepository
	MarkerRules   AssetMarkerRuleRepository
	Notifications NotificationRepository
	Media         MediaRepository
	Drivers       DriverRepository
	Assignments   DriverAssignmentRepository
	Audits        AuditRepository
	Dashboard     DashboardRepository
	Reports       ReportRepository
	Search        SearchRepository
	Commands      CommandRepository
	Ingestion     IngestionDiagnosticRepository
}

func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{
		Tenants:       NewTenantRepository(db),
		Orgs:          NewOrganizationRepository(db),
		Assets:        NewAssetRepository(db),
		Bindings:      NewAssetDeviceBindingRepository(db),
		Devices:       NewDeviceRepository(db),
		DeviceCatalog: NewDeviceCatalogRepository(db),
		Vehicles:      NewVehicleRepository(db),
		Fleets:        NewFleetRepository(db),
		Telemetry:     NewTelemetryRepository(db),
		Events:        NewEventRepository(db),
		Alerts:        NewAlertRepository(db),
		Geofences:     NewGeofenceRepository(db),
		Unknowns:      NewUnknownDeviceRepository(db),
		Accounts:      NewAccountRepository(db),
		Users:         NewUserRepository(db),
		Roles:         NewRoleRepository(db),
		MapSettings:   NewMapSettingsRepository(db),
		MarkerRules:   NewAssetMarkerRuleRepository(db),
		Notifications: NewNotificationRepository(db),
		Media:         NewMediaRepository(db),
		Drivers:       NewDriverRepository(db),
		Assignments:   NewDriverAssignmentRepository(db),
		Audits:        NewAuditRepository(db),
		Dashboard:     NewDashboardRepository(db),
		Reports:       NewReportRepository(db),
		Search:        NewSearchRepository(db),
		Commands:      NewCommandRepository(db),
		Ingestion:     NewIngestionDiagnosticRepository(db),
	}
}
