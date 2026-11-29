export interface Pagination {
  page: number
  page_size: number
  total: number
  total_pages: number
}

export interface PaginatedResponse<T> {
  items: T[]
  pagination: Pagination
}

export interface ResourceListParams {
  page?: number
  page_size?: number
  keyword?: string
  status?: string
  organization_id?: string
  sort?: string
  [key: string]: string | number | boolean | null | undefined
}

export type AccountStatus = 'active' | 'disabled' | 'locked'
export interface AccountRecord { id:string;tenant_id:string;tenant_slug?:string;username:string;email?:string;phone?:string;display_name?:string;locale:string;timezone:string;status:AccountStatus;last_login_at?:string|null;role_codes:string[];scope_types:string[];permissions?:string[];created_at:string;updated_at:string }
export interface AccountCreateInput { username:string;password:string;display_name:string;email?:string;phone?:string;locale?:string;timezone?:string }
export interface AccountUpdateInput { display_name:string;email?:string;phone?:string;locale:string;timezone:string }
export interface PermissionRecord { id:string;name:string;code:string;module:string;description:string;created_at?:string }
export interface RoleRecord { id:string;name:string;tenant_id:string;code:string;description?:string;is_system:boolean;status:'active'|'archived';permissions?:PermissionRecord[];permission_count?:number;account_binding_count:number;created_at:string;updated_at:string }
export interface AccountRoleBinding { role_id:string;role_code?:string;role_name?:string;scope_type:'tenant'|'organization';scope_id?:string|null;scope_name?:string }

export interface AuditLogRecord {
  id: string
  tenant_id: string
  actor_account_id?: string | null
  actor_username?: string
  actor_display_name?: string
  action: string
  resource_type: string
  resource_id?: string | null
  occurred_at: string
  ip_address?: string
  user_agent?: string
  before_data?: unknown
  after_data?: unknown
  metadata?: unknown
}

export interface DashboardOverview {
  scope: {
    tenant_id: string
    organization_id?: string | null
    organization_name?: string
    scope_kind: 'tenant' | 'organization'
  }
  scope_summary?: DashboardScopeSummary
  sections: {
    assets: DashboardAssetSection
    devices: DashboardDeviceSection
    alerts: DashboardAlertSection
    unknown_devices: DashboardUnknownDeviceSection
    notifications: DashboardNotificationSection
  }
  metrics?: DashboardMetric[]
  work_items?: DashboardWorkItem[]
  quick_links: DashboardQuickLink[]
  quick_actions?: DashboardQuickLink[]
  generated_at: string
}

export interface DashboardScopeSummary {
  tenant_id: string
  organization_id?: string | null
  organization_name?: string
  scope_kind: 'tenant' | 'organization'
}

export interface DashboardDeepLink {
  resource: string
  href: string
  filters?: Record<string, string>
}

export interface DashboardMetric {
  key: string
  label_key: string
  value: number
  severity?: string
  link?: DashboardDeepLink
}

export interface OperationsReportSummary {
  generated_at: string
  from: string
  to: string
  assets: DashboardAssetSection
  open_alerts: number
  new_alerts: number
  closed_alerts: number
  reporting_assets: number
  alert_types: Array<{ type: string; count: number }>
  top_alert_assets: Array<{ asset_id: string; asset_name?: string; asset_code?: string; count: number }>
  recent_asset_reports: Array<{ asset_id: string; asset_name?: string; asset_code?: string; last_telemetry_at: string }>
}

export interface DashboardWorkItem {
  id: string
  key: string
  resource: string
  title: string
  subtitle?: string
  status?: string
  severity?: string
  occurred_at: string
  link?: DashboardDeepLink
}

export interface DashboardAssetSection {
  visible: boolean
  total: number
  online: number
  offline: number
  alerting: number
}

export interface DashboardDeviceSection {
  visible: boolean
  total: number
  online: number
  offline: number
  stale: number
}

export interface DashboardAlertSection {
  visible: boolean
  open: number
  active: number
  acknowledged: number
  closed_today: number
  recent: DashboardRecentAlert[]
}

export interface DashboardUnknownDeviceSection {
  visible: boolean
  open: number
  recent: DashboardRecentUnknownDevice[]
}

export interface DashboardNotificationSection {
  visible: boolean
  unread: number
  recent: DashboardRecentNotification[]
}

export interface DashboardRecentAlert {
  id: string
  title: string
  type: string
  severity: string
  status: string
  asset_id?: string | null
  asset_name?: string
  asset_code?: string
  device_name?: string
  last_seen_at: string
}

export interface DashboardRecentUnknownDevice {
  id: string
  protocol: string
  identity_type: string
  normalized_value: string
  status: string
  last_seen_at: string
}

export interface DashboardRecentNotification {
  id: string
  alert_id?: string | null
  channel: string
  status: string
  title: string
  created_at: string
}

export interface DashboardQuickLink {
  key: string
  label_key: string
  path: string
  permission: string
  resource?: string
  href?: string
  filters?: Record<string, string>
}

export type GlobalSearchResultType = 'asset' | 'device' | 'driver' | 'alert'

export interface GlobalSearchResult {
  type: GlobalSearchResultType
  id: string
  title: string
  subtitle?: string
  status?: string
  matched_field?: string
  href: string
}

export interface GlobalSearchResponse {
  query: string
  items: GlobalSearchResult[]
}

export interface GlobalSearchParams {
  q: string
  limit?: number
  types?: GlobalSearchResultType[] | string
  organization_id?: string
}

export type DriverStatus = 'active' | 'suspended' | 'inactive'
export type DriverLicenseStatus = 'valid' | 'expiring' | 'expired' | 'missing'
export interface DriverAssignmentSummary {
  assignment_id: string
  asset_id: string
  asset_code: string
  asset_name: string
  assignment_type: 'primary' | 'temporary' | 'shift'
  effective_from: string
  effective_to?: string | null
}
export interface DriverRecord {
  id: string
  person_id: string
  tenant_id: string
  org_id?: string | null
  org_name?: string
  name: string
  phone?: string
  email?: string
  employee_no?: string
  person_status: 'active' | 'inactive'
  driver_status: DriverStatus
  license_no?: string
  license_class?: string
  license_expiry?: string | null
  license_status: DriverLicenseStatus
  active_assignment_count: number
  current_assets?: DriverAssignmentSummary[]
  created_at: string
  updated_at: string
}
export interface DriverCreateInput {
  org_id: string | null
  name: string
  phone: string
  email: string
  employee_no: string
  license_no: string
  license_class: string
  license_expiry: string | null
}
export type DriverUpdateInput = Omit<DriverCreateInput, 'employee_no'>
export type DriverAssignmentType = 'primary' | 'temporary' | 'shift'
export type DriverAssignmentStatus = 'current' | 'upcoming' | 'ended'
export interface DriverAssignmentRecord {
  id: string
  tenant_id: string
  driver_id: string
  person_id: string
  driver_name: string
  employee_no?: string
  driver_org_id?: string | null
  driver_org_name?: string
  asset_id: string
  asset_code: string
  asset_name: string
  asset_org_id?: string | null
  asset_org_name?: string
  assignment_type: DriverAssignmentType
  status: DriverAssignmentStatus
  effective_from: string
  effective_to?: string | null
  created_at: string
  updated_at: string
}
export interface DriverAssignmentCreateInput {
  driver_id: string
  asset_id: string
  assignment_type: DriverAssignmentType
  effective_from: string
  effective_to: string | null
}
export interface DriverAssignmentEndInput { effective_to?: string | null }

export type ResourceSort = string

export type ResourceQuery = ResourceListParams

export type ResourceListState = 'idle' | 'loading' | 'empty' | 'error' | 'no_scope' | 'unauthorized'

export interface RuntimeSummary {
  freshness_status: 'fresh' | 'stale' | 'missing'
  freshness_reason: string
  latest_telemetry_at?: string | null
  last_received_at?: string | null
  data_age_seconds?: number | null
  data_delay_seconds?: number | null
  source_device_id?: string | null
  source_device_name?: string | null
}

export interface DeviceDiagnostics {
  platform_device_id?: string
  preferred_protocol?: string
  protocol_identity?: string
  protocol_identity_type?: string
  online_status?: string
  last_seen_at?: string | null
  last_telemetry_at?: string | null
  last_received_at?: string | null
  last_command_type?: string
  last_command_status?: string
  last_command_failure?: string
  last_command_at?: string | null
}

export interface DeviceVendor {
  id: string
  code: string
  name: string
  status: string
  metadata?: Record<string, any>
  created_at?: string
  updated_at?: string
}

export interface DeviceVendorInput {
  code?: string
  name: string
  status?: string
  metadata?: Record<string, any>
}

export interface DeviceModel {
  id: string
  vendor: DeviceVendor
  model_code: string
  name: string
  device_type: string
  supported_protocols: string[]
  capabilities: Record<string, any>
  status: string
  metadata?: Record<string, any>
  created_at?: string
  updated_at?: string
}

export interface DeviceModelInput {
  vendor_id: string
  model_code?: string
  name: string
  device_type: string
  supported_protocols: string[]
  capabilities: Record<string, any>
  status?: string
  metadata?: Record<string, any>
}

export interface Device {
  id: string
  name: string
  imei?: string
  device_id: string
  phone?: string
  protocol?: string
  protocol_hint?: string
  model_code?: string
  device_type?: string
  serial_no?: string
  status: string
  lifecycle_status?: string
  vehicle_id?: string | null
  tenant_id?: string
  identities?: DeviceIdentity[]
  components?: DeviceComponent[]
  media_channels?: MediaChannel[]
  bound_asset?: BoundAsset | null
  runtime?: RuntimeSummary | null
  latest_telemetry?: TelemetryObservation | null
  /** Newest telemetry time from the device list; null means the device has never reported. */
  latest_telemetry_at?: string | null
  diagnostics?: DeviceDiagnostics | null
  created_at?: string
  updated_at?: string
}

export type MediaPreviewStatus = 'available' | 'unavailable' | 'unsupported'

export type MediaPreviewKind = 'image' | 'video' | 'audio' | 'none'

export interface MediaPreview {
  status: MediaPreviewStatus
  kind: MediaPreviewKind
  url?: string
}

export interface MediaChannel {
  id: string
  channel_no: string
  name?: string
  channel_type?: string
  status: string
  component_id?: string | null
  component_name?: string
}

export interface MediaChannelInput {
  component_id?: string | null
  channel_no: string
  name?: string
  channel_type: string
  status?: string
}

export interface MediaEvidence {
  id: string
  media_type: string
  asset_id?: string | null
  device_id?: string | null
  driver_id?: string | null
  event_id?: string | null
  alert_id?: string | null
  channel?: MediaChannel | null
  started_at?: string | null
  ended_at?: string | null
  duration_seconds?: number | null
  preview: MediaPreview
  metadata: Record<string, unknown>
}

export type MediaObjectDetail = MediaEvidence

export interface DeviceIdentity {
  id: string
  protocol: string
  identity_type: string
  raw_value: string
  normalized_value?: string
  status: string
}

export interface DeviceIdentityInput {
  protocol?: string
  identity_type: string
  raw_value: string
  status?: string
}

export interface DeviceCreateInput {
  name: string
  serial_no?: string
  model_id?: string
  model_code?: string
  protocol_hint?: string
  protocol?: string
  status?: string
  lifecycle_status?: string
  primary_identity_type?: string
  primary_identity_value?: string
  bound_asset_id?: string
  identities?: DeviceIdentityInput[]
}

export interface DeviceUpdateInput {
  name?: string
  serial_no?: string
  model_code?: string
  protocol_hint?: string
  protocol?: string
  status?: string
  lifecycle_status?: string
  phone?: string
}

export interface DeviceComponent {
  id: string
  component_type: string
  channel_no?: string
  name?: string
  semantic_type?: string
  bus_type?: string
  direction?: string
  unit?: string
  status: string
}

export interface DeviceComponentInput {
  component_type: string
  channel_no: string
  name?: string
  semantic_type: string
  bus_type?: string
  direction?: string
  unit?: string
  status?: string
}

export interface BoundAsset {
  id: string
  asset_type: string
  code: string
  name: string
}

export interface OrganizationScopeNode {
  id: string
  parent_id?: string | null
  code: string
  name: string
  type: string
  path: string
  status: string
}

export interface DirectScope {
  scope_type: string
  scope_id?: string | null
}

export interface OrganizationScope {
  tenant_id: string
  has_tenant_scope: boolean
  allow_unassigned_resources?: boolean
  allow_unknown_devices?: boolean
  direct_scopes: DirectScope[]
  root_organization_ids: string[]
  organization_ids: string[]
  organizations: OrganizationScopeNode[]
  asset_group_ids?: string[]
  asset_ids?: string[]
  device_ids?: string[]
}

export interface VehicleAsset {
  id: string
  code?: string
  name?: string
  plate_no?: string
  fleet_id?: string | null
  org_id?: string | null
  org_name?: string
  model?: string
  brand?: string
  color?: string
  year?: number
  device_id?: string | null
  tenant_id?: string
  status?: string
  lifecycle_status?: string
  created_at?: string
  updated_at?: string
  plate?: string
  vin?: string
  current_device_id?: string | null
  asset_type?: string
  online_status?: string
  motion_status?: string
  last_telemetry_at?: string | null
  current_state?: AssetState | null
  bound_device_count?: number
  open_alert_count?: number
  highest_alert_severity?: string
}

export type Vehicle = VehicleAsset

export type OrganizationType = 'company' | 'department' | 'fleet' | 'project' | 'region'
export type OrganizationStatus = 'active' | 'inactive' | 'archived'

export interface OrganizationListItem {
  id: string
  tenant_id: string
  parent_id?: string | null
  code: string
  name: string
  path: string
  type: OrganizationType
  depth: number
  status: OrganizationStatus
  created_at: string
  updated_at: string
}

export interface OrganizationDetail extends OrganizationListItem {
  parent_name: string
  direct_child_count: number
  descendant_count: number
  direct_asset_count: number
  account_scope_count: number
}

export interface OrganizationInput {
  name: string
  type: OrganizationType
  status: 'active' | 'inactive'
}

export interface OrganizationCreateInput {
  parent_id: string
  name: string
  code: string
  type: OrganizationType
}

export interface OrganizationFleet {
  id: string
  parent_id?: string | null
  code?: string
  name: string
  path?: string
  type?: 'fleet'
  depth?: number
  description?: string
  tenant_id?: string
  status?: string
  created_at?: string
  updated_at?: string
}

export type Fleet = OrganizationFleet

export interface Alert {
  id: string
  asset_id?: string | null
  event_id?: string | null
  rule_id?: string | null
  device_id?: string
  type: string
  severity: string
  status?: string
  title?: string
  detail: string
  acknowledged: boolean
  acknowledged_by?: string | null
  acknowledged_at?: string | null
  ts?: string
  triggered_at?: string
  last_seen_at?: string
  metadata?: Record<string, any>
  tenant_id?: string
  created_at: string
}

export interface AlertListItem extends Alert {
  asset_name?: string
  asset_code?: string
  device_name?: string
  rule_name?: string
}

export interface AlertTimelineEvent {
  id: string
  alert_id: string
  event_type: string
  actor_account_id?: string | null
  actor_display_name?: string | null
  occurred_at: string
  payload: Record<string, any>
}

export interface AlertDetail {
  alert: AlertListItem
  asset?: {
    id: string
    code?: string
    name?: string
    asset_type?: string
    org_id?: string | null
    org_name?: string
  } | null
  device?: {
    id: string
    name?: string
    device_type?: string
    protocol?: string
    model_code?: string
  } | null
  rule?: {
    id: string
    name?: string
    type?: string
    severity?: string
  } | null
  event?: {
    id: string
    event_type?: string
    ts?: string
  } | null
  media_hints?: Array<{
    media_type: string
    channel_no?: string
    status?: string
  }>
  media_evidence?: MediaEvidence[]
  asset_runtime?: RuntimeSummary | null
  device_runtime?: RuntimeSummary | null
}

export interface AlertActionInput {
  comment?: string
}

export interface AlertRule {
  id: string
  code?: string
  name: string
  type: string
  severity: string
  enabled: boolean
  condition: Record<string, any>
  schedule?: Record<string, any>
  dedup_window_seconds?: number
  metadata?: Record<string, any>
  tenant_id?: string
  created_at?: string
  updated_at?: string
}

export interface AlertRuleInput {
  code?: string
  name: string
  type: string
  severity: string
  enabled?: boolean
  condition: Record<string, any>
  schedule?: Record<string, any>
  dedup_window_seconds?: number
  metadata?: Record<string, any>
}

export interface NotificationRecord {
  id: string
  tenant_id: string
  account_id?: string | null
  alert_id?: string | null
  rule_id?: string | null
  channel: 'web' | 'email' | 'sms'
  status: 'pending' | 'delivered' | 'read' | 'skipped' | 'failed'
  title: string
  body?: string
  payload: Record<string, any>
  created_at: string
  delivered_at?: string | null
  read_at?: string | null
}

export interface NotificationUnreadCount {
  unread_count: number
}

export interface NotificationMarkAllResult {
  updated_count: number
}

export interface Geofence {
  id: string
  name: string
  description?: string
  type?: string
  status?: string
  geometry?: any
  coord_system?: string
  display_geometry?: any
  display_coord_system?: string
  scopes?: GeofenceScope[]
  tenant_id?: string
  created_at?: string
  updated_at?: string
}

export interface GeofenceScope {
  id: string
  scope_type: string
  scope_id: string
  include_descendants: boolean
}

export interface GeoPosition {
  latitude: number
  longitude: number
  coord_system?: string
}

export interface GeoJSONPoint {
  type: 'Point'
  coordinates: [number, number]
  coord_system?: string
}

// Browser-side SDK config returned by GET /map-settings. It never carries the AMap security code.
export interface MapSDKConfig {
  kind: 'amap_js' | 'bmapgl' | 'google_maps_js' | string
  key: string
  version?: string
  service_host?: string
  expires_at?: string
}

export interface MapSettings {
  provider: string
  style_url?: string | null
  tile_url_template: string
  display_coord_system: string
  attribution: string
  requires_coordinate_correction: boolean
  adapter_kind?: string
  render_mode?: string
  runtime_warning?: string
  sdk?: MapSDKConfig
}

export interface MapProvider {
  id: string
  code: string
  name: string
  provider_type: string
  enabled: boolean
  is_default: boolean
  renderable: boolean
  adapter_kind?: string
  render_mode?: string
  runtime_warning?: string
  credential_required: boolean
  credential_status: string
  required_secret_keys?: string[]
  missing_secret_keys?: string[]
  readiness?: string
  readiness_reason?: string
  credential_mask: Record<string, any>
  public_config: Record<string, any>
  style_url?: string | null
  tile_url_template: string
  display_coord_system: string
  attribution: string
  requires_coordinate_correction: boolean
  metadata: Record<string, any>
}

export interface MapProviderConfigInput {
  enabled: boolean
  public_config?: Record<string, any>
  secret_config?: Record<string, string>
  clear_secret_keys?: string[]
}

export type AssetMarkerStateKey = 'alert_active' | 'stale' | 'offline' | 'online_moving' | 'online_stopped' | 'unknown'

export interface AssetMarkerRule {
  id: string
  tenant_id?: string
  asset_type: string
  state_key: AssetMarkerStateKey
  icon_key: string
  color: string
  priority: number
  label: string
  description: string
  enabled: boolean
  created_at?: string
  updated_at?: string
}

export interface AssetMarkerRuleInput {
  id?: string
  asset_type: string
  state_key: AssetMarkerStateKey
  icon_key: string
  color: string
  priority: number
  label: string
  description: string
  enabled: boolean
}

export interface TelemetryObservation {
  device_id: string
  asset_id?: string | null
  ts: string
  latitude: number
  longitude: number
  position?: GeoPosition
  display_position?: GeoPosition | null
  altitude?: number
  speed: number
  heading: number
  ignition?: boolean
  odometer?: number
  fuel_level?: number | null
  temperature?: number | null
  satellites?: number
  raw_protocol?: string
}

export interface AssetState {
  asset_id: string
  last_telemetry_at?: string | null
  position?: GeoJSONPoint | null
  display_position?: GeoJSONPoint | null
  speed?: number | null
  heading?: number | null
  altitude?: number | null
  online_status?: string
  motion_status?: string
  ignition?: boolean | null
  fuel_level?: number | null
  battery_level?: number | null
  odometer?: number | null
  current_device_id?: string | null
  runtime?: RuntimeSummary | null
  updated_at?: string
}

export interface BoundDeviceDetail {
  binding_role: string
  status: string
  device: Device
  runtime?: RuntimeSummary | null
}

export type AssetCommandType = 'request_location_once' | 'set_position_report_interval' | 'start_live_video' | 'stop_live_video'

export interface AvailableAssetCommand {
  command_type: AssetCommandType
  label: string
  device_id: string
  device_name?: string
  device_protocol?: string
  protocol_device_id?: string
  binding_role?: string
  unavailable_reason?: string
}

export interface AssetCommandAttempt {
  id: string
  attempt_no: number
  gateway_id?: string
  protocol?: string
  protocol_command?: string
  correlation_id?: string
  status: string
  request_payload?: Record<string, any>
  error_message?: string
  sent_at: string
}

export interface AssetCommandResponse {
  id: string
  attempt_id?: string | null
  response_type: string
  status: string
  success: boolean
  response_payload?: Record<string, any>
  failure_reason?: string
  received_at: string
}

export interface AssetCommandRecord {
  id: string
  tenant_id: string
  asset_id: string
  asset_code?: string
  asset_name?: string
  device_id: string
  device_name?: string
  protocol_device_id?: string
  command_type: AssetCommandType
  status: string
  params?: Record<string, any>
  result?: Record<string, any>
  failure_reason?: string
  protocol?: string
  protocol_command?: string
  correlation_id?: string
  client_request_id?: string
  created_by?: string | null
  queued_at: string
  sent_at?: string | null
  acknowledged_at?: string | null
  completed_at?: string | null
  expires_at?: string | null
  created_at: string
  updated_at: string
  attempts?: AssetCommandAttempt[]
  responses?: AssetCommandResponse[]
  live_stream?: MediaStreamSession | null
}

export interface AssetCommandCreateInput {
  command_type: AssetCommandType
  device_id?: string
  params?: Record<string, any>
  client_request_id?: string
}

export interface IngestionDiagnosticItem {
  kind: 'device' | 'unknown_device'
  device_id?: string
  unknown_device_id?: string
  device_name?: string
  model_code?: string
  device_type?: string
  capability_summary?: string[]
  asset_id?: string
  asset_name?: string
  asset_code?: string
  protocol?: string
  protocol_identity?: string
  identity_type?: string
  connection_status?: string
  diagnostic_status: string
  diagnostic_statuses?: string[]
  last_seen_at?: string
  last_connected_at?: string
  last_disconnected_at?: string
  last_protocol_message_at?: string
  last_gateway_publish_at?: string
  last_telemetry_written_at?: string
  last_remote_addr?: string
  last_error_at?: string
  last_error_stage?: string
  last_error_summary?: string
  last_telemetry_at?: string
  last_received_at?: string
  last_command_type?: string
  last_command_status?: string
  last_command_failure?: string
  last_command_at?: string
  last_alert_type?: string
  last_alert_status?: string
  open_alert_count?: number
  media_channel_count?: number
  live_stream_status?: string
  first_seen_at?: string
  seen_count?: number
  sample_payload?: Record<string, any>
}

export interface MediaStreamSession {
  id: string
  asset_id?: string | null
  device_id: string
  channel_id?: string | null
  channel_no?: string
  command_id?: string | null
  stop_command_id?: string | null
  requested_by?: string | null
  stream_url?: string
  status: string
  started_at?: string | null
  ended_at?: string | null
  expires_at?: string | null
  failure_reason?: string
  metadata?: Record<string, any>
  created_at: string
  updated_at: string
}

export interface AssetDetail {
  asset: VehicleAsset
  current_state?: AssetState | null
  bound_devices: BoundDeviceDetail[]
  open_alerts: Alert[]
}

export interface AssetTrackPoint {
  ts: string
  device_id: string
  position: GeoJSONPoint
  display_position?: GeoJSONPoint | null
  speed?: number
  heading?: number
  ignition?: boolean | null
  quality?: {
    source?: string
    late?: boolean
    [key: string]: any
  }
}

export interface UnknownDevice {
  id: string
  tenant_hint?: string | null
  tenant_hint_slug?: string
  protocol: string
  identity_type: string
  raw_value: string
  normalized_value?: string
  first_seen_at: string
  last_seen_at: string
  seen_count?: number
  observation_count?: number
  status: string
  claimed_device_id?: string | null
  claimed_identity_id?: string | null
  latest_observation_id?: string | null
  latest_observation_at?: string | null
  latest_gateway_id?: string
  latest_remote_addr?: string
  created_at?: string
  updated_at?: string
}

export interface UnknownDeviceObservation {
  id: string
  received_at: string
  remote_addr?: string
  gateway_id?: string
  sample_payload?: Record<string, any>
}

export interface UnknownDeviceDetail extends UnknownDevice {
  observations?: UnknownDeviceObservation[]
}

export interface ClaimUnknownAsNewDeviceInput {
  device: {
    name: string
    model_id?: string
    model_code?: string
    serial_no?: string
    protocol_hint?: string
    status?: string
    lifecycle_status?: string
    metadata?: Record<string, any>
  }
  identity?: {
    status?: string
  }
  asset_binding?: {
    asset_id: string
    binding_role?: string
    status?: string
  }
}

export interface ClaimUnknownAsExistingDeviceInput {
  device_id: string
  identity?: {
    status?: string
  }
}

export type TelemetryRecord = TelemetryObservation

export interface TelemetryStats {
  device_id: string
  start_time: string
  end_time: string
  mileage: number
  online_seconds: number
  alert_count: number
}

export interface User {
  id: string
  username: string
  display_name: string
  email: string
  roles: string[]
  permissions: string[]
}

export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
  expires_in: number
  user: User
}

export interface LegacyPaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  page_size: number
}

export interface DevicePosition {
  device_id: string
  asset_id?: string | null
  device_name?: string
  asset_name?: string
  latitude: number
  longitude: number
  position?: GeoJSONPoint | null
  display_position?: GeoJSONPoint | null
  speed: number
  heading: number
  ts: string
  status: 'online' | 'offline' | 'alert'
}
