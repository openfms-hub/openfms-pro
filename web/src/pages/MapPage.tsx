import { useEffect, useRef, useState, useCallback } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import { useWebSocket, useRealtimePositions } from '../hooks/useWebSocket'
import { getDeviceLocation, getDevices, getMapSettings } from '../api/client'
import { NoScopeState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import { geoPositionToPoint, selectDisplayPoint } from '../utils/coordinates'
import type { Device, DevicePosition, MapSettings, TelemetryRecord } from '../types'

const STATUS_COLORS: Record<string, string> = {
  online: '#22c55e',
  offline: '#6b7280',
  alert: '#ef4444',
}

const FALLBACK_MAP_SETTINGS: MapSettings = {
  provider: 'osm',
  tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
  display_coord_system: 'wgs84',
  attribution: 'OpenStreetMap contributors',
  requires_coordinate_correction: false,
}

function escapeHtml(value: string) {
  return value.replace(/[&<>"']/g, char => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
  }[char] || char))
}

function formatDate(value?: string | null) {
  if (!value) return '-'
  return new Date(value).toLocaleString()
}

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

export default function MapPage() {
  const { t } = useTranslation()
  const location = useLocation()
  const { loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const mapContainer = useRef<HTMLDivElement>(null)
  const mapRef = useRef<maplibregl.Map | null>(null)
  const markersRef = useRef<Map<string, maplibregl.Marker>>(new Map())
  const [positions, setPositions] = useState<DevicePosition[]>([])
  const [devices, setDevices] = useState<Device[]>([])
  const [selectedPosition, setSelectedPosition] = useState<DevicePosition | null>(null)
  const [mapSettings, setMapSettings] = useState<MapSettings>(FALLBACK_MAP_SETTINGS)
  const [mapReady, setMapReady] = useState(false)
  const hasFitBoundsRef = useRef(false)
  const fitFocusRef = useRef<string | null>(null)
  const focusAssetId = new URLSearchParams(location.search).get('asset_id')

  const findDeviceForPosition = useCallback((pos: DevicePosition) => {
    return devices.find(device => (
      device.id === pos.device_id ||
      device.device_id === pos.device_id ||
      device.latest_telemetry?.device_id === pos.device_id ||
      device.bound_asset?.id === pos.asset_id
    ))
  }, [devices])

  const buildPopupHtml = useCallback((pos: DevicePosition) => {
    const device = findDeviceForPosition(pos)
    const assetName = pos.asset_name || device?.bound_asset?.name || device?.bound_asset?.code || pos.asset_id || '-'
    const deviceName = pos.device_name || device?.name || device?.device_id || pos.device_id
    const assetLinks = pos.asset_id
      ? `<div class="map-popup-actions"><a href="/assets/${encodeURIComponent(pos.asset_id)}">${escapeHtml(t('map.asset_detail'))}</a><a href="/tracks?asset_id=${encodeURIComponent(pos.asset_id)}">${escapeHtml(t('map.view_track'))}</a></div>`
      : ''
    return [
      `<div class="map-popup">`,
      `<strong class="map-popup-title">${escapeHtml(t('map.asset_info'))}</strong>`,
      `<div><span>${escapeHtml(t('map.asset'))}</span><b>${escapeHtml(assetName)}</b></div>`,
      `<div><span>${escapeHtml(t('map.device'))}</span><b>${escapeHtml(deviceName)}</b></div>`,
      `<div><span>${escapeHtml(t('map.speed'))}</span><b>${pos.speed.toFixed(1)} km/h</b></div>`,
      `<div><span>${escapeHtml(t('map.status'))}</span><b>${escapeHtml(pos.status)}</b></div>`,
      `<div><span>${escapeHtml(t('map.last_seen'))}</span><b>${escapeHtml(formatDate(pos.ts))}</b></div>`,
      assetLinks,
      `</div>`,
    ].join('')
  }, [findDeviceForPosition, t])

  const onPositions = useCallback((ps: DevicePosition[]) => {
    setPositions(ps)
  }, [])

  useEffect(() => {
    const map = mapRef.current
    if (!mapReady || !map || positions.length === 0) return
    if (fitFocusRef.current !== focusAssetId) {
      hasFitBoundsRef.current = false
      fitFocusRef.current = focusAssetId
    }

    positions.forEach(pos => {
      const selectedPoint = selectDisplayPoint({
        position: pos.position ?? { type: 'Point', coordinates: [pos.longitude, pos.latitude], coord_system: 'wgs84' },
        display_position: pos.display_position,
        displayCoordSystem: mapSettings.display_coord_system,
      })
      if (!selectedPoint) return
      const [longitude, latitude] = selectedPoint.point.coordinates
      const markerKey = pos.asset_id ?? pos.device_id
      const existing = markersRef.current.get(markerKey)
      const color = STATUS_COLORS[pos.status] || STATUS_COLORS.online
      const popupHtml = buildPopupHtml(pos)
      if (existing) {
        const element = existing.getElement()
        existing.setLngLat([longitude, latitude])
        element.style.backgroundColor = color
        element.title = `${markerKey} - ${pos.speed.toFixed(1)} km/h`
        element.onclick = () => setSelectedPosition(pos)
        existing.setPopup(new maplibregl.Popup({ offset: 25 }).setHTML(popupHtml))
      } else {
        const el = document.createElement('div')
        el.className = 'vehicle-marker'
        el.dataset.markerKey = markerKey
        el.style.backgroundColor = color
        el.style.width = '16px'
        el.style.height = '16px'
        el.style.borderRadius = '50%'
        el.style.border = '3px solid white'
        el.style.boxShadow = '0 2px 6px rgba(0,0,0,0.3)'
        el.style.cursor = 'pointer'
        el.title = `${markerKey} - ${pos.speed.toFixed(1)} km/h`
        el.addEventListener('click', () => setSelectedPosition(pos))

        const marker = new maplibregl.Marker({ element: el })
          .setLngLat([longitude, latitude])
          .setPopup(new maplibregl.Popup({ offset: 25 }).setHTML(popupHtml))
          .addTo(map)
        markersRef.current.set(markerKey, marker)
      }
    })

    if (!hasFitBoundsRef.current) {
      const bounds = new maplibregl.LngLatBounds()
      const focusPositions = focusAssetId ? positions.filter(pos => pos.asset_id === focusAssetId) : []
      const matchedFocus = focusPositions.length > 0
      const boundsPositions = focusPositions.length > 0 ? focusPositions : positions
      boundsPositions.forEach(pos => {
        const selectedPoint = selectDisplayPoint({
          position: pos.position ?? { type: 'Point', coordinates: [pos.longitude, pos.latitude], coord_system: 'wgs84' },
          display_position: pos.display_position,
          displayCoordSystem: mapSettings.display_coord_system,
        })
        if (selectedPoint) bounds.extend(selectedPoint.point.coordinates)
      })
      if (!bounds.isEmpty()) {
        map.fitBounds(bounds, { padding: 80, maxZoom: 12, duration: 0 })
        hasFitBoundsRef.current = !focusAssetId || matchedFocus
      }
    }
  }, [buildPopupHtml, focusAssetId, mapReady, mapSettings.display_coord_system, positions])

  useEffect(() => {
    setSelectedPosition(current => {
      if (!current) return current
      return positions.find(pos => (pos.asset_id ?? pos.device_id) === (current.asset_id ?? current.device_id)) || null
    })
  }, [positions])

  useEffect(() => {
    let cancelled = false
    getMapSettings()
      .then(settings => {
        if (!cancelled) setMapSettings(settings)
      })
      .catch(() => {
        if (!cancelled) setMapSettings(FALLBACK_MAP_SETTINGS)
      })
    return () => { cancelled = true }
  }, [])

  useEffect(() => {
    if (scopeLoading) return
    if (!hasBusinessScope) {
      setDevices([])
      onPositions([])
      return
    }
    let cancelled = false
    async function loadInitialPositions() {
      try {
        const list = await getDevices()
        if (cancelled) return
        const validDevices = Array.isArray(list) ? list : []
        setDevices(validDevices)

        const loaded: Array<DevicePosition | null> = await Promise.all(
          validDevices.map(async device => {
            try {
              const loc = await getDeviceLocation(device.id) as TelemetryRecord
              const rawPoint = geoPositionToPoint(loc.position) ?? {
                type: 'Point' as const,
                coordinates: [loc.longitude, loc.latitude],
                coord_system: 'wgs84',
              }
              const displayPoint = geoPositionToPoint(loc.display_position)
              const selectedPoint = selectDisplayPoint({
                position: rawPoint,
                display_position: displayPoint,
                displayCoordSystem: mapSettings.display_coord_system,
              })
              if (!selectedPoint) return null
              const status: DevicePosition['status'] = device.status === 'offline' ? 'offline' : 'online'
              const [longitude, latitude] = selectedPoint.point.coordinates
              return {
                device_id: loc.device_id,
                asset_id: loc.asset_id,
                latitude,
                longitude,
                position: rawPoint,
                display_position: displayPoint,
                speed: loc.speed,
                heading: loc.heading,
                ts: loc.ts,
                status,
                asset_name: device.bound_asset?.name || device.bound_asset?.code,
                device_name: device.name || device.device_id,
              } satisfies DevicePosition
            } catch {
              return null
            }
          }),
        )
        if (!cancelled) {
          onPositions(loaded.filter((pos): pos is DevicePosition => pos !== null))
        }
      } catch {
        if (!cancelled) setDevices([])
      }
    }
    loadInitialPositions()
    return () => { cancelled = true }
  }, [scopeLoading, hasBusinessScope, mapSettings.display_coord_system, onPositions])

  const handleMessage = useRealtimePositions(onPositions)
  const wsEnabled = !scopeLoading && hasBusinessScope

  const { connected } = useWebSocket(handleMessage, {
    enabled: wsEnabled,
    subscribeAll: wsEnabled,
    subscriptions: wsEnabled ? devices.map(device => device.imei || device.device_id).filter(Boolean) : [],
  })

  useEffect(() => {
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
    return () => { map.remove(); mapRef.current = null; setMapReady(false) }
  }, [mapSettings])

  const selectedDevice = selectedPosition ? findDeviceForPosition(selectedPosition) : undefined
  const selectedAssetName = selectedPosition
    ? selectedPosition.asset_name || selectedDevice?.bound_asset?.name || selectedDevice?.bound_asset?.code || selectedPosition.asset_id || '-'
    : '-'
  const selectedDeviceName = selectedPosition
    ? selectedPosition.device_name || selectedDevice?.name || selectedDevice?.device_id || selectedPosition.device_id
    : '-'

  return (
    <div className="map-page">
      <div className="map-header">
        <h2>{t('nav.map')}</h2>
        <div className="map-status">
          <span className={`ws-indicator ${connected ? 'connected' : 'disconnected'}`} />
          {connected ? t('status.online') : t('status.offline')}
          <span className="position-count">{t('map.position_count', { count: positions.length })}</span>
        </div>
      </div>
      {!scopeLoading && !hasBusinessScope ? <NoScopeState /> : (
        <div className="map-workspace">
          <div ref={mapContainer} className="map-container" />
          {selectedPosition ? (
            <aside className="map-asset-panel" aria-label={t('map.asset_panel')}>
              <div className="map-asset-panel-header">
                <div>
                  <span>{t('map.asset_info')}</span>
                  <strong>{selectedAssetName}</strong>
                </div>
                <button type="button" onClick={() => setSelectedPosition(null)} aria-label={t('common.close')}>×</button>
              </div>
              <div className="detail-grid">
                <div><span>{t('map.asset')}</span><strong>{selectedAssetName}</strong></div>
                <div><span>{t('map.device')}</span><strong>{selectedDeviceName}</strong></div>
                <div><span>{t('map.speed')}</span><strong>{selectedPosition.speed.toFixed(1)} km/h</strong></div>
                <div><span>{t('map.status')}</span><strong>{selectedPosition.status}</strong></div>
                <div><span>{t('map.last_seen')}</span><strong>{formatDate(selectedPosition.ts)}</strong></div>
              </div>
              <div className="table-actions">
                {selectedPosition.asset_id ? <Link className="text-link" to={`/assets/${selectedPosition.asset_id}`}>{t('map.asset_detail')}</Link> : null}
                {selectedPosition.asset_id ? <Link className="text-link" to={`/tracks?asset_id=${selectedPosition.asset_id}`}>{t('map.view_track')}</Link> : null}
              </div>
            </aside>
          ) : null}
        </div>
      )}
    </div>
  )
}
