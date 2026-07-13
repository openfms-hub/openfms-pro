import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getAssetDetail, getMapSettings } from '../api/client'
import { selectDisplayPoint } from '../utils/coordinates'
import type { Alert, AssetDetail as AssetDetailType, AssetState, GeoJSONPoint, RuntimeSummary } from '../types'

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

function runtimeSourceDevice(runtime?: RuntimeSummary | null) {
  return runtime?.source_device_name || runtime?.source_device_id || '-'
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

export default function AssetDetail() {
  const { t } = useTranslation()
  const { id } = useParams()
  const [detail, setDetail] = useState<AssetDetailType | null>(null)
  const [displayCoordSystem, setDisplayCoordSystem] = useState('wgs84')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)

  useEffect(() => {
    if (!id) return
    setLoading(true)
    setError(false)
    getAssetDetail(id)
      .then(setDetail)
      .catch(() => setError(true))
      .finally(() => setLoading(false))
  }, [id])

  useEffect(() => {
    let cancelled = false
    getMapSettings()
      .then(settings => {
        if (!cancelled) setDisplayCoordSystem(settings.display_coord_system || 'wgs84')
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

  return (
    <div className="page detail-page">
      <div className="page-header">
        <div>
          <Link className="text-link" to="/vehicles">{t('common.back')}</Link>
          <h2>{assetTitle}</h2>
          <div className="detail-subtitle">
            <span>{asset.code || '-'}</span>
            <span>{asset.plate_no || asset.plate || '-'}</span>
            <span className={`badge badge-${asset.status || 'offline'}`}>{asset.status || '-'}</span>
          </div>
        </div>
        <div>
          <Link className="btn-secondary" to={`/?asset_id=${asset.id}`}>{t('asset_detail.view_map')}</Link>
          <Link className="btn-secondary" to={`/alerts?asset_id=${asset.id}`}>{t('asset_detail.view_alerts')}</Link>
          <Link className="btn-primary" to={`/tracks?asset_id=${asset.id}`}>{t('asset_detail.view_track')}</Link>
        </div>
      </div>

      <section className="detail-section">
        <h3>{t('asset_detail.profile')}</h3>
        <div className="detail-grid">
          <div><span>{t('vehicle.plate')}</span><strong>{asset.plate_no || asset.plate || '-'}</strong></div>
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

      <section className="detail-section">
        <h3>{t('asset_detail.bound_devices')}</h3>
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
