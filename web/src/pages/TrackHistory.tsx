import { useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getAssets, getAssetTrack, getMapSettings } from '../api/client'
import { NoScopeState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import { selectDisplayPoint } from '../utils/coordinates'
import type { AssetTrackPoint, VehicleAsset } from '../types'

function toDatetimeLocal(value: Date) {
  const offsetMs = value.getTimezoneOffset() * 60 * 1000
  return new Date(value.getTime() - offsetMs).toISOString().slice(0, 16)
}

function toIso(value: string) {
  return value ? new Date(value).toISOString() : undefined
}

function formatDate(value: string) {
  return new Date(value).toLocaleString('sv-SE', { hour12: false })
}

function formatNumber(value: number | undefined, digits = 1) {
  return typeof value === 'number' ? value.toFixed(digits) : '-'
}

function assetLabel(asset: VehicleAsset) {
  const identity = asset.plate_no || asset.plate || asset.code || asset.id
  return asset.name ? `${asset.name} (${identity})` : identity
}

export default function TrackHistory() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const [searchParams] = useSearchParams()
  const [assets, setAssets] = useState<VehicleAsset[]>([])
  const [selectedAssetID, setSelectedAssetID] = useState(searchParams.get('asset_id') || '')
  const [from, setFrom] = useState(() => toDatetimeLocal(new Date(Date.now() - 60 * 60 * 1000)))
  const [to, setTo] = useState(() => toDatetimeLocal(new Date()))
  const [points, setPoints] = useState<AssetTrackPoint[]>([])
  const [loadingAssets, setLoadingAssets] = useState(true)
  const [loadingTrack, setLoadingTrack] = useState(false)
  const [displayCoordSystem, setDisplayCoordSystem] = useState('wgs84')
  const [error, setError] = useState(false)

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

  useEffect(() => {
    if (scopeLoading) return
    if (!hasBusinessScope) {
      setAssets([])
      setSelectedAssetID('')
      setLoadingAssets(false)
      return
    }
    setLoadingAssets(true)
    setError(false)
    getAssets()
      .then(rows => {
        const list = Array.isArray(rows) ? rows : []
        setAssets(list)
        setSelectedAssetID(current => current || list[0]?.id || '')
      })
      .catch(() => setError(true))
      .finally(() => setLoadingAssets(false))
  }, [scopeLoading, hasBusinessScope])

  const selectedAsset = useMemo(
    () => assets.find(asset => asset.id === selectedAssetID),
    [assets, selectedAssetID],
  )

  const queryTrack = async () => {
    if (!selectedAssetID) return
    setLoadingTrack(true)
    setError(false)
    try {
      const rows = await getAssetTrack(selectedAssetID, { from: toIso(from), to: toIso(to) })
      setPoints(Array.isArray(rows) ? rows : [])
    } catch {
      setError(true)
      setPoints([])
    } finally {
      setLoadingTrack(false)
    }
  }

  return (
    <div className="page detail-page">
      <div className="page-header">
        <div>
          <h2>{t('track_history.title')}</h2>
          <div className="detail-subtitle">
            <span>{selectedAsset ? assetLabel(selectedAsset) : t('track_history.select_asset')}</span>
          </div>
        </div>
        {selectedAssetID && (
          <Link className="btn-primary" to={`/assets/${selectedAssetID}`}>{t('track_history.view_asset')}</Link>
        )}
      </div>

      {scopeLoading || loadingAssets ? <p>{t('common.loading')}</p> : !hasBusinessScope ? <NoScopeState /> : (
      <>
      <section className="detail-section">
        <div className="track-filters">
          <label className="field-inline">
            <span>{t('track_history.asset')}</span>
            <select
              aria-label={t('track_history.asset')}
              value={selectedAssetID}
              onChange={event => setSelectedAssetID(event.target.value)}
              disabled={loadingAssets}
            >
              <option value="">{t('track_history.select_asset')}</option>
              {assets.map(asset => (
                <option key={asset.id} value={asset.id}>{assetLabel(asset)}</option>
              ))}
            </select>
          </label>
          <label className="field-inline">
            <span>{t('track_history.from')}</span>
            <input
              aria-label={t('track_history.from')}
              type="datetime-local"
              value={from}
              onChange={event => setFrom(event.target.value)}
            />
          </label>
          <label className="field-inline">
            <span>{t('track_history.to')}</span>
            <input
              aria-label={t('track_history.to')}
              type="datetime-local"
              value={to}
              onChange={event => setTo(event.target.value)}
            />
          </label>
          <button className="btn-primary" onClick={queryTrack} disabled={!selectedAssetID || loadingTrack}>
            {loadingTrack ? t('common.loading') : t('track_history.query')}
          </button>
        </div>
        {error && <p className="error-banner">{t('common.error')}</p>}
      </section>

      <section className="detail-section">
        <div className="section-toolbar">
          <h3>{t('track_history.points')}</h3>
          <span className="muted-count">{t('track_history.point_count')}: {points.length}</span>
        </div>
        <table className="data-table compact-table">
          <thead>
            <tr>
              <th>{t('track_history.time')}</th>
              <th>{t('device.device_id')}</th>
              <th>{t('track_history.speed')}</th>
              <th>{t('track_history.heading')}</th>
              <th>{t('track_history.longitude')}</th>
              <th>{t('track_history.latitude')}</th>
              <th>{t('track_history.coord_system')}</th>
            </tr>
          </thead>
          <tbody>
            {points.length === 0 ? (
              <tr><td colSpan={7} className="empty">{t('track_history.no_data')}</td></tr>
            ) : points.map(point => {
              const selectedPoint = selectDisplayPoint({
                position: point.position,
                display_position: point.display_position,
                displayCoordSystem,
              })
              const [lng, lat] = selectedPoint?.point.coordinates ?? point.position.coordinates
              return (
                <tr key={`${point.device_id}-${point.ts}`}>
                  <td>{formatDate(point.ts)}</td>
                  <td>{point.device_id}</td>
                  <td>{formatNumber(point.speed)} km/h</td>
                  <td>{formatNumber(point.heading, 0)}°</td>
                  <td>{lng.toFixed(6)}</td>
                  <td>{lat.toFixed(6)}</td>
                  <td>{selectedPoint?.point.coord_system || point.position.coord_system || '-'}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </section>
      </>
      )}
    </div>
  )
}
