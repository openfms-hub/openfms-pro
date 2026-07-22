import axios from 'axios'
import type {
  Alert,
  AlertActionInput,
  AlertDetail,
  AlertListItem,
  AlertRule,
  AlertRuleInput,
  AlertTimelineEvent,
  AssetCommandCreateInput,
  AssetCommandRecord,
  AssetMarkerRule,
  AssetMarkerRuleInput,
	AccountCreateInput,
	AccountRecord,
	AccountRoleBinding,
	AccountUpdateInput,
  AuditLogRecord,
  AssetDetail,
  AssetTrackPoint,
  AvailableAssetCommand,
  ClaimUnknownAsExistingDeviceInput,
  ClaimUnknownAsNewDeviceInput,
  DashboardOverview,
  Device,
  DeviceComponent,
  DeviceComponentInput,
  DeviceCreateInput,
  DeviceIdentity,
  DeviceIdentityInput,
  DeviceModel,
  DeviceModelInput,
  DeviceUpdateInput,
  DeviceVendor,
  DeviceVendorInput,
  DriverCreateInput,
	DriverAssignmentCreateInput,
	DriverAssignmentEndInput,
	DriverAssignmentRecord,
  DriverRecord,
  DriverUpdateInput,
  Fleet,
  Geofence,
  GlobalSearchParams,
  GlobalSearchResponse,
  IngestionDiagnosticItem,
  LoginResponse,
  MapProvider,
  MapProviderConfigInput,
  MapSettings,
  MediaChannel,
  MediaChannelInput,
  MediaObjectDetail,
  NotificationMarkAllResult,
  NotificationRecord,
  NotificationUnreadCount,
  OrganizationScope,
  OrganizationFleet,
  OrganizationCreateInput,
  OrganizationDetail,
  OrganizationInput,
  OrganizationListItem,
  OperationsReportSummary,
	PermissionRecord,
	RoleRecord,
  PaginatedResponse,
  ResourceListParams,
  TelemetryObservation,
  TelemetryStats,
  UnknownDevice,
  UnknownDeviceDetail,
  User,
  Vehicle,
  VehicleAsset,
} from '../types'

const api = axios.create({
  baseURL: '/api',
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => res,
  async (error) => {
    const original = error.config
    if (original?.url === '/auth/login') {
      return Promise.reject(error)
    }
    if (error.response?.status === 401 && !original._retry) {
      original._retry = true
      const refresh = localStorage.getItem('refresh_token')
      if (refresh) {
        try {
          const { data } = await axios.post('/api/auth/refresh', { refresh_token: refresh })
          localStorage.setItem('access_token', data.data.access_token)
          localStorage.setItem('refresh_token', data.data.refresh_token)
          original.headers.Authorization = `Bearer ${data.data.access_token}`
          return api(original)
        } catch {
          localStorage.removeItem('access_token')
          localStorage.removeItem('refresh_token')
          window.location.href = '/login'
        }
      } else {
        window.location.href = '/login'
      }
    }
    return Promise.reject(error)
  },
)

export default api

// ---- typed helpers ----
function extractData<T>(res: { data: { data: T } }): T {
  return res.data.data
}

function normalizePage<T>(payload: T[] | PaginatedResponse<T>): PaginatedResponse<T> {
  if (Array.isArray(payload)) {
    return {
      items: payload,
      pagination: {
        page: 1,
        page_size: payload.length || 20,
        total: payload.length,
        total_pages: payload.length ? 1 : 0,
      },
    }
  }
  return payload
}

// Auth
export function login(data: { username: string; password: string }) {
  return api.post<any, { data: { data: LoginResponse } }>('/auth/login', data).then(r => r.data.data)
}
export function refreshToken(token: string) {
  return api.post('/auth/refresh', { refresh_token: token }).then(extractData)
}

// Organization scope
export function getOrganizationScope() {
  return api.get<any, { data: { data: OrganizationScope } }>('/organization-scope').then(r => r.data.data)
}

// Dashboard
export function getDashboardOverview(params?: { organization_id?: string; recent_limit?: number }) {
  return api.get<any, { data: { data: DashboardOverview } }>('/dashboard/overview', { params }).then(r => r.data.data)
}

export function getOperationsReportSummary(params?: { organization_id?: string; from?: string; to?: string; asset_type?: string }) {
  return api.get<any, { data: { data: OperationsReportSummary } }>('/reports/operations-summary', { params }).then(r => r.data.data)
}

// Global search
export function searchGlobal(params: GlobalSearchParams) {
  const queryParams = {
    ...params,
    types: Array.isArray(params.types) ? params.types.join(',') : params.types,
  }
  return api.get<any, { data: { data: GlobalSearchResponse } }>('/search', { params: queryParams }).then(r => r.data.data)
}

// Account and access management
export function getAccountsPage(params?:ResourceListParams){return api.get<any,{data:{data:PaginatedResponse<AccountRecord>}}>('/accounts',{params}).then(r=>r.data.data)}
export function getAccount(id:string){return api.get<any,{data:{data:AccountRecord}}>(`/accounts/${id}`).then(r=>r.data.data)}
export function createAccount(input:AccountCreateInput){return api.post<any,{data:{data:AccountRecord}}>('/accounts',input).then(r=>r.data.data)}
export function updateAccount(id:string,input:AccountUpdateInput){return api.put<any,{data:{data:AccountRecord}}>(`/accounts/${id}`,input).then(r=>r.data.data)}
export function disableAccount(id:string){return api.delete(`/accounts/${id}`)}
export function enableAccount(id:string){return api.post(`/accounts/${id}/enable`)}
export function resetAccountPassword(id:string,newPassword:string){return api.post(`/accounts/${id}/reset-password`,{new_password:newPassword})}
export function getAccountRoleBindings(id:string){return api.get<any,{data:{data:AccountRoleBinding[]}}>(`/accounts/${id}/role-bindings`).then(r=>r.data.data)}
export function replaceAccountRoleBindings(id:string,bindings:AccountRoleBinding[]){return api.put<any,{data:{data:AccountRoleBinding[]}}>(`/accounts/${id}/role-bindings`,{bindings}).then(r=>r.data.data)}
export function getRolesPage(params?:ResourceListParams){return api.get<any,{data:{data:PaginatedResponse<RoleRecord>}}>('/roles',{params}).then(r=>r.data.data)}
export function getRole(id:string){return api.get<any,{data:{data:RoleRecord}}>(`/roles/${id}`).then(r=>r.data.data)}
export function createRole(input:{code:string;name:string;description?:string}){return api.post<any,{data:{data:RoleRecord}}>('/roles',input).then(r=>r.data.data)}
export function updateRole(id:string,input:{name:string;description?:string}){return api.put<any,{data:{data:RoleRecord}}>(`/roles/${id}`,input).then(r=>r.data.data)}
export function archiveRole(id:string){return api.delete(`/roles/${id}`)}
export function replaceRolePermissions(id:string,permissionIds:string[]){return api.put<any,{data:{data:RoleRecord}}>(`/roles/${id}/permissions`,{permission_ids:permissionIds}).then(r=>r.data.data)}
export function getPermissions(params?:{module?:string;keyword?:string}){return api.get<any,{data:{data:{items:PermissionRecord[]}}}>('/permissions',{params}).then(r=>r.data.data.items)}
export function getAuditLogsPage(params?:ResourceListParams){return api.get<any,{data:{data:PaginatedResponse<AuditLogRecord>}}>('/audit-logs',{params}).then(r=>r.data.data)}
export function getAuditLog(id:string){return api.get<any,{data:{data:AuditLogRecord}}>(`/audit-logs/${id}`).then(r=>r.data.data)}

// Drivers
export function getDriversPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: PaginatedResponse<DriverRecord> } }>('/drivers', { params }).then(r => r.data.data)
}
export function getDriver(id: string) {
  return api.get<any, { data: { data: DriverRecord } }>(`/drivers/${id}`).then(r => r.data.data)
}
export function createDriver(input: DriverCreateInput) {
  return api.post<any, { data: { data: DriverRecord } }>('/drivers', input).then(r => r.data.data)
}
export function updateDriver(id: string, input: DriverUpdateInput) {
  return api.put<any, { data: { data: DriverRecord } }>(`/drivers/${id}`, input).then(r => r.data.data)
}
export function disableDriver(id: string) {
  return api.delete(`/drivers/${id}`)
}
export function enableDriver(id: string) {
  return api.post(`/drivers/${id}/enable`)
}
export function suspendDriver(id: string) {
  return api.post(`/drivers/${id}/suspend`)
}
export function getDriverAssignmentsPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: PaginatedResponse<DriverAssignmentRecord> } }>('/driver-asset-assignments', { params }).then(r => r.data.data)
}
export function getDriverAssignment(id: string) {
  return api.get<any, { data: { data: DriverAssignmentRecord } }>(`/driver-asset-assignments/${id}`).then(r => r.data.data)
}
export function createDriverAssignment(input: DriverAssignmentCreateInput) {
  return api.post<any, { data: { data: DriverAssignmentRecord } }>('/driver-asset-assignments', input).then(r => r.data.data)
}
export function endDriverAssignment(id: string, input: DriverAssignmentEndInput = {}) {
  return api.post<any, { data: { data: DriverAssignmentRecord } }>(`/driver-asset-assignments/${id}/end`, input).then(r => r.data.data)
}

// Map settings
export function getMapSettings() {
  return api.get<any, { data: { data: MapSettings } }>('/map-settings').then(r => r.data.data)
}
export function getMapProviders() {
  return api.get<any, { data: { data: MapProvider[] } }>('/map-providers').then(r => r.data.data)
}
export function setDefaultMapProvider(id: string) {
  return api.post<any, { data: { data: MapSettings } }>(`/map-providers/${id}/set-default`).then(r => r.data.data)
}
export function updateMapProviderConfig(id: string, input: MapProviderConfigInput) {
  return api.put<any, { data: { data: MapProvider } }>(`/map-providers/${id}/config`, input).then(r => r.data.data)
}
export function getAssetMarkerRules() {
  return api.get<any, { data: { data: AssetMarkerRule[] } }>('/asset-marker-rules').then(r => r.data.data)
}
export function replaceAssetMarkerRules(rules: AssetMarkerRuleInput[]) {
  return api.put<any, { data: { data: AssetMarkerRule[] } }>('/asset-marker-rules', { rules }).then(r => r.data.data)
}

// Devices
export function getDeviceVendors(params?: { status?: string; keyword?: string }) {
  return api.get<any, { data: { data: DeviceVendor[] } }>('/device-vendors', { params }).then(r => r.data.data)
}
export function createDeviceVendor(input: DeviceVendorInput) {
  return api.post<any, { data: { data: DeviceVendor } }>('/device-vendors', input).then(r => r.data.data)
}
export function updateDeviceVendor(id: string, input: DeviceVendorInput) {
  return api.put<any, { data: { data: DeviceVendor } }>(`/device-vendors/${id}`, input).then(r => r.data.data)
}
export function getDeviceModels(params?: { status?: string; device_type?: string; protocol?: string; keyword?: string }) {
  return api.get<any, { data: { data: DeviceModel[] } }>('/device-models', { params }).then(r => r.data.data)
}
export function getDeviceModel(id: string) {
  return api.get<any, { data: { data: DeviceModel } }>(`/device-models/${id}`).then(r => r.data.data)
}
export function createDeviceModel(input: DeviceModelInput) {
  return api.post<any, { data: { data: DeviceModel } }>('/device-models', input).then(r => r.data.data)
}
export function updateDeviceModel(id: string, input: DeviceModelInput) {
  return api.put<any, { data: { data: DeviceModel } }>(`/device-models/${id}`, input).then(r => r.data.data)
}
export function getDevicesPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: Device[] | PaginatedResponse<Device> } }>('/devices', { params })
    .then(r => normalizePage(r.data.data))
}
export function getDevices(params?: Record<string, any>) {
  return api.get<any, { data: { data: Device[] | PaginatedResponse<Device> } }>('/devices', { params })
    .then(r => normalizePage(r.data.data).items)
}
export function getIngestionDiagnosticsPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: PaginatedResponse<IngestionDiagnosticItem> } }>('/ingestion-diagnostics', { params }).then(r => r.data.data)
}
export function getDevice(id: string) {
  return api.get<any, { data: { data: Device } }>(`/devices/${id}`).then(r => r.data.data)
}
export function createDevice(data: DeviceCreateInput) {
  return api.post<any, { data: { data: Device } }>('/devices', data).then(r => r.data.data)
}
export function updateDevice(id: string, data: DeviceUpdateInput) {
  return api.put<any, { data: { data: Device } }>(`/devices/${id}`, data).then(r => r.data.data)
}
export function deleteDevice(id: string) {
  return api.delete(`/devices/${id}`).then(extractData)
}
export function getDeviceIdentities(id: string) {
  return api.get<any, { data: { data: DeviceIdentity[] } }>(`/devices/${id}/identities`).then(r => r.data.data)
}
export function createDeviceIdentity(id: string, data: DeviceIdentityInput) {
  return api.post<any, { data: { data: DeviceIdentity } }>(`/devices/${id}/identities`, data).then(r => r.data.data)
}
export function getDeviceComponents(id: string) {
  return api.get<any, { data: { data: DeviceComponent[] } }>(`/devices/${id}/components`).then(r => r.data.data)
}
export function createDeviceComponent(id: string, data: DeviceComponentInput) {
  return api.post<any, { data: { data: DeviceComponent } }>(`/devices/${id}/components`, data).then(r => r.data.data)
}
export function createDeviceMediaChannel(id: string, data: MediaChannelInput) {
  return api.post<any, { data: { data: MediaChannel } }>(`/devices/${id}/media-channels`, data).then(r => r.data.data)
}
export function bindDeviceAsset(id: string, data: { asset_id: string; binding_role?: string; notes?: string }) {
  return api.post<any, { data: { data: Device } }>(`/devices/${id}/asset-binding`, data).then(r => r.data.data)
}
export function unbindDeviceAsset(id: string) {
  return api.delete<any, { data: { data: Device } }>(`/devices/${id}/asset-binding`).then(r => r.data.data)
}
export function getDeviceLocation(deviceId: string) {
  return api.get<any, { data: { data: TelemetryObservation } }>(`/devices/${deviceId}/location`).then(r => r.data.data)
}
export function getDeviceTrack(deviceId: string, params?: { from?: string; to?: string }) {
  return api.get<any, { data: { data: TelemetryObservation[] } }>(`/devices/${deviceId}/track`, { params }).then(r => r.data.data)
}
export function getDeviceStats(deviceId: string, params?: { from?: string; to?: string }) {
  return api.get<any, { data: { data: TelemetryStats } }>(`/devices/${deviceId}/stats`, { params }).then(r => r.data.data)
}

// Vehicles
export function getVehicles(params?: Record<string, any>) {
  return api.get<any, { data: { data: VehicleAsset[] } }>('/vehicles', { params }).then(r => r.data.data)
}
export function getVehicle(id: string) {
  return api.get<any, { data: { data: VehicleAsset } }>(`/vehicles/${id}`).then(r => r.data.data)
}
export function createVehicle(data: any) {
  return api.post<any, { data: { data: Vehicle } }>('/vehicles', data).then(r => r.data.data)
}
export function updateVehicle(id: string, data: any) {
  return api.put<any, { data: { data: Vehicle } }>(`/vehicles/${id}`, data).then(r => r.data.data)
}
export function deleteVehicle(id: string) {
  return api.delete(`/vehicles/${id}`).then(extractData)
}

// Assets
export function getAssetsPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: VehicleAsset[] | PaginatedResponse<VehicleAsset> } }>('/assets', { params })
    .then(r => normalizePage(r.data.data))
}
export function getAssets(params?: Record<string, any>) {
  return api.get<any, { data: { data: VehicleAsset[] | PaginatedResponse<VehicleAsset> } }>('/assets', { params })
    .then(r => normalizePage(r.data.data).items)
}
export function getAssetDetail(id: string) {
  return api.get<any, { data: { data: AssetDetail } }>(`/assets/${id}`).then(r => r.data.data)
}
export function getAssetTrack(id: string, params?: { from?: string; to?: string }) {
  return api.get<any, { data: { data: AssetTrackPoint[] } }>(`/assets/${id}/track`, { params }).then(r => r.data.data)
}
export function getAssetAvailableCommands(id: string) {
  return api.get<any, { data: { data: AvailableAssetCommand[] } }>(`/assets/${id}/commands/available`).then(r => r.data.data)
}
export function createAssetCommand(id: string, input: AssetCommandCreateInput) {
  return api.post<any, { data: { data: AssetCommandRecord } }>(`/assets/${id}/commands`, input).then(r => r.data.data)
}
export function getCommandsPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: PaginatedResponse<AssetCommandRecord> } }>('/commands', { params }).then(r => r.data.data)
}
export function getCommand(id: string) {
  return api.get<any, { data: { data: AssetCommandRecord } }>(`/commands/${id}`).then(r => r.data.data)
}
export function cancelCommand(id: string, reason?: string) {
  return api.post<any, { data: { data: AssetCommandRecord } }>(`/commands/${id}/cancel`, { reason }).then(r => r.data.data)
}
export function retryCommand(id: string) {
  return api.post<any, { data: { data: AssetCommandRecord } }>(`/commands/${id}/retry`).then(r => r.data.data)
}

// Organizations
export function getOrganizationsPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: OrganizationListItem[] | PaginatedResponse<OrganizationListItem> } }>('/organizations', { params })
    .then(r => normalizePage(r.data.data))
}
export function getOrganizationDetail(id: string) {
  return api.get<any, { data: { data: OrganizationDetail } }>(`/organizations/${id}`).then(r => r.data.data)
}
export function createOrganization(data: OrganizationCreateInput) {
  return api.post<any, { data: { data: OrganizationListItem } }>('/organizations', data).then(r => r.data.data)
}
export function updateOrganization(id: string, data: OrganizationInput) {
  return api.put<any, { data: { data: OrganizationListItem } }>(`/organizations/${id}`, data).then(r => r.data.data)
}
export function archiveOrganization(id: string) {
  return api.delete(`/organizations/${id}`)
}

// Fleet compatibility
export function getFleets() {
  return api.get<any, { data: { data: OrganizationFleet[] } }>('/fleets').then(r => r.data.data)
}
export function getFleet(id: string) {
  return api.get<any, { data: { data: OrganizationFleet } }>(`/fleets/${id}`).then(r => r.data.data)
}
export function createFleet(data: any) {
  return api.post<any, { data: { data: Fleet } }>('/fleets', data).then(r => r.data.data)
}
export function updateFleet(id: string, data: any) {
  return api.put<any, { data: { data: Fleet } }>(`/fleets/${id}`, data).then(r => r.data.data)
}
export function deleteFleet(id: string) {
  return api.delete(`/fleets/${id}`).then(extractData)
}

// Alerts
export function getAlertsPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: AlertListItem[] | PaginatedResponse<AlertListItem> } }>('/alerts', { params })
    .then(r => normalizePage(r.data.data))
}
export function getAlerts(params?: Record<string, any>) {
  return api.get<any, { data: { data: Alert[] | PaginatedResponse<AlertListItem> } }>('/alerts', { params })
    .then(r => normalizePage(r.data.data).items)
}
export function getAlertDetail(id: string) {
  return api.get<any, { data: { data: AlertDetail } }>(`/alerts/${id}`).then(r => r.data.data)
}
export function getAlertEvents(id: string) {
  return api.get<any, { data: { data: AlertTimelineEvent[] } }>(`/alerts/${id}/events`).then(r => r.data.data)
}
export function getMedia(id: string) {
  return api.get<any, { data: { data: MediaObjectDetail } }>(`/media/${id}`).then(r => r.data.data)
}
export function getMediaPreviewBlob(id: string) {
  return api.get<Blob, { data: Blob }>(`/media/${id}/preview`, { responseType: 'blob' }).then(r => r.data)
}
export function acknowledgeAlert(id: string, input: AlertActionInput = {}) {
  return api.patch<any, { data: { data: AlertDetail } }>(`/alerts/${id}/acknowledge`, input).then(r => r.data.data)
}
export function commentAlert(id: string, input: Required<Pick<AlertActionInput, 'comment'>>) {
  return api.post<any, { data: { data: AlertTimelineEvent } }>(`/alerts/${id}/comments`, input).then(r => r.data.data)
}
export function closeAlert(id: string, input: AlertActionInput = {}) {
  return api.patch<any, { data: { data: AlertDetail } }>(`/alerts/${id}/close`, input).then(r => r.data.data)
}

// Alert rules
export function getAlertRulesPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: AlertRule[] | PaginatedResponse<AlertRule> } }>('/alert-rules', { params })
    .then(r => normalizePage(r.data.data))
}
export function getAlertRules() {
  return api.get<any, { data: { data: AlertRule[] | PaginatedResponse<AlertRule> } }>('/alert-rules')
    .then(r => normalizePage(r.data.data).items)
}
export function createAlertRule(data: AlertRuleInput) {
  return api.post<any, { data: { data: AlertRule } }>('/alert-rules', data).then(r => r.data.data)
}
export function updateAlertRule(id: string, data: AlertRuleInput) {
  return api.put<any, { data: { data: AlertRule } }>(`/alert-rules/${id}`, data).then(r => r.data.data)
}

// Notifications
export function getNotifications(params?: { status?: string; limit?: number }) {
  return api.get<any, { data: { data: NotificationRecord[] } }>('/notifications', { params }).then(r => r.data.data)
}
export function getUnreadNotificationCount() {
  return api.get<any, { data: { data: NotificationUnreadCount } }>('/notifications/unread-count').then(r => r.data.data)
}
export function markNotificationRead(id: string) {
  return api.patch<any, { data: { data: NotificationRecord } }>(`/notifications/${id}/read`).then(r => r.data.data)
}
export function markAllNotificationsRead() {
  return api.patch<any, { data: { data: NotificationMarkAllResult } }>('/notifications/read-all').then(r => r.data.data)
}

// Geofences
export function getGeofencesPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: Geofence[] | PaginatedResponse<Geofence> } }>('/geofences', { params })
    .then(r => normalizePage(r.data.data))
}
export function getGeofences() {
  return api.get<any, { data: { data: Geofence[] | PaginatedResponse<Geofence> } }>('/geofences')
    .then(r => normalizePage(r.data.data).items)
}
export function getGeofence(id: string) {
  return api.get<any, { data: { data: Geofence } }>(`/geofences/${id}`).then(r => r.data.data)
}
export function createGeofence(data: any) {
  return api.post('/geofences', data).then(extractData)
}
export function updateGeofence(id: string, data: any) {
  return api.put(`/geofences/${id}`, data).then(extractData)
}
export function deleteGeofence(id: string) {
  return api.delete(`/geofences/${id}`).then(extractData)
}

// Unknown devices
export function getUnknownDevicesPage(params?: ResourceListParams) {
  return api.get<any, { data: { data: UnknownDevice[] | PaginatedResponse<UnknownDevice> } }>('/unknown-devices', { params })
    .then(r => normalizePage(r.data.data))
}
export function getUnknownDevices(params?: { status?: string }) {
  return api.get<any, { data: { data: UnknownDevice[] | PaginatedResponse<UnknownDevice> } }>('/unknown-devices', { params })
    .then(r => normalizePage(r.data.data).items)
}
export function getUnknownDevice(id: string) {
  return api.get<any, { data: { data: UnknownDeviceDetail } }>(`/unknown-devices/${id}`).then(r => r.data.data)
}
export function ignoreUnknownDevice(id: string) {
  return api.post<any, { data: { data: UnknownDevice } }>(`/unknown-devices/${id}/ignore`).then(r => r.data.data)
}
export function blockUnknownDevice(id: string) {
  return api.post<any, { data: { data: UnknownDevice } }>(`/unknown-devices/${id}/block`).then(r => r.data.data)
}
export function claimUnknownDevice(id: string, data: { device_id: string; identity_id: string }) {
  return api.post<any, { data: { data: UnknownDevice } }>(`/unknown-devices/${id}/claim`, data).then(r => r.data.data)
}
export function claimUnknownDeviceAsNewDevice(id: string, data: ClaimUnknownAsNewDeviceInput) {
  return api.post<any, { data: { data: UnknownDevice } }>(`/unknown-devices/${id}/claim-new-device`, data).then(r => r.data.data)
}
export function claimUnknownDeviceAsExistingDevice(id: string, data: ClaimUnknownAsExistingDeviceInput) {
  return api.post<any, { data: { data: UnknownDevice } }>(`/unknown-devices/${id}/claim-existing-device`, data).then(r => r.data.data)
}
export function bindClaimedUnknownDeviceAsset(id: string, data: { asset_id: string; status?: string }) {
  return api.post<any, { data: { data: UnknownDevice } }>(`/unknown-devices/${id}/bind-asset`, data).then(r => r.data.data)
}

// Users
export function getUsers() {
  return api.get<any, { data: { data: User[] } }>('/users').then(r => r.data.data)
}
export function createUser(data: any) {
  return api.post('/users', data).then(extractData)
}
export function deleteUser(id: string) {
  return api.delete(`/users/${id}`).then(extractData)
}

// Roles
export function getRoles() {
  return api.get('/roles').then(extractData)
}
export function assignPermissions(roleId: string, data: any) {
  return api.post(`/roles/${roleId}/permissions`, data).then(extractData)
}
