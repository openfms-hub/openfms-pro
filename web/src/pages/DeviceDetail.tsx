import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { bindDeviceAsset, createDeviceComponent, createDeviceIdentity, createDeviceMediaChannel, getAssetsPage, getDevice, getDeviceLocation, getDeviceModels, updateDevice } from '../api/client'
import { FieldHint } from '../components/FieldHint'
import type { Device, DeviceComponentInput, DeviceIdentityInput, DeviceModel, DeviceUpdateInput, MediaChannelInput, RuntimeSummary, TelemetryObservation, VehicleAsset } from '../types'
import { buildCapabilityReadiness, capabilitySummary, fallbackDeviceModels, findModelByCode, modelLabel } from '../utils/deviceModels'

function valueOrDash(value: unknown) {
  if (value === null || value === undefined || value === '') return '-'
  if (typeof value === 'boolean') return value ? 'on' : 'off'
  return String(value)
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

function runtimeSourceDevice(runtime?: RuntimeSummary | null) {
  return runtime?.source_device_name || runtime?.source_device_id || '-'
}

function deviceDiagnosticKeyword(device: Device) {
  return device.diagnostics?.protocol_identity || device.identities?.[0]?.normalized_value || device.identities?.[0]?.raw_value || device.device_id || device.id
}

function RuntimeSection({ runtime, t }: { runtime?: RuntimeSummary | null; t: (key: string) => string }) {
  if (!runtime) return null
  return (
    <section className="detail-section">
      <h3>{t('device_detail.runtime')}</h3>
      <div className="detail-grid">
        <div><span>{t('runtime.freshness')}</span><strong>{runtime.freshness_status || '-'}</strong></div>
        <div><span>{t('runtime.reason')}</span><strong>{runtime.freshness_reason || '-'}</strong></div>
        <div><span>{t('runtime.source_device')}</span><strong>{runtimeSourceDevice(runtime)}</strong></div>
        <div><span>{t('runtime.data_age')}</span><strong>{formatSeconds(runtime.data_age_seconds)}</strong></div>
        <div><span>{t('runtime.data_delay')}</span><strong>{formatSeconds(runtime.data_delay_seconds)}</strong></div>
        <div><span>{t('runtime.last_received')}</span><strong>{formatDate(runtime.last_received_at)}</strong></div>
      </div>
    </section>
  )
}

function formatTelemetryPosition(telemetry?: TelemetryObservation | null) {
  if (!telemetry) return '-'
  const lng = telemetry.position?.longitude ?? telemetry.longitude
  const lat = telemetry.position?.latitude ?? telemetry.latitude
  if (typeof lng !== 'number' || typeof lat !== 'number') return '-'
  return `${lng.toFixed(6)}, ${lat.toFixed(6)}`
}

function requiredLabel(label: string) {
  return <>{label}<span className="required-mark">*</span></>
}

type OperationRecommendation = {
  key: string
  labelKey: string
  action?: 'bind_asset' | 'add_identity' | 'add_component'
}

export default function DeviceDetail() {
  const { t } = useTranslation()
  const { id } = useParams()
  const [device, setDevice] = useState<Device | null>(null)
  const [latest, setLatest] = useState<TelemetryObservation | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const [profileForm, setProfileForm] = useState<DeviceUpdateInput | null>(null)
  const [identityForm, setIdentityForm] = useState<DeviceIdentityInput | null>(null)
  const [assetForm, setAssetForm] = useState<{ asset_id: string } | null>(null)
  const [componentForm, setComponentForm] = useState<DeviceComponentInput | null>(null)
  const [mediaChannelForm, setMediaChannelForm] = useState<MediaChannelInput | null>(null)
  const [assets, setAssets] = useState<VehicleAsset[]>([])
  const [deviceModels, setDeviceModels] = useState<DeviceModel[]>(fallbackDeviceModels)
  const [modelLoadFailed, setModelLoadFailed] = useState(false)
  const [saving, setSaving] = useState(false)
  const [actionError, setActionError] = useState('')

  const loadDevice = async () => {
    if (!id) return
    const deviceData = await getDevice(id)
    setDevice(deviceData)
    if (deviceData.latest_telemetry) {
      setLatest(deviceData.latest_telemetry)
      return
    }
    const latestData = await getDeviceLocation(id).catch(() => null)
    setLatest(latestData)
  }

  useEffect(() => {
    if (!id) return
    let cancelled = false
    setLoading(true)
    setError(false)
    async function load() {
      try {
        const deviceData = await getDevice(id as string)
        if (cancelled) return
        setDevice(deviceData)
        if (deviceData.latest_telemetry) {
          setLatest(deviceData.latest_telemetry)
        } else {
          const latestData = await getDeviceLocation(id as string).catch(() => null)
          if (!cancelled) setLatest(latestData)
        }
      } catch {
        if (!cancelled) setError(true)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    load()
    return () => { cancelled = true }
  }, [id])

  useEffect(() => {
    getDeviceModels({ status: 'active' })
      .then(models => {
        setDeviceModels(models.length ? models : fallbackDeviceModels)
        setModelLoadFailed(false)
      })
      .catch(() => {
        setDeviceModels(fallbackDeviceModels)
        setModelLoadFailed(true)
      })
  }, [])

  useEffect(() => {
    getAssetsPage({ page: 1, page_size: 100, sort: 'created_at:desc' })
      .then(result => setAssets(result.items))
      .catch(() => setAssets([]))
  }, [])

  const saveProfile = async (event: FormEvent) => {
    event.preventDefault()
    if (!id || !profileForm) return
    setSaving(true)
    setActionError('')
    try {
      const updated = await updateDevice(id, profileForm)
      setDevice(updated)
      setProfileForm(null)
    } catch {
      setActionError(t('device.operation_failed'))
    } finally {
      setSaving(false)
    }
  }

  const saveIdentity = async (event: FormEvent) => {
    event.preventDefault()
    if (!id || !identityForm) return
    setSaving(true)
    setActionError('')
    try {
      const identity = await createDeviceIdentity(id, identityForm)
      setDevice(current => current ? { ...current, identities: [...(current.identities || []), identity] } : current)
      setIdentityForm(null)
    } catch {
      setActionError(t('device.operation_failed'))
    } finally {
      setSaving(false)
    }
  }

  const saveAssetBinding = async (event: FormEvent) => {
    event.preventDefault()
    if (!id || !assetForm?.asset_id) return
    setSaving(true)
    setActionError('')
    try {
      const updated = await bindDeviceAsset(id, { asset_id: assetForm.asset_id })
      setDevice(updated)
      setAssetForm(null)
    } catch {
      setActionError(t('device.operation_failed'))
    } finally {
      setSaving(false)
    }
  }

  const saveComponent = async (event: FormEvent) => {
    event.preventDefault()
    if (!id || !componentForm) return
    setSaving(true)
    setActionError('')
    try {
      await createDeviceComponent(id, componentForm)
      setComponentForm(null)
      await loadDevice()
    } catch {
      setActionError(t('device.operation_failed'))
    } finally {
      setSaving(false)
    }
  }

  const saveMediaChannel = async (event: FormEvent) => {
    event.preventDefault()
    if (!id || !mediaChannelForm) return
    setSaving(true)
    setActionError('')
    try {
      await createDeviceMediaChannel(id, { ...mediaChannelForm, component_id: mediaChannelForm.component_id || undefined })
      setMediaChannelForm(null)
      await loadDevice()
    } catch {
      setActionError(t('device.operation_failed'))
    } finally {
      setSaving(false)
    }
  }

  const recommendations = useMemo<OperationRecommendation[]>(() => {
    if (!device) return []
    const items: OperationRecommendation[] = []
    if (!device.bound_asset) items.push({ key: 'bind_asset', labelKey: 'device_detail.recommend_bind_asset', action: 'bind_asset' })
    if (!device.identities?.length) items.push({ key: 'add_identity', labelKey: 'device_detail.recommend_add_identity', action: 'add_identity' })
    if (!device.components?.length) items.push({ key: 'add_component', labelKey: 'device_detail.recommend_add_component', action: 'add_component' })
    if (!latest && !device.runtime) items.push({ key: 'check_telemetry', labelKey: 'device_detail.recommend_check_telemetry' })
    return items
  }, [device, latest])

  const selectedDeviceModel = useMemo(() => findModelByCode(deviceModels, device?.model_code), [deviceModels, device])
  const modelCapabilities = useMemo(() => capabilitySummary(selectedDeviceModel), [selectedDeviceModel])
  const capabilityReadiness = useMemo(() => buildCapabilityReadiness(selectedDeviceModel, {
    hasIdentity: Boolean(device?.identities?.length),
    hasAssetBinding: Boolean(device?.bound_asset),
    hasTelemetry: Boolean(latest || device?.runtime),
    activeMediaChannelCount: (device?.media_channels || []).filter(channel => channel.status === 'active').length,
    commandRuntimeAvailable: Boolean(device?.diagnostics?.last_command_status || device?.identities?.length),
  }), [selectedDeviceModel, device, latest])
  const diagnosticKeyword = device ? deviceDiagnosticKeyword(device) : ''

  const openRecommendationAction = (action?: OperationRecommendation['action']) => {
    if (!device) return
    setActionError('')
    if (action === 'bind_asset') {
      setAssetForm({ asset_id: device.bound_asset?.id || '' })
    }
    if (action === 'add_identity') {
      setIdentityForm({
        protocol: device.protocol_hint || device.protocol || 'jtt808',
        identity_type: 'terminal_id',
        raw_value: '',
        status: 'verified',
      })
    }
    if (action === 'add_component') {
      setComponentForm({ component_type: 'media_channel', channel_no: 'CH1', name: '', semantic_type: 'front_camera', status: 'active' })
    }
  }

  if (loading) return <div className="page"><p>{t('common.loading')}</p></div>
  if (error || !device) return <div className="page"><p className="error-banner">{t('common.error')}</p></div>

  return (
    <div className="page detail-page">
      <div className="page-header">
        <div>
          <Link className="text-link" to="/devices">{t('common.back')}</Link>
          <h2>{device.name || device.device_id}</h2>
          <div className="detail-subtitle">
            <span>{device.device_id}</span>
            <span>{device.model_code || '-'}</span>
            <span className={`badge badge-${device.status || 'offline'}`}>{device.status || '-'}</span>
          </div>
        </div>
        {device.bound_asset ? (
          <div>
            <Link className="btn-secondary" to={`/assets/${device.bound_asset.id}`}>{t('device_detail.view_asset')}</Link>
            <Link className="btn-secondary" to={`/map?asset_id=${device.bound_asset.id}`}>{t('device_detail.view_map')}</Link>
            <Link className="btn-primary" to={`/tracks?asset_id=${device.bound_asset.id}`}>{t('device_detail.view_track')}</Link>
          </div>
        ) : null}
      </div>

      <section className="detail-section">
        <div className="section-header-inline">
          <h3>{t('device_detail.operations')}</h3>
          <Link className="btn-secondary" to={`/audit-logs?resource_type=device&resource_id=${device.id}`}>{t('device_detail.view_audit_logs')}</Link>
        </div>
        <div className="operations-workbench">
          <div className="operations-checklist">
            {recommendations.length ? recommendations.map(item => (
              <div className="operations-checklist-item" key={item.key}>
                <span className="badge badge-warning">{t('device_detail.needs_action')}</span>
                <strong>{t(item.labelKey)}</strong>
                {item.action ? <button className="btn-secondary" type="button" onClick={() => openRecommendationAction(item.action)}>{t('device_detail.fix_now')}</button> : null}
              </div>
            )) : (
              <div className="operations-checklist-item operations-checklist-ready">
                <span className="badge badge-online">{t('device_detail.ready')}</span>
                <strong>{t('device_detail.recommend_ready')}</strong>
              </div>
            )}
          </div>
          <div className="operations-links">
            {device.bound_asset ? (
              <>
                <Link className="text-link" to={`/assets/${device.bound_asset.id}`}>{t('device_detail.view_asset')}</Link>
                <Link className="text-link" to={`/map?asset_id=${device.bound_asset.id}`}>{t('device_detail.view_map')}</Link>
                <Link className="text-link" to={`/tracks?asset_id=${device.bound_asset.id}`}>{t('device_detail.view_track')}</Link>
              </>
            ) : (
              <span>{t('device_detail.no_bound_asset')}</span>
            )}
          </div>
        </div>
      </section>

      <section className="detail-section">
        <h3>{t('device_detail.model_capabilities')}</h3>
        {selectedDeviceModel ? (
          <>
            <div className="detail-grid">
              <div><span>{t('device_detail.model_vendor')}</span><strong>{selectedDeviceModel.vendor?.name || selectedDeviceModel.vendor?.code || '-'}</strong></div>
              <div><span>{t('device.model')}</span><strong>{selectedDeviceModel.name || selectedDeviceModel.model_code}</strong></div>
              <div><span>{t('device.type')}</span><strong>{selectedDeviceModel.device_type || '-'}</strong></div>
              <div><span>{t('device.protocol')}</span><strong>{selectedDeviceModel.supported_protocols?.join(', ') || '-'}</strong></div>
            </div>
            <div className="tag-row">
              {modelCapabilities.length ? modelCapabilities.map(capability => <span key={capability} className="badge badge-active">{t(`device.capabilities.${capability}`)}</span>) : <span className="muted-count">{t('device_detail.no_model_capabilities')}</span>}
            </div>
            <p className="section-helper">{t('device_detail.model_capabilities_source')}</p>
            <div className="capability-readiness-list">
              {capabilityReadiness.map(item => (
                <div className="capability-readiness-item" key={item.capability}>
                  <span className={`badge ${item.ready ? 'badge-online' : item.supported ? 'badge-warning' : 'badge-inactive'}`}>{item.ready ? t('capability_readiness.ready_status') : item.supported ? t('capability_readiness.needs_context') : t('capability_readiness.unsupported_status')}</span>
                  <strong>{t(`device.capabilities.${item.capability}`)}</strong>
                  <span>{t(item.reasonKey)}</span>
                </div>
              ))}
            </div>
          </>
        ) : (
          <p className="empty-block">{modelLoadFailed ? t('device.model_fallback_notice') : t('device_detail.no_model_capabilities')}</p>
        )}
      </section>

      <section className="detail-section">
        <div className="section-header-inline">
          <h3>{t('device_detail.profile')}</h3>
          <button className="btn-secondary" type="button" onClick={() => {
            setActionError('')
            setProfileForm({
              name: device.name || '',
              serial_no: device.serial_no || '',
              model_code: device.model_code || '',
              protocol_hint: device.protocol_hint || device.protocol || 'jtt808',
              status: device.status || 'active',
              lifecycle_status: device.lifecycle_status || 'installed',
            })
          }}>{t('common.edit')}</button>
        </div>
        <div className="detail-grid">
          <div><span>{t('device.model')}</span><strong>{device.model_code || '-'}</strong></div>
          <div><span>{t('device.type')}</span><strong>{device.device_type || '-'}</strong></div>
          <div><span>{t('device.protocol')}</span><strong>{device.protocol_hint || device.protocol || '-'}</strong></div>
          <div><span>{t('device.status')}</span><strong>{device.status || '-'}</strong></div>
          <div><span>{t('device_detail.lifecycle')}</span><strong>{device.lifecycle_status || '-'}</strong></div>
          <div><span>{t('device_detail.serial_no')}</span><strong>{device.serial_no || '-'}</strong></div>
        </div>
      </section>

      <section className="detail-section">
        <div className="section-header-inline">
          <h3>{t('device_detail.bound_asset')}</h3>
          <button className="btn-secondary" type="button" onClick={() => {
            setActionError('')
            setAssetForm({ asset_id: device.bound_asset?.id || '' })
          }}>{device.bound_asset ? t('device_detail.change_asset') : t('device_detail.bind_asset')}</button>
        </div>
        {device.bound_asset ? (
          <div className="detail-grid">
            <div><span>{t('device_detail.asset_name')}</span><strong><Link className="text-link" to={`/assets/${device.bound_asset.id}`}>{device.bound_asset.name || device.bound_asset.code}</Link></strong></div>
            <div><span>{t('device_detail.asset_code')}</span><strong>{device.bound_asset.code || '-'}</strong></div>
            <div><span>{t('device_detail.asset_type')}</span><strong>{device.bound_asset.asset_type || '-'}</strong></div>
          </div>
        ) : (
          <p className="empty-block">{t('device_detail.no_bound_asset')}</p>
        )}
      </section>

      <section className="detail-section">
        <h3>{t('device_detail.latest_telemetry')}</h3>
        {latest ? (
          <div className="detail-grid">
            <div><span>{t('device_detail.last_seen')}</span><strong>{formatDate(latest.ts)}</strong></div>
            <div><span>{t('device_detail.position')}</span><strong>{formatTelemetryPosition(latest)}</strong></div>
            <div><span>{t('device_detail.speed')}</span><strong>{formatSpeed(latest.speed)}</strong></div>
            <div><span>{t('device_detail.heading')}</span><strong>{valueOrDash(latest.heading)}</strong></div>
            <div><span>{t('device_detail.ignition')}</span><strong>{valueOrDash(latest.ignition)}</strong></div>
            <div><span>{t('device_detail.fuel')}</span><strong>{latest.fuel_level ?? '-'}</strong></div>
          </div>
        ) : (
          <p className="empty-block">{t('device_detail.no_latest_telemetry')}</p>
        )}
      </section>

      <RuntimeSection runtime={device.runtime} t={t} />

      <section className="detail-section">
        <div className="section-header-inline">
          <h3>{t('device_detail.ingestion_governance')}</h3>
          <Link className="text-link" to={`/ingestion-diagnostics?keyword=${encodeURIComponent(diagnosticKeyword)}`}>{t('device_detail.review_ingestion_diagnostics')}</Link>
        </div>
        <div className="detail-grid">
          <div><span>{t('device_detail.identity_count')}</span><strong>{device.identities?.length || 0}</strong></div>
          <div><span>{t('device_detail.primary_identity')}</span><strong>{diagnosticKeyword || '-'}</strong></div>
          <div><span>{t('device_detail.bound_asset')}</span><strong>{device.bound_asset?.name || device.bound_asset?.code || '-'}</strong></div>
          <div><span>{t('device_detail.telemetry_status')}</span><strong>{latest ? t('device_detail.telemetry_present') : t('device_detail.telemetry_missing')}</strong></div>
          <div><span>{t('device_detail.media_channels')}</span><strong>{device.media_channels?.length || 0}</strong></div>
          <div><span>{t('device_detail.online_status')}</span><strong>{device.diagnostics?.online_status || '-'}</strong></div>
        </div>
        <p className="section-helper">{t('device_detail.ingestion_governance_help')}</p>
      </section>

      <section className="detail-section">
        <div className="section-header-inline">
          <h3>{t('device_detail.diagnostics')}</h3>
          <Link className="text-link" to={`/alerts?device_id=${device.id}`}>{t('device_detail.view_alerts')}</Link>
        </div>
        <div className="detail-grid">
          <div><span>{t('device_detail.platform_device_id')}</span><strong>{device.diagnostics?.platform_device_id || device.id}</strong></div>
          <div><span>{t('device_detail.preferred_protocol')}</span><strong>{device.diagnostics?.preferred_protocol || device.protocol_hint || device.protocol || '-'}</strong></div>
          <div><span>{t('device_detail.protocol_identity')}</span><strong>{device.diagnostics?.protocol_identity || '-'}</strong></div>
          <div><span>{t('device_detail.protocol_identity_type')}</span><strong>{device.diagnostics?.protocol_identity_type || '-'}</strong></div>
          <div><span>{t('device_detail.online_status')}</span><strong>{device.diagnostics?.online_status || '-'}</strong></div>
          <div><span>{t('device_detail.diagnostic_last_seen')}</span><strong>{formatDate(device.diagnostics?.last_seen_at)}</strong></div>
          <div><span>{t('device_detail.diagnostic_last_telemetry')}</span><strong>{formatDate(device.diagnostics?.last_telemetry_at)}</strong></div>
          <div><span>{t('device_detail.diagnostic_last_received')}</span><strong>{formatDate(device.diagnostics?.last_received_at)}</strong></div>
          <div><span>{t('device_detail.last_command')}</span><strong>{device.diagnostics?.last_command_type || '-'}</strong></div>
          <div><span>{t('device_detail.last_command_status')}</span><strong>{device.diagnostics?.last_command_status || '-'}</strong></div>
          <div><span>{t('device_detail.last_command_at')}</span><strong>{formatDate(device.diagnostics?.last_command_at)}</strong></div>
          <div><span>{t('device_detail.last_command_failure')}</span><strong>{device.diagnostics?.last_command_failure || '-'}</strong></div>
        </div>
        <p className="section-helper">{t('device_detail.diagnostics_help')}</p>
      </section>

      <section className="detail-section">
        <div className="section-header-inline">
          <h3>{t('device_detail.identities')}</h3>
          <button className="btn-secondary" type="button" onClick={() => {
            setActionError('')
            setIdentityForm({
              protocol: device.protocol_hint || device.protocol || 'jtt808',
              identity_type: 'terminal_id',
              raw_value: '',
              status: 'verified',
            })
          }}>{t('device_detail.add_identity')}</button>
        </div>
        {!device.identities?.length ? (
          <p className="empty-block">{t('device_detail.no_identities')}</p>
        ) : (
          <table className="data-table compact-table">
            <thead>
              <tr>
                <th>{t('device.protocol')}</th>
                <th>{t('device_detail.identity_type')}</th>
                <th>{t('device_detail.identity_raw')}</th>
                <th>{t('device_detail.identity_normalized')}</th>
                <th>{t('device.status')}</th>
              </tr>
            </thead>
            <tbody>
              {device.identities.map(identity => (
                <tr key={identity.id}>
                  <td>{identity.protocol}</td>
                  <td>{identity.identity_type}</td>
                  <td>{identity.raw_value}</td>
                  <td>{identity.normalized_value || '-'}</td>
                  <td><span className={`badge badge-${identity.status}`}>{identity.status}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      <section className="detail-section">
        <div className="section-heading-row">
          <h3>{t('device_detail.components')}</h3>
          <button className="btn-secondary" type="button" onClick={() => {
            setActionError('')
            setComponentForm({ component_type: 'media_channel', channel_no: 'CH1', name: '', semantic_type: 'front_camera', status: 'active' })
          }}>{t('device_detail.add_component')}</button>
        </div>
        {!device.components?.length ? (
          <p className="empty-block">{t('device_detail.no_components')}</p>
        ) : (
          <table className="data-table compact-table">
            <thead>
              <tr>
                <th>{t('device_detail.component_name')}</th>
                <th>{t('device_detail.component_type')}</th>
                <th>{t('device_detail.semantic_type')}</th>
                <th>{t('device_detail.channel')}</th>
                <th>{t('device.status')}</th>
              </tr>
            </thead>
            <tbody>
              {device.components.map(component => (
                <tr key={component.id}>
                  <td>{component.name || '-'}</td>
                  <td>{component.component_type}</td>
                  <td>{component.semantic_type || '-'}</td>
                  <td>{component.channel_no || '-'}</td>
                  <td><span className={`badge badge-${component.status}`}>{component.status}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      <section className="detail-section">
        <div className="section-heading-row">
          <h3>{t('device_detail.media_channels')}</h3>
          <button className="btn-secondary" type="button" onClick={() => {
            setActionError('')
            setMediaChannelForm({ channel_no: 'CH1', name: '', channel_type: 'front_camera', status: 'active' })
          }}>{t('device_detail.add_media_channel')}</button>
        </div>
        {!device.media_channels?.length ? (
          <p className="empty-block">{t('device_detail.no_media_channels')}</p>
        ) : (
          <table className="data-table compact-table">
            <thead>
              <tr>
                <th>{t('device_detail.channel')}</th>
                <th>{t('device_detail.channel_name')}</th>
                <th>{t('device_detail.channel_type')}</th>
                <th>{t('device_detail.related_component')}</th>
                <th>{t('device.status')}</th>
              </tr>
            </thead>
            <tbody>
              {device.media_channels.map(channel => (
                <tr key={channel.id}>
                  <td><strong>{channel.channel_no}</strong></td>
                  <td>{channel.name || '-'}</td>
                  <td>{channel.channel_type || '-'}</td>
                  <td>{channel.component_name || '-'}</td>
                  <td><span className={`badge badge-${channel.status}`}>{channel.status}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      {profileForm ? (
        <div className="modal-overlay" onClick={() => setProfileForm(null)}>
          <form className="modal modal-large" onClick={event => event.stopPropagation()} onSubmit={saveProfile}>
            <h3>{t('device.edit')}</h3>
            <div className="driver-form-grid">
              <label className="modal-field"><span>{requiredLabel(t('device.name'))}</span><input required value={profileForm.name || ''} onChange={event => setProfileForm({ ...profileForm, name: event.target.value })} /></label>
              <label className="modal-field"><span>{t('device_detail.serial_no')}<FieldHint text={t('device.serial_no_help')} /></span><input placeholder="SN-20260716001" value={profileForm.serial_no || ''} onChange={event => setProfileForm({ ...profileForm, serial_no: event.target.value })} /></label>
              <label className="modal-field"><span>{requiredLabel(t('device.model'))}<FieldHint text={t('device.model_help')} /></span><select required value={profileForm.model_code || ''} onChange={event => { const model = findModelByCode(deviceModels, event.target.value); setProfileForm({ ...profileForm, model_code: event.target.value, protocol_hint: model?.supported_protocols?.[0] || profileForm.protocol_hint }) }}>{deviceModels.map(model => <option key={model.id} value={model.model_code}>{modelLabel(model)}</option>)}</select></label>
              <label className="modal-field"><span>{t('device.type')}<FieldHint text={t('device.type_help')} /></span><input disabled value={findModelByCode(deviceModels, profileForm.model_code)?.device_type || device.device_type || '-'} /></label>
              <label className="modal-field"><span>{requiredLabel(t('device.protocol'))}</span><select value={profileForm.protocol_hint || 'jtt808'} onChange={event => setProfileForm({ ...profileForm, protocol_hint: event.target.value })}>{(findModelByCode(deviceModels, profileForm.model_code)?.supported_protocols || ['jtt808']).map(protocol => <option key={protocol} value={protocol}>{protocol === 'jtt808' ? t('device.protocol_jtt808') : protocol === 'teltonika_fmb' ? t('device.protocol_teltonika_fmb') : protocol}</option>)}</select></label>
              <label className="modal-field"><span>{t('device.status')}</span><select value={profileForm.status || 'active'} onChange={event => setProfileForm({ ...profileForm, status: event.target.value })}><option value="active">{t('device.status_active')}</option><option value="inactive">{t('device.status_inactive')}</option><option value="suspended">suspended</option><option value="retired">retired</option></select></label>
              <label className="modal-field"><span>{t('device_detail.lifecycle')}</span><select value={profileForm.lifecycle_status || 'installed'} onChange={event => setProfileForm({ ...profileForm, lifecycle_status: event.target.value })}><option value="inventory">inventory</option><option value="installed">installed</option><option value="repair">repair</option><option value="lost">lost</option><option value="retired">retired</option></select></label>
            </div>
            {actionError ? <p className="error-banner">{actionError}</p> : null}
            <div className="modal-actions"><button type="button" onClick={() => setProfileForm(null)}>{t('common.cancel')}</button><button className="btn-primary" disabled={saving} type="submit">{t('common.save')}</button></div>
          </form>
        </div>
      ) : null}

      {identityForm ? (
        <div className="modal-overlay" onClick={() => setIdentityForm(null)}>
          <form className="modal" onClick={event => event.stopPropagation()} onSubmit={saveIdentity}>
            <h3>{t('device_detail.add_identity')}</h3>
            <label className="modal-field"><span>{t('device.protocol')}</span><select value={identityForm.protocol || 'jtt808'} onChange={event => setIdentityForm({ ...identityForm, protocol: event.target.value })}><option value="jtt808">{t('device.protocol_jtt808')}</option><option value="jtt1078">JT/T 1078</option><option value="teltonika_fmb">{t('device.protocol_teltonika_fmb')}</option></select></label>
            <label className="modal-field"><span>{requiredLabel(t('device_detail.identity_type'))}</span><select value={identityForm.identity_type} onChange={event => setIdentityForm({ ...identityForm, identity_type: event.target.value })}><option value="terminal_id">terminal_id</option><option value="terminal_phone">terminal_phone</option><option value="imei">imei</option><option value="serial_no">serial_no</option><option value="vendor_device_id">vendor_device_id</option></select></label>
            <label className="modal-field"><span>{requiredLabel(t('device_detail.identity_raw'))}<FieldHint text={t('device.raw_value_help')} /></span><input required placeholder="013800001001 / 867123456789012" value={identityForm.raw_value} onChange={event => setIdentityForm({ ...identityForm, raw_value: event.target.value })} /></label>
            <label className="modal-field"><span>{t('device.status')}</span><select value={identityForm.status || 'verified'} onChange={event => setIdentityForm({ ...identityForm, status: event.target.value })}><option value="verified">verified</option><option value="pending">pending</option></select></label>
            {actionError ? <p className="error-banner">{actionError}</p> : null}
            <div className="modal-actions"><button type="button" onClick={() => setIdentityForm(null)}>{t('common.cancel')}</button><button className="btn-primary" disabled={saving} type="submit">{t('common.save')}</button></div>
          </form>
        </div>
      ) : null}

      {assetForm ? (
        <div className="modal-overlay" onClick={() => setAssetForm(null)}>
          <form className="modal" onClick={event => event.stopPropagation()} onSubmit={saveAssetBinding}>
            <h3>{device.bound_asset ? t('device_detail.change_asset') : t('device_detail.bind_asset')}</h3>
            <label className="modal-field">
              <span>{requiredLabel(t('device_detail.bound_asset'))}<FieldHint text={t('device.asset_binding_help')} /></span>
              <select required value={assetForm.asset_id} onChange={event => setAssetForm({ asset_id: event.target.value })}>
                <option value="">{t('common.select')}</option>
                {assets.map(asset => <option key={asset.id} value={asset.id}>{asset.plate_no || asset.name || asset.code}</option>)}
              </select>
            </label>
            {actionError ? <p className="error-banner">{actionError}</p> : null}
            <div className="modal-actions"><button type="button" onClick={() => setAssetForm(null)}>{t('common.cancel')}</button><button className="btn-primary" disabled={saving} type="submit">{t('common.save')}</button></div>
          </form>
        </div>
      ) : null}

      {componentForm ? (
        <div className="modal-overlay" onClick={() => setComponentForm(null)}>
          <form className="modal" onClick={event => event.stopPropagation()} onSubmit={saveComponent}>
            <h3>{t('device_detail.add_component')}</h3>
            <label className="modal-field"><span>{requiredLabel(t('device_detail.component_type'))}<FieldHint text={t('device_detail.component_type_help')} /></span><select aria-label={t('device_detail.component_type')} required value={componentForm.component_type} onChange={event => setComponentForm({ ...componentForm, component_type: event.target.value })}><option value="media_channel">media_channel</option><option value="io_channel">io_channel</option><option value="sensor_channel">sensor_channel</option><option value="can_channel">can_channel</option><option value="algorithm">algorithm</option></select></label>
            <label className="modal-field"><span>{requiredLabel(t('device_detail.channel'))}<FieldHint text={t('device_detail.channel_help')} /></span><input aria-label={t('device_detail.channel')} required value={componentForm.channel_no} onChange={event => setComponentForm({ ...componentForm, channel_no: event.target.value })} /></label>
            <label className="modal-field"><span>{t('device_detail.component_name')}</span><input aria-label={t('device_detail.component_name')} value={componentForm.name || ''} onChange={event => setComponentForm({ ...componentForm, name: event.target.value })} /></label>
            <label className="modal-field"><span>{requiredLabel(t('device_detail.semantic_type'))}<FieldHint text={t('device_detail.semantic_type_help')} /></span><input aria-label={t('device_detail.semantic_type')} required value={componentForm.semantic_type} onChange={event => setComponentForm({ ...componentForm, semantic_type: event.target.value })} /></label>
            <label className="modal-field"><span>{t('device_detail.bus_type')}</span><input aria-label={t('device_detail.bus_type')} value={componentForm.bus_type || ''} onChange={event => setComponentForm({ ...componentForm, bus_type: event.target.value })} /></label>
            <label className="modal-field"><span>{t('device_detail.direction')}</span><select aria-label={t('device_detail.direction')} value={componentForm.direction || ''} onChange={event => setComponentForm({ ...componentForm, direction: event.target.value || undefined })}><option value="">{t('common.select')}</option><option value="input">input</option><option value="output">output</option></select></label>
            <label className="modal-field"><span>{t('device_detail.unit')}</span><input aria-label={t('device_detail.unit')} value={componentForm.unit || ''} onChange={event => setComponentForm({ ...componentForm, unit: event.target.value })} /></label>
            <label className="modal-field"><span>{t('device.status')}</span><select aria-label={t('device.status')} value={componentForm.status || 'active'} onChange={event => setComponentForm({ ...componentForm, status: event.target.value })}><option value="active">active</option><option value="inactive">inactive</option><option value="faulty">faulty</option></select></label>
            {actionError ? <p className="error-banner">{actionError}</p> : null}
            <div className="modal-actions"><button type="button" onClick={() => setComponentForm(null)}>{t('common.cancel')}</button><button className="btn-primary" disabled={saving} type="submit">{t('common.save')}</button></div>
          </form>
        </div>
      ) : null}

      {mediaChannelForm ? (
        <div className="modal-overlay" onClick={() => setMediaChannelForm(null)}>
          <form className="modal" onClick={event => event.stopPropagation()} onSubmit={saveMediaChannel}>
            <h3>{t('device_detail.add_media_channel')}</h3>
            <label className="modal-field"><span>{requiredLabel(t('device_detail.channel'))}<FieldHint text={t('device_detail.media_channel_help')} /></span><input aria-label={t('device_detail.channel')} required value={mediaChannelForm.channel_no} onChange={event => setMediaChannelForm({ ...mediaChannelForm, channel_no: event.target.value })} /></label>
            <label className="modal-field"><span>{t('device_detail.channel_name')}</span><input aria-label={t('device_detail.channel_name')} value={mediaChannelForm.name || ''} onChange={event => setMediaChannelForm({ ...mediaChannelForm, name: event.target.value })} /></label>
            <label className="modal-field"><span>{requiredLabel(t('device_detail.channel_type'))}</span><select aria-label={t('device_detail.channel_type')} required value={mediaChannelForm.channel_type} onChange={event => setMediaChannelForm({ ...mediaChannelForm, channel_type: event.target.value })}><option value="front_camera">front_camera</option><option value="rear_camera">rear_camera</option><option value="cabin_camera">cabin_camera</option><option value="left_camera">left_camera</option><option value="right_camera">right_camera</option></select></label>
            <label className="modal-field"><span>{t('device_detail.related_component')}</span><select aria-label={t('device_detail.related_component')} value={mediaChannelForm.component_id || ''} onChange={event => setMediaChannelForm({ ...mediaChannelForm, component_id: event.target.value || undefined })}><option value="">{t('common.select')}</option>{device.components?.map(component => <option key={component.id} value={component.id}>{component.name || component.channel_no || component.semantic_type}</option>)}</select></label>
            <label className="modal-field"><span>{t('device.status')}</span><select aria-label={t('device.status')} value={mediaChannelForm.status || 'active'} onChange={event => setMediaChannelForm({ ...mediaChannelForm, status: event.target.value })}><option value="active">active</option><option value="inactive">inactive</option><option value="faulty">faulty</option></select></label>
            {actionError ? <p className="error-banner">{actionError}</p> : null}
            <div className="modal-actions"><button type="button" onClick={() => setMediaChannelForm(null)}>{t('common.cancel')}</button><button className="btn-primary" disabled={saving} type="submit">{t('common.save')}</button></div>
          </form>
        </div>
      ) : null}
    </div>
  )
}
