import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { bindDeviceAsset, createAssetCommand, getAssetAvailableCommands, getAssetDetail, getCommandsPage, getDevicesPage, getDriverAssignmentsPage, getMapSettings, unbindDeviceAsset, updateVehicle } from '../api/client'
import { FieldHint } from '../components/FieldHint'
import { useAuth } from '../hooks/useAuth'
import { organizationsWithinActiveScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { getDrawCoordSystem, selectDisplayPoint } from '../utils/coordinates'
import type { Alert, AssetCommandRecord, AssetCommandType, AssetDetail as AssetDetailType, AssetState, AvailableAssetCommand, BoundDeviceDetail, Device, DriverAssignmentRecord, GeoJSONPoint, MediaChannel, OrganizationScopeNode, RuntimeSummary, VehicleAsset } from '../types'

type AssetProfileFormState = {
  plate_no: string
  name: string
  org_id: string
  vin: string
  brand: string
  model: string
  color: string
  status: string
  lifecycle_status: string
}

type AssetDeviceBindingFormState = {
  device_id: string
  binding_role: string
  notes: string
}

type AssetOperationRecommendation = {
  key: string
  labelKey: string
  action?: 'edit_profile' | 'bind_device'
  href?: string
}

const VEHICLE_BRAND_OPTIONS = ['东风', '福田', '江铃', '依维柯', 'Toyota', 'Mercedes-Benz', 'Volvo']
const VEHICLE_MODEL_OPTIONS = ['厢式货车', '冷链车', '牵引车', '4G MDVR 运营车', 'Dashcam 网约车', 'Hiace', 'Actros']
const VEHICLE_COLOR_OPTIONS = ['白色', '银色', '蓝色', '黄色', '黑色', '红色']
const DEVICE_BINDING_ROLE_OPTIONS = ['primary_tracker', 'auxiliary_tracker', 'video_device', 'fuel_sensor', 'temperature_sensor', 'driver_terminal']
const POSITION_REPORT_INTERVAL_OPTIONS = [5, 10, 30, 60, 300]

function valueOrDash(value: unknown) {
  if (value === null || value === undefined || value === '') return '-'
  if (typeof value === 'boolean') return value ? 'on' : 'off'
  return String(value)
}

function formatPoint(point?: GeoJSONPoint | null) {
  if (!point) return '-'
  const [lng, lat] = point.coordinates
  return `${lng.toFixed(6)}, ${lat.toFixed(6)}`
}

function formatDate(value?: string | null) {
  if (!value) return '-'
  return new Date(value).toLocaleString()
}

function formatSpeed(value?: number | null) {
  return typeof value === 'number' ? `${value.toFixed(1)} km/h` : '-'
}

function formatSeconds(value?: number | null) {
  return typeof value === 'number' ? `${Math.round(value)}s` : '-'
}

function formatCommandParams(command: AssetCommandRecord) {
  if (command.command_type === 'set_position_report_interval') {
    const interval = command.params?.interval_seconds
    return typeof interval === 'number' ? `${interval}s` : '-'
  }
  if (command.command_type === 'start_live_video') {
    return `${command.params?.channel_no || 'CH1'} / channel_id=${command.params?.channel_id || 1}`
  }
  if (command.command_type === 'stop_live_video') {
    return `${command.params?.channel_no || 'CH1'} / channel_id=${command.params?.channel_id || 1}`
  }
  return '-'
}

function mediaChannelNumericID(channelNo: string) {
  const digits = channelNo.match(/\d+/)?.[0]
  const value = digits ? Number(digits) : 1
  return Number.isFinite(value) && value > 0 ? value : 1
}

function preferredCommandDeviceID(available: AvailableAssetCommand[]) {
  // Prefer the device that can take location commands (primary tracker); fall back to the live-video device.
  return available.find(item => item.command_type === 'request_location_once')?.device_id
    || available.find(item => item.command_type === 'set_position_report_interval')?.device_id
    || available.find(item => item.command_type === 'start_live_video')?.device_id
    || available[0]?.device_id
    || ''
}

function waitMs(ms: number) {
  return new Promise(resolve => window.setTimeout(resolve, ms))
}

function runtimeSourceDevice(runtime?: RuntimeSummary | null) {
  return runtime?.source_device_name || runtime?.source_device_id || '-'
}

function requiredLabel(label: string) {
  return <>{label}<span className="required-mark">*</span></>
}

function assetProfileFormFromAsset(asset: VehicleAsset): AssetProfileFormState {
  return {
    plate_no: asset.plate_no || asset.plate || '',
    name: asset.name || '',
    org_id: asset.org_id || asset.fleet_id || '',
    vin: asset.vin || '',
    brand: asset.brand || '',
    model: asset.model || '',
    color: asset.color || '',
    status: asset.status || 'active',
    lifecycle_status: asset.lifecycle_status || 'operating',
  }
}

function assetMapHref(asset: VehicleAsset) {
  const params = new URLSearchParams({ asset_id: asset.id })
  if (asset.org_id) params.set('organization_id', asset.org_id)
  return `/map?${params.toString()}`
}

function isDeviceOperational(device: Device) {
  return device.status !== 'offline' && device.status !== 'inactive' && device.status !== 'retired'
}

function buildAssetOperationRecommendations(
  detail: AssetDetailType,
  currentDriver: DriverAssignmentRecord | undefined,
  canReadAssignments: boolean,
): AssetOperationRecommendation[] {
  const items: AssetOperationRecommendation[] = []
  const asset = detail.asset
  const runtime = detail.current_state?.runtime

  if (!asset.plate_no && !asset.plate && !asset.name) {
    items.push({ key: 'complete_profile', labelKey: 'asset_detail.recommend_complete_profile', action: 'edit_profile' })
  }
  if (!detail.bound_devices.length) {
    items.push({ key: 'bind_device', labelKey: 'asset_detail.recommend_bind_device', action: 'bind_device' })
  }
  if (!detail.current_state) {
    items.push({ key: 'check_telemetry', labelKey: 'asset_detail.recommend_check_telemetry' })
  }
  if (runtime && runtime.freshness_status !== 'fresh') {
    items.push({ key: 'check_freshness', labelKey: 'asset_detail.recommend_check_freshness' })
  }
  if (detail.open_alerts?.length) {
    items.push({ key: 'review_alerts', labelKey: 'asset_detail.recommend_review_alerts', href: `/alerts?asset_id=${asset.id}` })
  }
  if (canReadAssignments && !currentDriver) {
    items.push({ key: 'assign_driver', labelKey: 'asset_detail.recommend_assign_driver', href: `/drivers?asset_id=${asset.id}` })
  }

  return items
}

function RuntimeGrid({ runtime, t }: { runtime?: RuntimeSummary | null; t: (key: string) => string }) {
  if (!runtime) return null
  return (
    <>
      <div><span>{t('runtime.freshness')}</span><strong>{runtime.freshness_status || '-'}</strong></div>
      <div><span>{t('runtime.reason')}</span><strong>{runtime.freshness_reason || '-'}</strong></div>
      <div><span>{t('runtime.source_device')}</span><strong>{runtimeSourceDevice(runtime)}</strong></div>
      <div><span>{t('runtime.data_age')}</span><strong>{formatSeconds(runtime.data_age_seconds)}</strong></div>
      <div><span>{t('runtime.data_delay')}</span><strong>{formatSeconds(runtime.data_delay_seconds)}</strong></div>
    </>
  )
}

function StateSummary({ state, t, displayCoordSystem }: { state?: AssetState | null; t: (key: string) => string; displayCoordSystem: string }) {
  if (!state) {
    return <p className="empty-block">{t('asset_detail.no_state')}</p>
  }
  const displayPoint = selectDisplayPoint({
    position: state.position,
    display_position: state.display_position,
    displayCoordSystem,
  })?.point ?? null

  return (
    <div className="detail-grid">
      <div><span>{t('asset_detail.online_status')}</span><strong>{valueOrDash(state.online_status)}</strong></div>
      <div><span>{t('asset_detail.motion_status')}</span><strong>{valueOrDash(state.motion_status)}</strong></div>
      <div><span>{t('asset_detail.last_seen')}</span><strong>{formatDate(state.last_telemetry_at)}</strong></div>
      <div><span>{t('asset_detail.speed')}</span><strong>{formatSpeed(state.speed)}</strong></div>
      <div><span>{t('asset_detail.heading')}</span><strong>{valueOrDash(state.heading)}</strong></div>
      <div><span>{t('asset_detail.display_position')}</span><strong>{formatPoint(displayPoint)}</strong></div>
      <div><span>{t('asset_detail.ignition')}</span><strong>{valueOrDash(state.ignition)}</strong></div>
      <div><span>{t('asset_detail.fuel')}</span><strong>{state.fuel_level ?? '-'}</strong></div>
      <div><span>{t('asset_detail.odometer')}</span><strong>{state.odometer ?? '-'}</strong></div>
      <RuntimeGrid runtime={state.runtime} t={t} />
    </div>
  )
}

function AlertsList({ alerts, t }: { alerts: Alert[]; t: (key: string) => string }) {
  if (!alerts.length) {
    return <p className="empty-block">{t('asset_detail.no_open_alerts')}</p>
  }

  return (
    <table className="data-table compact-table">
      <thead>
        <tr>
          <th>{t('asset_detail.alert_title')}</th>
          <th>{t('asset_detail.alert_type')}</th>
          <th>{t('asset_detail.alert_severity')}</th>
          <th>{t('asset_detail.alert_time')}</th>
        </tr>
      </thead>
      <tbody>
        {alerts.map(alert => (
          <tr key={alert.id}>
            <td>{alert.title || alert.detail || alert.type}</td>
            <td>{alert.type}</td>
            <td><span className={`badge badge-${alert.severity}`}>{alert.severity}</span></td>
            <td>{formatDate(alert.ts || alert.created_at)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

function AssetCommandPanel({
  available,
  history,
  selectedDeviceId,
  busy,
  loading,
  error,
  onDeviceChange,
  intervalSeconds,
  onIntervalChange,
  liveVideoChannels,
  selectedLiveChannelNo,
  onLiveChannelChange,
  onRequestLocation,
  onSetInterval,
  onStartLiveVideo,
  onStopLiveVideo,
  t,
  boundDevices,
}: {
  available: AvailableAssetCommand[]
  history: AssetCommandRecord[]
  boundDevices: BoundDeviceDetail[]
  selectedDeviceId: string
  busy: boolean
  loading: boolean
  error: string
  onDeviceChange: (deviceID: string) => void
  intervalSeconds: number
  onIntervalChange: (seconds: number) => void
  liveVideoChannels: MediaChannel[]
  selectedLiveChannelNo: string
  onLiveChannelChange: (channelNo: string) => void
  onRequestLocation: () => void
  onSetInterval: () => void
  onStartLiveVideo: () => void
  onStopLiveVideo: () => void
  t: (key: string, params?: Record<string, any>) => string
}) {
  const availableDevices = Array.from(new Map(available.map(item => [item.device_id, item])).values())
  const selectedCommands = available.filter(item => item.device_id === selectedDeviceId)
  const selectedBoundDevice = boundDevices.find(item => item.device.id === selectedDeviceId)?.device
  const activeMediaChannels = (selectedBoundDevice?.media_channels || []).filter(channel => channel.status === 'active')
  const commandTypes: AssetCommandType[] = ['request_location_once', 'set_position_report_interval', 'start_live_video', 'stop_live_video']
  const commandReadiness = commandTypes.map(commandType => {
    const availableCommand = selectedCommands.find(item => item.command_type === commandType)
    const otherDeviceCommand = availableCommand ? undefined : available.find(item => item.command_type === commandType)
    let reasonKey = availableCommand ? 'asset_detail.command_ready' : 'asset_detail.command_unavailable_runtime'
    let reasonParams: Record<string, any> | undefined
    if (otherDeviceCommand) {
      reasonKey = 'asset_detail.command_unavailable_other_device'
      reasonParams = { device: otherDeviceCommand.device_name || otherDeviceCommand.device_id }
    }
    if (!boundDevices.length) reasonKey = 'asset_detail.command_unavailable_no_device'
    if (!selectedDeviceId) reasonKey = 'asset_detail.command_unavailable_no_device'
    if ((commandType === 'start_live_video' || commandType === 'stop_live_video') && selectedBoundDevice && !activeMediaChannels.length && (availableCommand || !otherDeviceCommand)) {
      reasonKey = availableCommand ? 'asset_detail.command_ready_with_channel_fallback' : 'asset_detail.command_unavailable_no_media_channel'
    }
    return { commandType, ready: Boolean(availableCommand), reasonKey, reasonParams }
  })
  const canRequestLocation = selectedCommands.some(item => item.command_type === 'request_location_once') && !busy
  const canSetInterval = selectedCommands.some(item => item.command_type === 'set_position_report_interval') && !busy
  const canStartLiveVideo = selectedCommands.some(item => item.command_type === 'start_live_video') && !busy
  const canStopLiveVideo = selectedCommands.some(item => item.command_type === 'stop_live_video') && !busy
  return (
    <section className="detail-section">
      <div className="section-header-inline">
        <h3>{t('asset_detail.commands')}</h3>
        <div className="command-actions">
          <button className="btn-secondary" type="button" disabled={!canRequestLocation} onClick={onRequestLocation}>
            {busy ? t('asset_detail.command_sending') : t('asset_detail.request_location_once')}
          </button>
          <label className="command-inline-field">
            <span>{t('asset_detail.position_report_interval')}</span>
            <select value={intervalSeconds} onChange={event => onIntervalChange(Number(event.target.value))} disabled={busy || !canSetInterval}>
              {POSITION_REPORT_INTERVAL_OPTIONS.map(seconds => (
                <option key={seconds} value={seconds}>{seconds < 60 ? `${seconds}s` : `${seconds / 60}min`}</option>
              ))}
            </select>
          </label>
          <button className="btn-primary" type="button" disabled={!canSetInterval} onClick={onSetInterval}>
            {busy ? t('asset_detail.command_sending') : t('asset_detail.set_position_report_interval')}
          </button>
          <button className="btn-secondary" type="button" disabled={!canStartLiveVideo} onClick={onStartLiveVideo}>
            {busy ? t('asset_detail.command_sending') : t('asset_detail.start_live_video')}
          </button>
          <button className="btn-secondary" type="button" disabled={!canStopLiveVideo} onClick={onStopLiveVideo}>
            {busy ? t('asset_detail.command_sending') : t('asset_detail.stop_live_video')}
          </button>
        </div>
      </div>
      <p className="section-helper">{t('asset_detail.commands_help')}</p>
      {availableDevices.length > 1 ? (
        <label className="modal-field command-device-select">
          <span>{t('asset_detail.command_device')}</span>
          <select value={selectedDeviceId} onChange={event => onDeviceChange(event.target.value)}>
            {availableDevices.map(item => (
              <option key={item.device_id} value={item.device_id}>{item.device_name || item.device_id} · {item.device_protocol || '-'}</option>
            ))}
          </select>
        </label>
      ) : availableDevices[0] ? (
        <p className="section-helper">{t('asset_detail.command_device')}: {availableDevices[0].device_name || availableDevices[0].device_id} · {availableDevices[0].device_protocol || '-'}</p>
      ) : (
        <p className="empty-block">{loading ? t('common.loading') : t('asset_detail.no_available_commands')}</p>
      )}
      {(canStartLiveVideo || canStopLiveVideo) ? (
        <label className="modal-field command-device-select">
          <span>{t('asset_detail.live_video_channel')}</span>
          <select value={selectedLiveChannelNo} onChange={event => onLiveChannelChange(event.target.value)} disabled={busy}>
            {liveVideoChannels.length ? liveVideoChannels.map(channel => (
              <option key={channel.id || channel.channel_no} value={channel.channel_no}>
                {[channel.channel_no, channel.name, channel.channel_type].filter(Boolean).join(' · ')}
              </option>
            )) : (
              <option value="CH1">{t('asset_detail.live_video_channel_fallback')}</option>
            )}
          </select>
          {!liveVideoChannels.length ? <small>{t('asset_detail.live_video_channel_fallback_help')}</small> : null}
        </label>
      ) : null}
      {error ? <p className="error-banner">{error}</p> : null}
      <div className="command-readiness-list" aria-label={t('asset_detail.command_readiness')}>
        {commandReadiness.map(item => (
          <div className="command-readiness-item" key={item.commandType}>
            <span className={`badge ${item.ready ? 'badge-online' : 'badge-warning'}`}>{item.ready ? t('asset_detail.command_available') : t('asset_detail.command_unavailable')}</span>
            <strong>{t(`asset_detail.command_types.${item.commandType}`)}</strong>
            <span>{t(item.reasonKey, item.reasonParams)}</span>
          </div>
        ))}
      </div>
      {history.length ? (
        <table className="data-table compact-table">
          <thead>
            <tr>
              <th>{t('asset_detail.command_type')}</th>
              <th>{t('asset_detail.command_params')}</th>
              <th>{t('asset_detail.command_device')}</th>
              <th>{t('asset_detail.command_status')}</th>
              <th>{t('asset_detail.command_time')}</th>
            </tr>
          </thead>
          <tbody>
            {history.slice(0, 5).map(command => (
              <tr key={command.id}>
                <td>{t(`asset_detail.command_types.${command.command_type}`)}</td>
                <td>{formatCommandParams(command)}</td>
                <td>{command.device_name || command.device_id}</td>
                <td><span className={`badge badge-${command.status}`}>{command.status}</span></td>
                <td>{formatDate(command.completed_at || command.sent_at || command.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <p className="empty-block">{loading ? t('common.loading') : t('asset_detail.no_command_history')}</p>
      )}
    </section>
  )
}

function AssetOperationsWorkbench({
  detail,
  currentDriver,
  canReadAssignments,
  onEditProfile,
  onBindDevice,
  t,
}: {
  detail: AssetDetailType
  currentDriver?: DriverAssignmentRecord
  canReadAssignments: boolean
  onEditProfile: () => void
  onBindDevice: () => void
  t: (key: string) => string
}) {
  const asset = detail.asset
  const operationalDevices = detail.bound_devices.filter(item => isDeviceOperational(item.device)).length
  const runtimeStatus = detail.current_state?.runtime?.freshness_status || detail.current_state?.online_status || 'missing'
  const recommendations = buildAssetOperationRecommendations(detail, currentDriver, canReadAssignments)

  const runAction = (action?: AssetOperationRecommendation['action']) => {
    if (action === 'edit_profile') onEditProfile()
    if (action === 'bind_device') onBindDevice()
  }

  return (
    <section className="detail-section">
      <div className="section-header-inline">
        <h3>{t('asset_detail.operations')}</h3>
        <Link className="btn-secondary" to={`/audit-logs?resource_type=asset&resource_id=${asset.id}`}>{t('asset_detail.view_audit_logs')}</Link>
      </div>
      <div className="operations-summary-grid" aria-label={t('asset_detail.operations_summary')}>
        <div><span>{t('asset_detail.summary_runtime')}</span><strong>{runtimeStatus}</strong></div>
        <div><span>{t('asset_detail.summary_bound_devices')}</span><strong>{detail.bound_devices.length}</strong></div>
        <div><span>{t('asset_detail.summary_operational_devices')}</span><strong>{operationalDevices}</strong></div>
        <div><span>{t('asset_detail.summary_open_alerts')}</span><strong>{detail.open_alerts?.length || 0}</strong></div>
        <div><span>{t('asset_detail.summary_driver')}</span><strong>{currentDriver?.driver_name || t('asset_detail.no_current_driver_short')}</strong></div>
      </div>
      <div className="operations-workbench">
        {detail.bound_devices.length > 1 ? (
          <p className="section-helper">{t('asset_detail.multi_device_fusion_principle')}</p>
        ) : null}
        <div className="operations-checklist">
          {recommendations.length ? recommendations.map(item => (
            <div className="operations-checklist-item" key={item.key}>
              <span className="badge badge-warning">{t('asset_detail.needs_action')}</span>
              <strong>{t(item.labelKey)}</strong>
              {item.action ? <button className="btn-secondary" type="button" onClick={() => runAction(item.action)}>{t('asset_detail.fix_now')}</button> : null}
              {item.href ? <Link className="text-link" to={item.href}>{t('asset_detail.view_related')}</Link> : null}
            </div>
          )) : (
            <div className="operations-checklist-item operations-checklist-ready">
              <span className="badge badge-online">{t('asset_detail.ready')}</span>
              <strong>{t('asset_detail.recommend_ready')}</strong>
            </div>
          )}
        </div>
      </div>
    </section>
  )
}

export default function AssetDetail() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const { scope, activeScope } = useOrganizationScope()
  const { id } = useParams()
  const [detail, setDetail] = useState<AssetDetailType | null>(null)
  const [displayCoordSystem, setDisplayCoordSystem] = useState('wgs84')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const [driverAssignments, setDriverAssignments] = useState<DriverAssignmentRecord[]>([])
  const [profileForm, setProfileForm] = useState<AssetProfileFormState | null>(null)
  const [profileError, setProfileError] = useState('')
  const [savingProfile, setSavingProfile] = useState(false)
  const [bindingForm, setBindingForm] = useState<AssetDeviceBindingFormState | null>(null)
  const [bindingCandidates, setBindingCandidates] = useState<Device[]>([])
  const [bindingLoading, setBindingLoading] = useState(false)
  const [bindingError, setBindingError] = useState('')
  const [savingBinding, setSavingBinding] = useState(false)
  const [availableCommands, setAvailableCommands] = useState<AvailableAssetCommand[]>([])
  const [commandHistory, setCommandHistory] = useState<AssetCommandRecord[]>([])
  const [selectedCommandDeviceID, setSelectedCommandDeviceID] = useState('')
  const [selectedLiveChannelNo, setSelectedLiveChannelNo] = useState('CH1')
  const [positionReportIntervalSeconds, setPositionReportIntervalSeconds] = useState(10)
  const [commandsLoading, setCommandsLoading] = useState(false)
  const [commandError, setCommandError] = useState('')
  const [sendingCommand, setSendingCommand] = useState(false)
  const canReadAssignments = !!user?.permissions.includes('person:read') && !!user?.permissions.includes('vehicle:read')
  const visibleOrganizations = useMemo(
    () => organizationsWithinActiveScope(scope, activeScope),
    [scope, activeScope],
  )

  const loadDetail = useCallback(() => {
    if (!id) return
    setLoading(true)
    setError(false)
    getAssetDetail(id)
      .then(setDetail)
      .catch(() => setError(true))
      .finally(() => setLoading(false))
  }, [id])

  useEffect(() => {
    loadDetail()
  }, [loadDetail])

  const loadCommands = useCallback(() => {
    if (!id) return
    setCommandsLoading(true)
    setCommandError('')
    Promise.all([
      getAssetAvailableCommands(id),
      getCommandsPage({ page: 1, page_size: 5, asset_id: id }),
    ])
      .then(([available, history]) => {
        setAvailableCommands(available)
        setCommandHistory(history.items)
        setSelectedCommandDeviceID(current => {
          if (current && available.some(item => item.device_id === current)) return current
          return preferredCommandDeviceID(available)
        })
      })
      .catch(() => setCommandError(t('asset_detail.command_load_failed')))
      .finally(() => setCommandsLoading(false))
  }, [id, t])

  useEffect(() => {
    loadCommands()
  }, [loadCommands])

  const selectedCommandDevice = useMemo(
    () => detail?.bound_devices.find(item => item.device.id === selectedCommandDeviceID)?.device,
    [detail, selectedCommandDeviceID],
  )
  const liveVideoChannels = useMemo(
    () => (selectedCommandDevice?.media_channels || []).filter(channel => channel.status === 'active'),
    [selectedCommandDevice],
  )

  useEffect(() => {
    const hasSelected = liveVideoChannels.some(channel => channel.channel_no === selectedLiveChannelNo)
    if (!hasSelected) setSelectedLiveChannelNo(liveVideoChannels[0]?.channel_no || 'CH1')
  }, [liveVideoChannels, selectedLiveChannelNo])

  const openProfileEditor = () => {
    if (!detail) return
    setProfileError('')
    setProfileForm(assetProfileFormFromAsset(detail.asset))
  }

  const saveProfile = async () => {
    if (!id || !profileForm) return
    setSavingProfile(true)
    setProfileError('')
    const plateNo = profileForm.plate_no.trim()
    const payload = {
      plate_no: plateNo,
      plate: plateNo,
      name: profileForm.name.trim() || plateNo,
      org_id: profileForm.org_id || '',
      fleet_id: profileForm.org_id || '',
      vin: profileForm.vin.trim(),
      brand: profileForm.brand.trim(),
      model: profileForm.model.trim(),
      color: profileForm.color.trim(),
      status: profileForm.status || 'active',
      lifecycle_status: profileForm.lifecycle_status || 'operating',
    }
    try {
      await updateVehicle(id, payload)
      setProfileForm(null)
      loadDetail()
    } catch {
      setProfileError(t('vehicle.operation_failed'))
    } finally {
      setSavingProfile(false)
    }
  }

  const openDeviceBinding = async () => {
    setBindingError('')
    setBindingForm({ device_id: '', binding_role: 'primary_tracker', notes: '' })
    setBindingLoading(true)
    try {
      const result = await getDevicesPage({ page: 1, page_size: 100, binding_state: 'unbound', sort: 'created_at:desc' })
      setBindingCandidates(result.items)
    } catch {
      setBindingCandidates([])
      setBindingError(t('asset_detail.binding_load_failed'))
    } finally {
      setBindingLoading(false)
    }
  }

  const saveDeviceBinding = async () => {
    if (!detail || !bindingForm?.device_id) return
    setSavingBinding(true)
    setBindingError('')
    try {
      await bindDeviceAsset(bindingForm.device_id, {
        asset_id: detail.asset.id,
        binding_role: bindingForm.binding_role || 'primary_tracker',
        notes: bindingForm.notes.trim() || undefined,
      })
      setBindingForm(null)
      loadDetail()
    } catch {
      setBindingError(t('asset_detail.binding_operation_failed'))
    } finally {
      setSavingBinding(false)
    }
  }

  const removeDeviceBinding = async (device: Device) => {
    const name = device.name || device.device_id
    if (!window.confirm(t('asset_detail.confirm_unbind_device', { device: name }))) return
    setBindingError('')
    setSavingBinding(true)
    try {
      await unbindDeviceAsset(device.id)
      loadDetail()
    } catch {
      setBindingError(t('asset_detail.binding_operation_failed'))
    } finally {
      setSavingBinding(false)
    }
  }

  const sendRequestLocationOnce = async () => {
    if (!id || !selectedCommandDeviceID) return
    setSendingCommand(true)
    setCommandError('')
    try {
      await createAssetCommand(id, {
        command_type: 'request_location_once',
        device_id: selectedCommandDeviceID,
        params: {},
      })
      await waitMs(700)
      loadCommands()
      loadDetail()
      window.setTimeout(loadCommands, 5000)
      window.setTimeout(loadCommands, 21000)
    } catch {
      setCommandError(t('asset_detail.command_send_failed'))
    } finally {
      setSendingCommand(false)
    }
  }

  const sendSetPositionReportInterval = async () => {
    if (!id || !selectedCommandDeviceID) return
    setSendingCommand(true)
    setCommandError('')
    try {
      await createAssetCommand(id, {
        command_type: 'set_position_report_interval',
        device_id: selectedCommandDeviceID,
        params: { interval_seconds: positionReportIntervalSeconds },
      })
      await waitMs(700)
      loadCommands()
      loadDetail()
      window.setTimeout(loadCommands, 5000)
      window.setTimeout(loadCommands, 21000)
    } catch {
      setCommandError(t('asset_detail.command_send_failed'))
    } finally {
      setSendingCommand(false)
    }
  }

  const sendStartLiveVideo = async () => {
    if (!id || !selectedCommandDeviceID) return
    const channelNo = selectedLiveChannelNo || liveVideoChannels[0]?.channel_no || 'CH1'
    setSendingCommand(true)
    setCommandError('')
    try {
      await createAssetCommand(id, {
        command_type: 'start_live_video',
        device_id: selectedCommandDeviceID,
        params: { channel_id: mediaChannelNumericID(channelNo), channel_no: channelNo, av_type: 2, stream_type: 0 },
      })
      await waitMs(700)
      loadCommands()
      loadDetail()
      window.setTimeout(loadCommands, 5000)
      window.setTimeout(loadCommands, 21000)
    } catch {
      setCommandError(t('asset_detail.command_send_failed'))
    } finally {
      setSendingCommand(false)
    }
  }

  const sendStopLiveVideo = async () => {
    if (!id || !selectedCommandDeviceID) return
    const channelNo = selectedLiveChannelNo || liveVideoChannels[0]?.channel_no || 'CH1'
    setSendingCommand(true)
    setCommandError('')
    try {
      await createAssetCommand(id, {
        command_type: 'stop_live_video',
        device_id: selectedCommandDeviceID,
        params: { channel_id: mediaChannelNumericID(channelNo), channel_no: channelNo, stream_type: 0 },
      })
      await waitMs(700)
      loadCommands()
      loadDetail()
      window.setTimeout(loadCommands, 5000)
      window.setTimeout(loadCommands, 21000)
    } catch {
      setCommandError(t('asset_detail.command_send_failed'))
    } finally {
      setSendingCommand(false)
    }
  }

  useEffect(() => {
    if (!id || !canReadAssignments) {
      setDriverAssignments([])
      return
    }
    let cancelled = false
    getDriverAssignmentsPage({ page: 1, page_size: 20, asset_id: id, sort: 'effective_from:desc' })
      .then(result => { if (!cancelled) setDriverAssignments(result.items) })
      .catch(() => { if (!cancelled) setDriverAssignments([]) })
    return () => { cancelled = true }
  }, [id, canReadAssignments])

  useEffect(() => {
    let cancelled = false
    getMapSettings()
      .then(settings => {
        if (!cancelled) setDisplayCoordSystem(getDrawCoordSystem(settings))
      })
      .catch(() => {
        if (!cancelled) setDisplayCoordSystem('wgs84')
      })
    return () => { cancelled = true }
  }, [])

  if (loading) return <div className="page"><p>{t('common.loading')}</p></div>
  if (error || !detail) return <div className="page"><p className="error-banner">{t('common.error')}</p></div>

  const asset = detail.asset
  const assetTitle = asset.name || asset.plate_no || asset.code || asset.id
  const assetOrganizationName = asset.org_name || visibleOrganizations.find(organization => organization.id === asset.org_id)?.name || ''
  const currentDriver = driverAssignments.find(assignment => assignment.status === 'current')

  return (
    <div className="page detail-page">
      {profileForm ? (
        <AssetProfileModal
          form={profileForm}
          organizations={visibleOrganizations}
          busy={savingProfile}
          error={profileError}
          onChange={setProfileForm}
          onClose={() => setProfileForm(null)}
          onSubmit={saveProfile}
          t={t}
        />
      ) : null}
      {bindingForm ? (
        <AssetDeviceBindingModal
          form={bindingForm}
          candidates={bindingCandidates}
          loading={bindingLoading}
          busy={savingBinding}
          error={bindingError}
          onChange={setBindingForm}
          onClose={() => setBindingForm(null)}
          onSubmit={saveDeviceBinding}
          t={t}
        />
      ) : null}
      <div className="page-header">
        <div>
          <Link className="text-link" to="/vehicles">{t('common.back')}</Link>
          <h2>{assetTitle}</h2>
          <div className="detail-subtitle">
            <span>{asset.code || '-'}</span>
            <span>{asset.plate_no || asset.plate || '-'}</span>
            <span className={`badge badge-${asset.status || 'offline'}`}>{asset.status || '-'}</span>
            <span>{asset.lifecycle_status || '-'}</span>
          </div>
        </div>
        <div>
          <button className="btn-secondary" type="button" onClick={openProfileEditor}>{t('asset_detail.edit_profile')}</button>
          <Link className="btn-secondary" to={assetMapHref(asset)}>{t('asset_detail.view_map')}</Link>
          <Link className="btn-secondary" to={`/alerts?asset_id=${asset.id}`}>{t('asset_detail.view_alerts')}</Link>
          <Link className="btn-primary" to={`/tracks?asset_id=${asset.id}`}>{t('asset_detail.view_track')}</Link>
        </div>
      </div>

      <AssetOperationsWorkbench
        detail={detail}
        currentDriver={currentDriver}
        canReadAssignments={canReadAssignments}
        onEditProfile={openProfileEditor}
        onBindDevice={openDeviceBinding}
        t={t}
      />

      <section className="detail-section">
        <div className="section-header-inline">
          <h3>{t('asset_detail.profile')}</h3>
          <button className="btn-secondary" type="button" onClick={openProfileEditor}>{t('asset_detail.edit_profile')}</button>
        </div>
        <div className="detail-grid">
          <div><span>{t('vehicle.code')}</span><strong>{asset.code || '-'}</strong></div>
          <div><span>{t('vehicle.plate')}</span><strong>{asset.plate_no || asset.plate || '-'}</strong></div>
          <div><span>{t('vehicle.name')}</span><strong>{asset.name || '-'}</strong></div>
          <div><span>{t('vehicle.fleet')}</span><strong>{assetOrganizationName || asset.org_id || '-'}</strong></div>
          <div><span>{t('vehicle.vin')}</span><strong>{asset.vin || '-'}</strong></div>
          <div><span>{t('vehicle.brand')}</span><strong>{asset.brand || '-'}</strong></div>
          <div><span>{t('vehicle.model')}</span><strong>{asset.model || '-'}</strong></div>
          <div><span>{t('vehicle.color')}</span><strong>{asset.color || '-'}</strong></div>
          <div><span>{t('vehicle.status')}</span><strong>{asset.status || '-'}</strong></div>
          <div><span>{t('vehicle.lifecycle')}</span><strong>{asset.lifecycle_status || '-'}</strong></div>
        </div>
      </section>

      <section className="detail-section">
        <h3>{t('asset_detail.current_state')}</h3>
        <StateSummary state={detail.current_state} t={t} displayCoordSystem={displayCoordSystem} />
      </section>

      <AssetCommandPanel
        available={availableCommands}
        history={commandHistory}
        selectedDeviceId={selectedCommandDeviceID}
        busy={sendingCommand}
        loading={commandsLoading}
        error={commandError}
        onDeviceChange={setSelectedCommandDeviceID}
        intervalSeconds={positionReportIntervalSeconds}
        onIntervalChange={setPositionReportIntervalSeconds}
        liveVideoChannels={liveVideoChannels}
        boundDevices={detail.bound_devices}
        selectedLiveChannelNo={selectedLiveChannelNo}
        onLiveChannelChange={setSelectedLiveChannelNo}
        onRequestLocation={sendRequestLocationOnce}
        onSetInterval={sendSetPositionReportInterval}
        onStartLiveVideo={sendStartLiveVideo}
        onStopLiveVideo={sendStopLiveVideo}
        t={t}
      />

      {canReadAssignments ? <DriverAssignmentSection assignments={driverAssignments} t={t} /> : null}

      <section className="detail-section">
        <div className="section-header-inline">
          <h3>{t('asset_detail.bound_devices')}</h3>
          <button className="btn-secondary" type="button" onClick={openDeviceBinding}>{t('asset_detail.bind_device')}</button>
        </div>
        <p className="section-helper">{t('asset_detail.bound_devices_help')}</p>
        {bindingError && !bindingForm ? <p className="error-banner">{bindingError}</p> : null}
        {detail.bound_devices.length === 0 ? (
          <p className="empty-block">{t('asset_detail.no_bound_devices')}</p>
        ) : (
          <table className="data-table compact-table">
            <thead>
              <tr>
                <th>{t('device.name')}</th>
                <th>{t('device.model')}</th>
                <th>{t('device.protocol')}</th>
                <th>{t('asset_detail.binding_role')}</th>
                <th>{t('device.status')}</th>
                <th>{t('runtime.freshness')}</th>
                <th>{t('runtime.source_device')}</th>
                <th>{t('common.action')}</th>
              </tr>
            </thead>
            <tbody>
              {detail.bound_devices.map(item => {
                const runtime = item.runtime ?? item.device.runtime
                return (
                  <tr key={`${item.device.id}-${item.binding_role}`}>
                    <td><Link className="text-link" to={`/devices/${item.device.id}`}>{item.device.name || item.device.device_id}</Link></td>
                    <td>{item.device.model_code || '-'}</td>
                    <td>{item.device.protocol_hint || item.device.protocol || '-'}</td>
                    <td>{item.binding_role}</td>
                    <td><span className={`badge badge-${item.status}`}>{item.status}</span></td>
                    <td>{runtime ? `${runtime.freshness_status} / ${runtime.freshness_reason || '-'}` : '-'}</td>
                    <td>{runtimeSourceDevice(runtime)}</td>
                    <td><button className="btn-secondary table-action" type="button" disabled={savingBinding} onClick={() => removeDeviceBinding(item.device)}>{t('device.unbind')}</button></td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        )}
      </section>

      <section className="detail-section">
        <h3>{t('asset_detail.open_alerts')}</h3>
        <AlertsList alerts={detail.open_alerts || []} t={t} />
      </section>
    </div>
  )
}

function AssetProfileModal({
  form,
  organizations,
  busy,
  error,
  onChange,
  onClose,
  onSubmit,
  t,
}: {
  form: AssetProfileFormState
  organizations: OrganizationScopeNode[]
  busy: boolean
  error: string
  onChange: (next: AssetProfileFormState) => void
  onClose: () => void
  onSubmit: () => void
  t: (key: string) => string
}) {
  const setField = (key: keyof AssetProfileFormState, value: string) => onChange({ ...form, [key]: value })
  const brandOptions = withCurrentOption(VEHICLE_BRAND_OPTIONS, form.brand)
  const modelOptions = withCurrentOption(VEHICLE_MODEL_OPTIONS, form.model)
  const colorOptions = withCurrentOption(VEHICLE_COLOR_OPTIONS, form.color)

  return (
    <div className="modal-overlay" onClick={onClose}>
      <form className="modal modal-large modal-scrollable" onClick={event => event.stopPropagation()} onSubmit={event => { event.preventDefault(); onSubmit() }}>
        <h3>{t('asset_detail.edit_profile')}</h3>
        <div className="driver-form-grid">
          <label className="modal-field">
            <span>{requiredLabel(t('vehicle.plate'))}<FieldHint text={t('vehicle.plate_help')} /></span>
            <input aria-label={t('vehicle.plate')} required value={form.plate_no} onChange={event => setField('plate_no', event.target.value)} />
          </label>
          <label className="modal-field">
            <span>{t('vehicle.name')}<FieldHint text={t('vehicle.name_help')} /></span>
            <input aria-label={t('vehicle.name')} value={form.name} onChange={event => setField('name', event.target.value)} />
          </label>
          <label className="modal-field">
            <span>{t('vehicle.fleet')}<FieldHint text={t('vehicle.fleet_help')} /></span>
            <select aria-label={t('vehicle.fleet')} value={form.org_id} onChange={event => setField('org_id', event.target.value)}>
              <option value="">{t('common.select')}</option>
              {organizations.map(organization => <option key={organization.id} value={organization.id}>{organization.name}</option>)}
            </select>
          </label>
          <label className="modal-field">
            <span>{t('vehicle.vin')}<FieldHint text={t('vehicle.vin_help')} /></span>
            <input aria-label={t('vehicle.vin')} value={form.vin} onChange={event => setField('vin', event.target.value)} />
          </label>
          <label className="modal-field">
            <span>{t('vehicle.brand')}<FieldHint text={t('vehicle.brand_help')} /></span>
            <select aria-label={t('vehicle.brand')} value={form.brand} onChange={event => setField('brand', event.target.value)}>
              <option value="">{t('common.select')}</option>
              {brandOptions.map(option => <option key={option} value={option}>{option}</option>)}
            </select>
          </label>
          <label className="modal-field">
            <span>{t('vehicle.model')}<FieldHint text={t('vehicle.model_help')} /></span>
            <select aria-label={t('vehicle.model')} value={form.model} onChange={event => setField('model', event.target.value)}>
              <option value="">{t('common.select')}</option>
              {modelOptions.map(option => <option key={option} value={option}>{option}</option>)}
            </select>
          </label>
          <label className="modal-field">
            <span>{t('vehicle.color')}<FieldHint text={t('vehicle.color_help')} /></span>
            <select aria-label={t('vehicle.color')} value={form.color} onChange={event => setField('color', event.target.value)}>
              <option value="">{t('common.select')}</option>
              {colorOptions.map(option => <option key={option} value={option}>{option}</option>)}
            </select>
          </label>
          <label className="modal-field">
            <span>{t('vehicle.status')}</span>
            <select aria-label={t('vehicle.status')} value={form.status} onChange={event => setField('status', event.target.value)}>
              <option value="active">active</option>
              <option value="inactive">inactive</option>
              <option value="archived">archived</option>
            </select>
          </label>
          <label className="modal-field">
            <span>{t('vehicle.lifecycle')}</span>
            <select aria-label={t('vehicle.lifecycle')} value={form.lifecycle_status} onChange={event => setField('lifecycle_status', event.target.value)}>
              <option value="pending">pending</option>
              <option value="operating">operating</option>
              <option value="maintenance">maintenance</option>
              <option value="retired">retired</option>
            </select>
          </label>
        </div>
        {error ? <p className="error-banner">{error}</p> : null}
        <div className="modal-actions">
          <button type="button" onClick={onClose}>{t('common.cancel')}</button>
          <button type="submit" className="btn-primary" disabled={busy}>{t('common.save')}</button>
        </div>
      </form>
    </div>
  )
}

function AssetDeviceBindingModal({
  form,
  candidates,
  loading,
  busy,
  error,
  onChange,
  onClose,
  onSubmit,
  t,
}: {
  form: AssetDeviceBindingFormState
  candidates: Device[]
  loading: boolean
  busy: boolean
  error: string
  onChange: (next: AssetDeviceBindingFormState) => void
  onClose: () => void
  onSubmit: () => void
  t: (key: string) => string
}) {
  const selectedDevice = candidates.find(device => device.id === form.device_id)
  return (
    <div className="modal-overlay" onClick={onClose}>
      <form className="modal" onClick={event => event.stopPropagation()} onSubmit={event => { event.preventDefault(); onSubmit() }}>
        <h3>{t('asset_detail.bind_device')}</h3>
        <label className="modal-field">
          <span>{requiredLabel(t('device.name'))}<FieldHint text={t('asset_detail.bind_device_help')} /></span>
          <select aria-label={t('device.name')} required value={form.device_id} disabled={loading} onChange={event => onChange({ ...form, device_id: event.target.value })}>
            <option value="">{loading ? t('common.loading') : t('common.select')}</option>
            {candidates.map(device => <option key={device.id} value={device.id}>{device.name || device.device_id} · {device.model_code || device.protocol_hint || '-'}</option>)}
          </select>
        </label>
        <label className="modal-field">
          <span>{requiredLabel(t('asset_detail.binding_role'))}</span>
          <select aria-label={t('asset_detail.binding_role')} required value={form.binding_role} onChange={event => onChange({ ...form, binding_role: event.target.value })}>
            {DEVICE_BINDING_ROLE_OPTIONS.map(role => <option key={role} value={role}>{t(`asset_detail.binding_roles.${role}`)}</option>)}
          </select>
        </label>
        <label className="modal-field">
          <span>{t('asset_detail.binding_notes')}</span>
          <input aria-label={t('asset_detail.binding_notes')} value={form.notes} onChange={event => onChange({ ...form, notes: event.target.value })} />
        </label>
        {selectedDevice ? (
          <p className="section-helper">{selectedDevice.device_id} · {selectedDevice.protocol_hint || selectedDevice.protocol || '-'}</p>
        ) : null}
        {!loading && candidates.length === 0 ? <p className="empty-block">{t('asset_detail.no_bindable_devices')}</p> : null}
        {error ? <p className="error-banner">{error}</p> : null}
        <div className="modal-actions">
          <button type="button" onClick={onClose}>{t('common.cancel')}</button>
          <button type="submit" className="btn-primary" disabled={busy || loading || !form.device_id}>{t('common.save')}</button>
        </div>
      </form>
    </div>
  )
}

function withCurrentOption(options: string[], current: string) {
  return current && !options.includes(current) ? [current, ...options] : options
}

function DriverAssignmentSection({ assignments, t }: { assignments: DriverAssignmentRecord[]; t: (key: string) => string }) {
  const current = assignments.find(assignment => assignment.status === 'current')
  return <section className="detail-section driver-context-section">
    <h3>{t('assignment.current_driver')}</h3>
    {current ? <div className="detail-grid"><div><span>{t('driver.name')}</span><strong><Link className="text-link" to={`/drivers?driver_id=${current.driver_id}`}>{current.driver_name}</Link></strong></div><div><span>{t('driver.employee_no')}</span><strong>{current.employee_no || '-'}</strong></div><div><span>{t('assignment.type')}</span><strong>{t(`assignment.types.${current.assignment_type}`)}</strong></div><div><span>{t('assignment.effective_from')}</span><strong>{formatDate(current.effective_from)}</strong></div></div> : <p className="empty-block">{t('assignment.no_current_driver')}</p>}
    <h4>{t('assignment.recent_history')}</h4>
    {assignments.length ? <div className="assignment-history-list">{assignments.map(assignment => <div className="assignment-history-item" key={assignment.id}><div><strong><Link className="text-link" to={`/drivers?driver_id=${assignment.driver_id}`}>{assignment.driver_name}</Link></strong><span>{assignment.employee_no || '-'} · {t(`assignment.types.${assignment.assignment_type}`)}</span></div><div><span className={`badge assignment-status-${assignment.status}`}>{t(`assignment.statuses.${assignment.status}`)}</span><small>{formatDate(assignment.effective_from)} - {assignment.effective_to ? formatDate(assignment.effective_to) : t('assignment.open_ended')}</small></div></div>)}</div> : <p className="empty-block">{t('assignment.no_history')}</p>}
  </section>
}
