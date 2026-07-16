import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getDevice, getDeviceLocation } from '../api/client'
import type { Device, RuntimeSummary, TelemetryObservation } from '../types'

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

export default function DeviceDetail() {
  const { t } = useTranslation()
  const { id } = useParams()
  const [device, setDevice] = useState<Device | null>(null)
  const [latest, setLatest] = useState<TelemetryObservation | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)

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
        <h3>{t('device_detail.profile')}</h3>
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
        <h3>{t('device_detail.bound_asset')}</h3>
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
        <h3>{t('device_detail.identities')}</h3>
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
        <h3>{t('device_detail.components')}</h3>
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
        <h3>{t('device_detail.media_channels')}</h3>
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
    </div>
  )
}
