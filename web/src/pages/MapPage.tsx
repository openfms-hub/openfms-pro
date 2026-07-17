import { useEffect, useRef, useState, useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import { useWebSocket, useRealtimePositions } from '../hooks/useWebSocket'
import { getDeviceLocation, getDevices, getMapSettings } from '../api/client'
import { DockableOrganizationTreePanel } from '../components/organization'
import { NoScopeState } from '../components/ScopeState'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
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
  const [searchParams, setSearchParams] = useSearchParams()
  const { scope, activeScope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const { dockPosition } = useOrganizationTreeDockPreference()
  const mapContainer = useRef<HTMLDivElement>(null)
  const mapRef = useRef<maplibregl.Map | null>(null)
  const markersRef = useRef<Map<string, maplibregl.Marker>>(new Map())
  const [positions, setPositions] = useState<DevicePosition[]>([])
  const [devices, setDevices] = useState<Device[]>([])
  const [focusedAssetKey, setFocusedAssetKey] = useState<string | null>(null)
  const [assetKeyword, setAssetKeyword] = useState('')
  const [assetStatusFilter, setAssetStatusFilter] = useState('')
  const [mapSettings, setMapSettings] = useState<MapSettings>(FALLBACK_MAP_SETTINGS)
  const [mapReady, setMapReady] = useState(false)
  const hasFitBoundsRef = useRef(false)
  const fitFocusRef = useRef<string | null>(null)
  const focusAssetId = searchParams.get('asset_id')
  const requestedOrganizationId = searchParams.get('organization_id') || undefined
  const visibleOrganizations = organizationsWithinActiveScope(scope, activeScope)
  const requestedOrganizationIsVisible = !requestedOrganizationId
    || visibleOrganizations.some(organization => organization.id === requestedOrganizationId)
  const effectiveRequestedOrganizationId = requestedOrganizationIsVisible ? requestedOrganizationId : undefined
  const pageOrganizationScope = resolvePageOrganizationScope(activeScope, visibleOrganizations, effectiveRequestedOrganizationId)
  const mapDockPosition = dockPosition === 'right' ? 'right' : 'left'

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

  const positionKey = (pos: DevicePosition) => pos.asset_id ?? pos.device_id
  const uniquePositionsByKey = (values: DevicePosition[]) => Array.from(values.reduce((items, pos) => {
    const key = positionKey(pos)
    if (!items.has(key)) items.set(key, pos)
    return items
  }, new Map<string, DevicePosition>()).values())

  const focusPosition = useCallback((pos: DevicePosition) => {
    const map = mapRef.current
    if (!map) return
    const selectedPoint = selectDisplayPoint({
      position: pos.position ?? { type: 'Point', coordinates: [pos.longitude, pos.latitude], coord_system: 'wgs84' },
      display_position: pos.display_position,
      displayCoordSystem: mapSettings.display_coord_system,
    })
    if (!selectedPoint) return
    const bounds = new maplibregl.LngLatBounds()
    bounds.extend(selectedPoint.point.coordinates)
    map.fitBounds(bounds, { padding: 120, maxZoom: 15, duration: 300 })
    setFocusedAssetKey(positionKey(pos))
  }, [mapSettings.display_coord_system])

  const fitAllPositions = useCallback(() => {
    const map = mapRef.current
    if (!map || !positions.length) return
    const bounds = new maplibregl.LngLatBounds()
    uniquePositionsByKey(positions).forEach(pos => {
      const selectedPoint = selectDisplayPoint({
        position: pos.position ?? { type: 'Point', coordinates: [pos.longitude, pos.latitude], coord_system: 'wgs84' },
        display_position: pos.display_position,
        displayCoordSystem: mapSettings.display_coord_system,
      })
      if (selectedPoint) bounds.extend(selectedPoint.point.coordinates)
    })
    if (!bounds.isEmpty()) {
      map.fitBounds(bounds, { padding: 80, maxZoom: 12, duration: 300 })
      setFocusedAssetKey(null)
    }
  }, [mapSettings.display_coord_system, positions])

  const updateOrganizationFilter = (organizationId: string) => {
    const next = new URLSearchParams(searchParams)
    next.set('organization_id', organizationId)
    setSearchParams(next)
    hasFitBoundsRef.current = false
  }

  const clearOrganizationFilter = () => {
    const next = new URLSearchParams(searchParams)
    next.delete('organization_id')
    setSearchParams(next)
    hasFitBoundsRef.current = false
  }

  useEffect(() => {
    if (!requestedOrganizationId || requestedOrganizationIsVisible) return
    const next = new URLSearchParams(searchParams)
    next.delete('organization_id')
    setSearchParams(next, { replace: true })
    hasFitBoundsRef.current = false
  }, [requestedOrganizationId, requestedOrganizationIsVisible, searchParams, setSearchParams])

  useEffect(() => {
    const map = mapRef.current
    if (!mapReady || !map) return
    if (positions.length === 0) {
      markersRef.current.forEach(marker => marker.remove())
      markersRef.current.clear()
      return
    }
    if (fitFocusRef.current !== focusAssetId) {
      hasFitBoundsRef.current = false
      fitFocusRef.current = focusAssetId
    }

    const activeMarkerKeys = new Set(positions.map(pos => positionKey(pos)))
    markersRef.current.forEach((marker, key) => {
      if (!activeMarkerKeys.has(key)) {
        marker.remove()
        markersRef.current.delete(key)
      }
    })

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
      const boundsPositions = focusPositions.length > 0 ? uniquePositionsByKey(focusPositions) : uniquePositionsByKey(positions)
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
    if (pageOrganizationScope.outOfScope) {
      setDevices([])
      onPositions([])
      return
    }
    let cancelled = false
    async function loadInitialPositions() {
      try {
        const list = await getDevices({ organization_id: pageOrganizationScope.organizationId })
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
  }, [scopeLoading, hasBusinessScope, pageOrganizationScope.organizationId, pageOrganizationScope.outOfScope, mapSettings.display_coord_system, onPositions])

  const handleMessage = useRealtimePositions(onPositions)
  const wsEnabled = !scopeLoading && hasBusinessScope

  useWebSocket(handleMessage, {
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

  const positionByAssetOrDevice = new Map(positions.map(pos => [positionKey(pos), pos]))
  const assetRows = Array.from(devices.reduce((rows, device) => {
    const asset = device.bound_asset
    if (!asset?.id) return rows
    const position = positions.find(pos => pos.asset_id === asset.id || pos.device_id === device.id || pos.device_id === device.device_id)
    const existing = rows.get(asset.id)
    if (!existing || (!existing.position && position)) {
      rows.set(asset.id, { device, asset, position, key: asset.id })
    }
    return rows
  }, new Map<string, { device: Device; asset: NonNullable<Device['bound_asset']>; position?: DevicePosition; key: string }>()).values())
  const filteredAssetRows = assetRows.filter(row => {
    const keyword = assetKeyword.trim().toLowerCase()
    const matchesKeyword = !keyword || [
      row.asset?.name,
      row.asset?.code,
    ].some(value => value?.toLowerCase().includes(keyword))
    const status = row.position?.status || 'no_position'
    const matchesStatus = !assetStatusFilter || status === assetStatusFilter
    return matchesKeyword && matchesStatus
  })

  return (
    <div className="map-page">
      <div className="map-header">
        <h2>{t('nav.map')}</h2>
      </div>
      {!scopeLoading && !hasBusinessScope ? <NoScopeState /> : (
        <div className={`map-workspace map-dock-${mapDockPosition}`}>
          <aside className="map-side-panel" aria-label={t('map.asset_list')}>
            {visibleOrganizations.length ? (
              <DockableOrganizationTreePanel
                position={mapDockPosition}
                organizations={visibleOrganizations}
                activeScope={activeScope}
                selectedId={effectiveRequestedOrganizationId}
                onSelect={updateOrganizationFilter}
                onClear={clearOrganizationFilter}
              />
            ) : null}
            <section className="map-asset-list">
              <div className="map-asset-list-header">
                <strong>{t('map.asset_list')}</strong>
                <span>{t('map.asset_count', { count: filteredAssetRows.length })}</span>
              </div>
              <div className="map-asset-list-filters">
                <input
                  aria-label={t('map.search_assets')}
                  value={assetKeyword}
                  onChange={event => setAssetKeyword(event.target.value)}
                  placeholder={t('map.search_assets')}
                />
                <select
                  aria-label={t('map.status_filter')}
                  value={assetStatusFilter}
                  onChange={event => setAssetStatusFilter(event.target.value)}
                >
                  <option value="">{t('map.all_statuses')}</option>
                  <option value="online">{t('status.online')}</option>
                  <option value="offline">{t('status.offline')}</option>
                  <option value="alert">{t('status.alert')}</option>
                  <option value="no_position">{t('map.no_position')}</option>
                </select>
                <button className="btn-secondary" type="button" disabled={!focusedAssetKey && !focusAssetId} onClick={fitAllPositions}>{t('map.clear_focus')}</button>
              </div>
              {!filteredAssetRows.length ? <p className="empty-block">{t('map.no_assets')}</p> : (
                <div className="map-asset-list-items">
                  {filteredAssetRows.map(row => {
                    const position = row.position ? positionByAssetOrDevice.get(positionKey(row.position)) || row.position : null
                    const focused = focusedAssetKey === row.key
                    return (
                      <button
                        type="button"
                        className={`map-asset-list-row${focused ? ' selected' : ''}`}
                        key={row.key}
                        disabled={!position}
                        onClick={() => position && focusPosition(position)}
                      >
                        <strong>{row.asset?.name || row.asset?.code || '-'}</strong>
                        <span>{row.asset?.code || '-'}</span>
                        <em className={`badge badge-${position?.status || 'offline'}`}>{position ? position.status : t('map.no_position')}</em>
                      </button>
                    )
                  })}
                </div>
              )}
            </section>
          </aside>
          <div ref={mapContainer} className="map-container" />
        </div>
      )}
    </div>
  )
}
