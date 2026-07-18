import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import { getAssets, getAssetTrack, getMapSettings } from '../api/client'
import { NoScopeState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import { selectDisplayPoint } from '../utils/coordinates'
import {
  PLAYBACK_SPEEDS,
  advancePlayback,
  buildPlaybackPoints,
  changePlaybackSpeed,
  createInitialPlaybackState,
  movePlaybackTo,
  pausePlayback,
  playPlayback,
  resetPlayback,
} from '../utils/trackPlayback'
import type { AssetTrackPoint, MapSettings, VehicleAsset } from '../types'

const FALLBACK_MAP_SETTINGS: MapSettings = {
  provider: 'osm',
  tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
  display_coord_system: 'wgs84',
  attribution: 'OpenStreetMap contributors',
  requires_coordinate_correction: false,
}

const ROUTE_SOURCE_ID = 'track-route'
const ROUTE_LAYER_ID = 'track-route-line'
const ALERT_REVIEW_WINDOW_MS = 10 * 60 * 1000

function buildRasterStyle(settings: MapSettings): maplibregl.StyleSpecification {
  return {
    version: 8,
    name: settings.provider || 'OpenStreetMap',
    sources: {
      'base-tiles': {
        type: 'raster',
        tiles: [settings.tile_url_template || FALLBACK_MAP_SETTINGS.tile_url_template],
        tileSize: 256,
        attribution: settings.attribution || FALLBACK_MAP_SETTINGS.attribution,
      },
    },
    layers: [
      {
        id: 'base-tiles',
        type: 'raster',
        source: 'base-tiles',
        minzoom: 0,
        maxzoom: 19,
      },
    ],
  }
}

function toDatetimeLocal(value: Date) {
  const offsetMs = value.getTimezoneOffset() * 60 * 1000
  return new Date(value.getTime() - offsetMs).toISOString().slice(0, 16)
}

function parseDateParam(value: string | null) {
  if (!value) return null
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? null : date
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

function createTrackMarker(className: string) {
  const element = document.createElement('div')
  element.className = `track-marker ${className}`
  return element
}

function clearRouteLayer(map: maplibregl.Map) {
  if (map.getLayer(ROUTE_LAYER_ID)) map.removeLayer(ROUTE_LAYER_ID)
  if (map.getSource(ROUTE_SOURCE_ID)) map.removeSource(ROUTE_SOURCE_ID)
}

function assetLabel(asset: VehicleAsset) {
  const identity = asset.plate_no || asset.plate || asset.code || asset.id
  return asset.name ? `${asset.name} (${identity})` : identity
}

export default function TrackHistory() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const [searchParams] = useSearchParams()
  const reviewAlertID = searchParams.get('alert_id')
  const reviewAlertTime = parseDateParam(searchParams.get('alert_time'))
  const reviewAlertType = searchParams.get('alert_type') || ''
  const reviewFrom = parseDateParam(searchParams.get('from')) || (reviewAlertTime ? new Date(reviewAlertTime.getTime() - ALERT_REVIEW_WINDOW_MS) : null)
  const reviewTo = parseDateParam(searchParams.get('to')) || (reviewAlertTime ? new Date(reviewAlertTime.getTime() + ALERT_REVIEW_WINDOW_MS) : null)
  const isReviewMode = Boolean(reviewAlertID && reviewAlertTime)
  const [assets, setAssets] = useState<VehicleAsset[]>([])
  const [selectedAssetID, setSelectedAssetID] = useState(searchParams.get('asset_id') || '')
  const [from, setFrom] = useState(() => toDatetimeLocal(reviewFrom || new Date(Date.now() - 60 * 60 * 1000)))
  const [to, setTo] = useState(() => toDatetimeLocal(reviewTo || new Date()))
  const [points, setPoints] = useState<AssetTrackPoint[]>([])
  const [loadingAssets, setLoadingAssets] = useState(true)
  const [loadingTrack, setLoadingTrack] = useState(false)
  const [mapSettings, setMapSettings] = useState<MapSettings>(FALLBACK_MAP_SETTINGS)
  const [mapReady, setMapReady] = useState(false)
  const [playback, setPlayback] = useState(() => createInitialPlaybackState(0))
  const [error, setError] = useState(false)
  const mapContainer = useRef<HTMLDivElement>(null)
  const mapRef = useRef<maplibregl.Map | null>(null)
  const movingMarkerRef = useRef<maplibregl.Marker | null>(null)
  const startMarkerRef = useRef<maplibregl.Marker | null>(null)
  const endMarkerRef = useRef<maplibregl.Marker | null>(null)
  const alertMarkerRef = useRef<maplibregl.Marker | null>(null)
  const didAutoQueryRef = useRef(false)

  useEffect(() => {
    let cancelled = false
    getMapSettings()
      .then(settings => {
        if (!cancelled) setMapSettings({ ...FALLBACK_MAP_SETTINGS, ...settings })
      })
      .catch(() => {
        if (!cancelled) setMapSettings(FALLBACK_MAP_SETTINGS)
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
  const playbackPoints = useMemo(
    () => buildPlaybackPoints(points, mapSettings.display_coord_system),
    [mapSettings.display_coord_system, points],
  )
  const currentPoint = playbackPoints[playback.currentIndex]

  useEffect(() => {
    setPlayback(createInitialPlaybackState(playbackPoints.length))
  }, [playbackPoints.length])

  useEffect(() => {
    if (!playback.isPlaying || playbackPoints.length <= 1) return
    const interval = window.setInterval(() => {
      setPlayback(current => advancePlayback(current))
    }, Math.max(250, 1000 / playback.speedMultiplier))
    return () => window.clearInterval(interval)
  }, [playback.isPlaying, playback.speedMultiplier, playbackPoints.length])

  useEffect(() => {
    if (scopeLoading || loadingAssets || !hasBusinessScope) return
    if (!mapContainer.current || mapRef.current) return
    const map = new maplibregl.Map({
      container: mapContainer.current,
      style: buildRasterStyle(mapSettings),
      center: [116.4074, 39.9042],
      zoom: 11,
    })
    map.addControl(new maplibregl.NavigationControl(), 'top-right')
    map.on('load', () => setMapReady(true))
    mapRef.current = map
    return () => {
      movingMarkerRef.current?.remove()
      startMarkerRef.current?.remove()
      endMarkerRef.current?.remove()
      alertMarkerRef.current?.remove()
      map.remove()
      mapRef.current = null
      movingMarkerRef.current = null
      startMarkerRef.current = null
      endMarkerRef.current = null
      alertMarkerRef.current = null
      setMapReady(false)
    }
  }, [hasBusinessScope, loadingAssets, mapSettings, scopeLoading])

  useEffect(() => {
    const map = mapRef.current
    if (!map || !mapReady) return

    if (playbackPoints.length === 0) {
      movingMarkerRef.current?.remove()
      startMarkerRef.current?.remove()
      endMarkerRef.current?.remove()
      alertMarkerRef.current?.remove()
      movingMarkerRef.current = null
      startMarkerRef.current = null
      endMarkerRef.current = null
      alertMarkerRef.current = null
      clearRouteLayer(map)
      return
    }

    if (playbackPoints.length < 2) {
      clearRouteLayer(map)
    } else {
      const routeData: GeoJSON.Feature<GeoJSON.LineString> = {
        type: 'Feature',
        properties: {},
        geometry: {
          type: 'LineString',
          coordinates: playbackPoints.map(point => point.coordinates),
        },
      }
      const source = map.getSource(ROUTE_SOURCE_ID) as maplibregl.GeoJSONSource | undefined
      if (source?.setData) {
        source.setData(routeData)
      } else {
        map.addSource(ROUTE_SOURCE_ID, {
          type: 'geojson',
          data: routeData,
        })
        map.addLayer({
          id: ROUTE_LAYER_ID,
          type: 'line',
          source: ROUTE_SOURCE_ID,
          paint: {
            'line-color': '#2563eb',
            'line-width': 4,
            'line-opacity': 0.85,
          },
        })
      }
    }

    const firstPoint = playbackPoints[0]
    const lastPoint = playbackPoints[playbackPoints.length - 1]
    const bounds = new maplibregl.LngLatBounds()
    playbackPoints.forEach(point => bounds.extend(point.coordinates))
    if (!bounds.isEmpty()) {
      map.fitBounds(bounds, { padding: 72, maxZoom: 14, duration: 0 })
    }

    startMarkerRef.current?.remove()
    endMarkerRef.current?.remove()
    startMarkerRef.current = new maplibregl.Marker({ element: createTrackMarker('track-marker-start') })
      .setLngLat(firstPoint.coordinates)
      .addTo(map)
    endMarkerRef.current = new maplibregl.Marker({ element: createTrackMarker('track-marker-end') })
      .setLngLat(lastPoint.coordinates)
      .addTo(map)

    alertMarkerRef.current?.remove()
    alertMarkerRef.current = null
    if (isReviewMode && reviewAlertTime) {
      const alertEpoch = reviewAlertTime.getTime()
      const closestPoint = playbackPoints.reduce((closest, point) => {
        const currentDelta = Math.abs(new Date(point.ts).getTime() - alertEpoch)
        const closestDelta = Math.abs(new Date(closest.ts).getTime() - alertEpoch)
        return currentDelta < closestDelta ? point : closest
      }, playbackPoints[0])
      alertMarkerRef.current = new maplibregl.Marker({ element: createTrackMarker('track-marker-alert') })
        .setLngLat(closestPoint.coordinates)
        .addTo(map)
    }
  }, [isReviewMode, mapReady, playbackPoints, reviewAlertTime])

  useEffect(() => {
    const map = mapRef.current
    if (!map || !mapReady || !currentPoint) return
    if (!movingMarkerRef.current) {
      movingMarkerRef.current = new maplibregl.Marker({ element: createTrackMarker('track-marker-current') })
        .setLngLat(currentPoint.coordinates)
        .addTo(map)
      return
    }
    movingMarkerRef.current.setLngLat(currentPoint.coordinates)
  }, [currentPoint, mapReady])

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

  useEffect(() => {
    if (!isReviewMode || didAutoQueryRef.current) return
    if (scopeLoading || loadingAssets || !hasBusinessScope || !selectedAssetID) return
    didAutoQueryRef.current = true
    queryTrack()
  }, [hasBusinessScope, isReviewMode, loadingAssets, scopeLoading, selectedAssetID])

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
      {isReviewMode ? (
        <section className="detail-section review-context-banner">
          <div>
            <strong>{t('track_history.alert_review')}</strong>
            <p>
              {t('track_history.alert_review_context')}: {reviewAlertType ? t(`alert.types.${reviewAlertType}`) : '-'} · {reviewAlertTime ? formatDate(reviewAlertTime.toISOString()) : '-'}
            </p>
          </div>
          {reviewAlertID ? <Link className="btn-secondary" to={`/alerts?alert_id=${encodeURIComponent(reviewAlertID)}`}>{t('track_history.back_to_alert')}</Link> : null}
        </section>
      ) : null}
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

      <section className="detail-section track-workspace">
        <div className="section-toolbar">
          <h3>{t('track_history.route_map')}</h3>
          <span className="muted-count">{t('track_history.point_count')}: {playbackPoints.length}</span>
        </div>
        <div ref={mapContainer} className="track-map" data-testid="track-map" aria-label={t('track_history.route_map')} />
        {playbackPoints.length === 0 || !currentPoint ? (
          <p className="empty playback-empty">{t('track_history.no_playback_points')}</p>
        ) : (
          <>
            <div className="playback-panel">
              <div>
                <h3>{t('track_history.playback')}</h3>
                <p className="detail-subtitle" data-testid="playback-index">
                  {t('track_history.point_index')}: {playback.currentIndex + 1} / {playbackPoints.length}
                </p>
              </div>
              <div className="playback-controls">
                <button
                  className="btn-primary"
                  onClick={() => setPlayback(current => playPlayback(current))}
                  disabled={playbackPoints.length <= 1 || playback.isPlaying}
                >
                  {t('track_history.play')}
                </button>
                <button
                  className="btn-secondary"
                  onClick={() => setPlayback(current => pausePlayback(current))}
                  disabled={!playback.isPlaying}
                >
                  {t('track_history.pause')}
                </button>
                <button
                  className="btn-secondary"
                  onClick={() => setPlayback(current => resetPlayback(current))}
                >
                  {t('track_history.reset')}
                </button>
                <label className="field-inline">
                  <span>{t('track_history.playback_speed')}</span>
                  <select
                    aria-label={t('track_history.playback_speed')}
                    value={playback.speedMultiplier}
                    onChange={event => setPlayback(current => changePlaybackSpeed(current, Number(event.target.value)))}
                  >
                    {PLAYBACK_SPEEDS.map(speed => <option key={speed} value={speed}>{speed}x</option>)}
                  </select>
                </label>
              </div>
            </div>
            <input
              className="track-timeline"
              type="range"
              min={0}
              max={Math.max(playbackPoints.length - 1, 0)}
              value={playback.currentIndex}
              aria-label={t('track_history.timeline')}
              onChange={event => setPlayback(current => movePlaybackTo(current, Number(event.target.value)))}
            />
            <div className="current-point-grid">
              <div><span>{t('track_history.current_point')}</span><strong>{formatDate(currentPoint.ts)}</strong></div>
              <div><span>{t('track_history.source_device')}</span><strong>{currentPoint.device_id}</strong></div>
              <div><span>{t('track_history.speed')}</span><strong>{formatNumber(currentPoint.speed)} km/h</strong></div>
              <div><span>{t('track_history.heading')}</span><strong>{formatNumber(currentPoint.heading, 0)}°</strong></div>
              <div><span>{t('track_history.coord_system')}</span><strong>{currentPoint.coord_system || '-'}</strong></div>
              <div><span>{t('track_history.coordinate_source')}</span><strong>{currentPoint.coordinate_source}</strong></div>
            </div>
          </>
        )}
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
                displayCoordSystem: mapSettings.display_coord_system,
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
