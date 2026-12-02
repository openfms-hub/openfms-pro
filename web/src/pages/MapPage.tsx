import { useEffect, useRef, useState, useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import 'maplibre-gl/dist/maplibre-gl.css'
import { useWebSocket, useRealtimePositions } from '../hooks/useWebSocket'
import { useAuth } from '../hooks/useAuth'
import { getAssetMarkerRules, getAssetsPage, getDeviceLocation, getDevices, getMapSettings } from '../api/client'
import { DockableOrganizationTreePanel } from '../components/organization'
import { NoScopeState } from '../components/ScopeState'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import { createMapAdapter } from '../map/adapterFactory'
import { useMapRuntime } from '../hooks/useMapRuntime'
import { withBoundAsset } from '../utils/realtimePosition'
import { FALLBACK_RASTER_MAP_SETTINGS } from '../map/mapLibreAdapter'
import type { MapAdapter, MapMarkerHandle, MapPoint } from '../map/types'
import { assetHasOpenAlert, assetTypeCode, defaultMarkerRules, findAssetMarkerRule, markerLabel, resolveAssetMarkerState, toMarkerRuleInputs } from '../utils/assetMarkerRules'
import { geoPositionToPoint, getDrawCoordSystem, selectDisplayPoint } from '../utils/coordinates'
import type { AssetMarkerRuleInput, BoundAsset, Device, DevicePosition, MapSettings, TelemetryRecord, VehicleAsset } from '../types'

const FALLBACK_MAP_SETTINGS: MapSettings = FALLBACK_RASTER_MAP_SETTINGS

type MapAssetRow = {
  asset: VehicleAsset | BoundAsset
  devices: Device[]
  position?: DevicePosition
  key: string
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

function isNewerPosition(next: DevicePosition, current?: DevicePosition) {
  if (!current) return true
  return new Date(next.ts).getTime() >= new Date(current.ts).getTime()
}

function mapAssetStatus(row: MapAssetRow): DevicePosition['status'] | 'stale' | 'no_position' {
  const stateKey = resolveAssetMarkerState(row.asset, row.position)
  if (stateKey === 'alert_active') return 'alert'
  if (stateKey === 'offline') return 'offline'
  if (stateKey === 'stale') return 'stale'
  if (stateKey === 'online_moving' || stateKey === 'online_stopped') return 'online'
  return 'no_position'
}

function buildAssetMarkerVisual(pos: DevicePosition, asset: VehicleAsset | BoundAsset | undefined, rules: AssetMarkerRuleInput[]) {
  const assetType = assetTypeCode(asset)
  const stateKey = resolveAssetMarkerState(asset, pos)
  const rule = findAssetMarkerRule(rules, assetType, stateKey)
  return {
    assetType,
    stateKey,
    label: markerLabel(rule.icon_key, assetType),
    ruleLabel: rule.label,
    color: rule.color,
  }
}

function applyAssetMarkerVisual(element: HTMLElement, visual: ReturnType<typeof buildAssetMarkerVisual>, title: string) {
  element.className = 'asset-marker'
  element.dataset.assetType = visual.assetType
  element.dataset.status = visual.stateKey
  element.style.setProperty('--marker-color', visual.color)
  element.title = title
  let label = element.querySelector('.asset-marker-label')
  if (!label) {
    label = document.createElement('span')
    label.className = 'asset-marker-label'
    element.appendChild(label)
  }
  label.textContent = visual.label
}

function assetStateToPosition(asset: VehicleAsset): DevicePosition | null {
  const state = asset.current_state
  const point = state?.position
  if (!state || !point || point.type !== 'Point') return null
  const [longitude, latitude] = point.coordinates
  if (!Number.isFinite(longitude) || !Number.isFinite(latitude)) return null
  return {
    device_id: state.current_device_id || asset.current_device_id || asset.id,
    asset_id: asset.id,
    latitude,
    longitude,
    position: point,
    display_position: state.display_position,
    speed: state.speed ?? 0,
    heading: state.heading ?? 0,
    ts: state.last_telemetry_at || state.updated_at || asset.last_telemetry_at || asset.updated_at || new Date().toISOString(),
    status: assetHasOpenAlert(asset) ? 'alert' : state.online_status === 'offline' ? 'offline' : 'online',
    asset_name: asset.name || asset.code,
  }
}

function pointFromCoordinates(coordinates: [number, number] | number[]): MapPoint {
  return { lng: coordinates[0], lat: coordinates[1] }
}

export default function MapPage() {
  const { t } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const { scope, activeScope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const { user } = useAuth()
  // /map-settings only needs a signed-in user; /asset-marker-rules requires dictionary:read, so skip it and use defaults without it.
  const canReadMarkerRules = Boolean(user?.permissions?.includes('dictionary:read'))
  const { dockPosition } = useOrganizationTreeDockPreference()
  const mapContainer = useRef<HTMLDivElement>(null)
  const mapRef = useRef<MapAdapter | null>(null)
  const markersRef = useRef<Map<string, MapMarkerHandle>>(new Map())
  const [positions, setPositions] = useState<DevicePosition[]>([])
  const [devices, setDevices] = useState<Device[]>([])
  const [assets, setAssets] = useState<VehicleAsset[]>([])
  const [focusedAssetKey, setFocusedAssetKey] = useState<string | null>(null)
  const [assetKeyword, setAssetKeyword] = useState('')
  const [assetStatusFilter, setAssetStatusFilter] = useState('')
  const [mapSettings, setMapSettings] = useState<MapSettings>(FALLBACK_MAP_SETTINGS)
  const drawCoordSystem = getDrawCoordSystem()
  const { runtime: mapRuntime, displaySettings } = useMapRuntime(mapSettings)
  const [markerRules, setMarkerRules] = useState<AssetMarkerRuleInput[]>(defaultMarkerRules)
  const [mapReady, setMapReady] = useState(false)
  const hasFitBoundsRef = useRef(false)
  const fitFocusRef = useRef<string | null>(null)
  const focusAssetId = searchParams.get('asset_id')
  const requestedOrganizationId = searchParams.get('organization_id') || undefined
  const visibleOrganizations = organizationsWithinActiveScope(scope, activeScope)
  const requestedOrganizationIsVisible = scopeLoading || !requestedOrganizationId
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
    const relatedAsset = assets.find(asset => asset.id === pos.asset_id)
    const assetName = pos.asset_name || device?.bound_asset?.name || device?.bound_asset?.code || pos.asset_id || '-'
    const deviceName = pos.device_name || device?.name || device?.device_id || pos.device_id
    const openAlertCount = relatedAsset?.open_alert_count ?? 0
    const markerVisual = buildAssetMarkerVisual(pos, relatedAsset, markerRules)
    const assetLinks = pos.asset_id
      ? `<div class="map-popup-actions"><a href="/assets/${encodeURIComponent(pos.asset_id)}">${escapeHtml(t('map.asset_detail'))}</a><a href="/tracks?asset_id=${encodeURIComponent(pos.asset_id)}">${escapeHtml(t('map.view_track'))}</a><a href="/alerts?asset_id=${encodeURIComponent(pos.asset_id)}">${escapeHtml(t('nav.alerts'))}</a></div>`
      : ''
    const alertLine = openAlertCount > 0
      ? `<div><span>${escapeHtml(t('resource.open_alerts'))}</span><b class="map-popup-alert">${openAlertCount}</b></div>`
      : ''
    return [
      `<div class="map-popup">`,
      `<strong class="map-popup-title">${escapeHtml(t('map.asset_info'))}</strong>`,
      `<div><span>${escapeHtml(t('map.asset'))}</span><b>${escapeHtml(assetName)}</b></div>`,
      `<div><span>${escapeHtml(t('map.device'))}</span><b>${escapeHtml(deviceName)}</b></div>`,
      `<div><span>${escapeHtml(t('map.speed'))}</span><b>${pos.speed.toFixed(1)} km/h</b></div>`,
      `<div><span>${escapeHtml(t('map.status'))}</span><b>${escapeHtml(pos.status)}</b></div>`,
      `<div><span>${escapeHtml(t('map.marker_state'))}</span><b style="color:${escapeHtml(markerVisual.color)}">${escapeHtml(markerVisual.ruleLabel)}</b></div>`,
      alertLine,
      `<div><span>${escapeHtml(t('map.last_seen'))}</span><b>${escapeHtml(formatDate(pos.ts))}</b></div>`,
      assetLinks,
      `</div>`,
    ].join('')
  }, [assets, findDeviceForPosition, markerRules, t])

  const onPositions = useCallback((ps: DevicePosition[]) => {
    const positionsByAsset = ps.reduce((items, pos) => {
      const key = assetPositionKey(pos)
      if (key && isNewerPosition(pos, items.get(key))) items.set(key, pos)
      return items
    }, new Map<string, DevicePosition>())
    setPositions(Array.from(positionsByAsset.values()))
  }, [])

  const positionKey = (pos: DevicePosition) => pos.asset_id ?? pos.device_id
  const assetPositionKey = (pos: DevicePosition) => pos.asset_id || ''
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
      displayCoordSystem: drawCoordSystem,
    })
    if (!selectedPoint) return
    map.fitBounds([pointFromCoordinates(selectedPoint.point.coordinates)], { padding: 120, maxZoom: 15, duration: 300 })
    setFocusedAssetKey(positionKey(pos))
    markersRef.current.get(positionKey(pos))?.togglePopup()
  }, [drawCoordSystem])

  const fitAllPositions = useCallback(() => {
    const map = mapRef.current
    const visibleAssetIds = new Set([
      ...assets.map(asset => asset.id),
      ...devices.map(device => device.bound_asset?.id).filter((id): id is string => Boolean(id)),
    ])
    const visiblePositions = positions.filter(pos => pos.asset_id && visibleAssetIds.has(pos.asset_id))
    if (!map || !visiblePositions.length) return
    const boundsPoints = uniquePositionsByKey(visiblePositions).flatMap(pos => {
      const selectedPoint = selectDisplayPoint({
        position: pos.position ?? { type: 'Point', coordinates: [pos.longitude, pos.latitude], coord_system: 'wgs84' },
        display_position: pos.display_position,
        displayCoordSystem: drawCoordSystem,
      })
      return selectedPoint ? [pointFromCoordinates(selectedPoint.point.coordinates)] : []
    })
    if (boundsPoints.length) {
      map.fitBounds(boundsPoints, { padding: 80, maxZoom: 12, duration: 300 })
      setFocusedAssetKey(null)
    }
  }, [assets, devices, drawCoordSystem, positions])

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
    const visibleAssetIds = new Set([
      ...assets.map(asset => asset.id),
      ...devices.map(device => device.bound_asset?.id).filter((id): id is string => Boolean(id)),
    ])
    const visiblePositions = positions.filter(pos => pos.asset_id && visibleAssetIds.has(pos.asset_id))
    if (visiblePositions.length === 0) {
      markersRef.current.forEach(marker => marker.remove())
      markersRef.current.clear()
      return
    }
    if (fitFocusRef.current !== focusAssetId) {
      hasFitBoundsRef.current = false
      fitFocusRef.current = focusAssetId
    }

    const activeMarkerKeys = new Set(visiblePositions.map(pos => positionKey(pos)))
    markersRef.current.forEach((marker, key) => {
      if (!activeMarkerKeys.has(key)) {
        marker.remove()
        markersRef.current.delete(key)
      }
    })

    visiblePositions.forEach(pos => {
      const selectedPoint = selectDisplayPoint({
        position: pos.position ?? { type: 'Point', coordinates: [pos.longitude, pos.latitude], coord_system: 'wgs84' },
        display_position: pos.display_position,
        displayCoordSystem: drawCoordSystem,
      })
      if (!selectedPoint) return
      const [longitude, latitude] = selectedPoint.point.coordinates
      const markerKey = pos.asset_id ?? pos.device_id
      const existing = markersRef.current.get(markerKey)
      const relatedAsset = assets.find(asset => asset.id === pos.asset_id)
      const visual = buildAssetMarkerVisual(pos, relatedAsset, markerRules)
      const popupHtml = buildPopupHtml(pos)
      const markerTitle = `${markerKey} - ${pos.speed.toFixed(1)} km/h`
      if (existing) {
        const element = existing.getElement()
        existing.setPosition({ lng: longitude, lat: latitude })
        applyAssetMarkerVisual(element, visual, markerTitle)
        existing.setPopupHtml(popupHtml)
      } else {
        const el = document.createElement('div')
        el.dataset.markerKey = markerKey
        applyAssetMarkerVisual(el, visual, markerTitle)

        const marker = map.createMarker({
          id: markerKey,
          element: el,
          position: { lng: longitude, lat: latitude },
          popupHtml,
          title: markerTitle,
        })
        markersRef.current.set(markerKey, marker)
      }
    })

    if (!hasFitBoundsRef.current) {
      const focusPositions = focusAssetId ? visiblePositions.filter(pos => pos.asset_id === focusAssetId) : []
      const matchedFocus = focusPositions.length > 0
      const boundsPositions = focusPositions.length > 0 ? uniquePositionsByKey(focusPositions) : uniquePositionsByKey(visiblePositions)
      const boundsPoints = boundsPositions.flatMap(pos => {
        const selectedPoint = selectDisplayPoint({
          position: pos.position ?? { type: 'Point', coordinates: [pos.longitude, pos.latitude], coord_system: 'wgs84' },
          display_position: pos.display_position,
          displayCoordSystem: drawCoordSystem,
        })
        return selectedPoint ? [pointFromCoordinates(selectedPoint.point.coordinates)] : []
      })
      if (boundsPoints.length) {
        map.fitBounds(boundsPoints, { padding: 80, maxZoom: 12, duration: 0 })
        hasFitBoundsRef.current = !focusAssetId || matchedFocus
      }
    }
  }, [assets, buildPopupHtml, devices, focusAssetId, mapReady, drawCoordSystem, markerRules, positions])

  useEffect(() => {
    let cancelled = false
    getMapSettings()
      .then((settings) => {
        if (!cancelled) setMapSettings(settings)
      })
      .catch(() => {
        if (!cancelled) setMapSettings(FALLBACK_MAP_SETTINGS)
      })
    return () => { cancelled = true }
  }, [])

  useEffect(() => {
    if (!canReadMarkerRules) {
      setMarkerRules(defaultMarkerRules)
      return
    }
    let cancelled = false
    getAssetMarkerRules()
      .then((rules) => {
        if (!cancelled) setMarkerRules(toMarkerRuleInputs(rules))
      })
      .catch(() => {
        if (!cancelled) setMarkerRules(defaultMarkerRules)
      })
    return () => { cancelled = true }
  }, [canReadMarkerRules])

  useEffect(() => {
    if (scopeLoading) return
    if (!hasBusinessScope) {
      setDevices([])
      setAssets([])
      onPositions([])
      return
    }
    if (pageOrganizationScope.outOfScope) {
      setDevices([])
      setAssets([])
      onPositions([])
      return
    }
    let cancelled = false
    async function loadInitialPositions() {
      try {
        const [assetPage, list] = await Promise.all([
          getAssetsPage({
            page: 1,
            page_size: 200,
            organization_id: pageOrganizationScope.organizationId,
            sort: 'last_seen_at:desc',
          }),
          getDevices({ organization_id: pageOrganizationScope.organizationId }),
        ])
        if (cancelled) return
        const validDevices = Array.isArray(list) ? list : []
        setDevices(validDevices)
        setAssets(assetPage.items)

        const visibleAssetIds = new Set([
          ...assetPage.items.map(asset => asset.id),
          ...validDevices.map(device => device.bound_asset?.id).filter((id): id is string => Boolean(id)),
        ])

        const loaded: Array<DevicePosition | null> = await Promise.all(
          validDevices.map(async device => {
            // The list reports latest_telemetry_at=null for devices that never reported; /location would 404.
            if (device.latest_telemetry_at === null && !device.latest_telemetry) return null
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
                displayCoordSystem: drawCoordSystem,
              })
              if (!selectedPoint) return null
              const status: DevicePosition['status'] = device.status === 'offline' ? 'offline' : 'online'
              const [longitude, latitude] = selectedPoint.point.coordinates
              const assetId = loc.asset_id || device.bound_asset?.id
              if (!assetId || !visibleAssetIds.has(assetId)) return null
              return {
                device_id: loc.device_id,
                asset_id: assetId,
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
          const assetStatePositions = assetPage.items.map(assetStateToPosition).filter((pos): pos is DevicePosition => pos !== null)
          const positionsByAsset = [...assetStatePositions, ...loaded.filter((pos): pos is DevicePosition => pos !== null)].reduce((items, pos) => {
            const key = assetPositionKey(pos)
            if (key && isNewerPosition(pos, items.get(key))) items.set(key, pos)
            return items
          }, new Map<string, DevicePosition>())
          onPositions(Array.from(positionsByAsset.values()))
        }
      } catch {
        if (!cancelled) {
          setDevices([])
          setAssets([])
        }
      }
    }
    loadInitialPositions()
    return () => { cancelled = true }
  }, [scopeLoading, hasBusinessScope, pageOrganizationScope.organizationId, pageOrganizationScope.outOfScope, drawCoordSystem, onPositions])

  // WebSocket telemetry carries only the protocol device id, no asset_id. Resolve the bound asset
  // from the loaded devices (read through a ref so the socket is not recreated on every device load),
  // and merge pushes into the REST-loaded positions instead of replacing them.
  const devicesRef = useRef<Device[]>([])
  devicesRef.current = devices
  const onRealtimePositions = useCallback((ps: DevicePosition[]) => {
    setPositions(current => {
      const byAsset = new Map<string, DevicePosition>()
      current.forEach(pos => { if (pos.asset_id) byAsset.set(pos.asset_id, pos) })
      ps.forEach(pos => {
        if (pos.asset_id && isNewerPosition(pos, byAsset.get(pos.asset_id))) byAsset.set(pos.asset_id, pos)
      })
      return Array.from(byAsset.values())
    })
  }, [])
  const realtimeHandler = useRealtimePositions(onRealtimePositions)
  const handleMessage = useCallback((msg: Parameters<typeof realtimeHandler>[0]) => {
    if (msg.type === 'location' && msg.data && typeof msg.data === 'object') {
      realtimeHandler({ ...msg, data: withBoundAsset(msg.data, devicesRef.current) })
      return
    }
    realtimeHandler(msg)
  }, [realtimeHandler])
  const wsEnabled = !scopeLoading && hasBusinessScope

  useWebSocket(handleMessage, {
    enabled: wsEnabled,
    subscribeAll: wsEnabled,
    subscriptions: wsEnabled ? devices.map(device => device.imei || device.device_id).filter(Boolean) : [],
  })

  useEffect(() => {
    if (!mapRuntime || !mapContainer.current || mapRef.current) return
    const map = createMapAdapter({
      container: mapContainer.current,
      settings: mapRuntime.settings,
      center: { lng: 116.4074, lat: 39.9042 },
      zoom: 11,
    })
    map.addNavigationControl('top-right')
    map.onLoad(() => setMapReady(true))
    mapRef.current = map
    return () => { map.destroy(); mapRef.current = null; setMapReady(false) }
  }, [mapRuntime])

  const positionByAsset = new Map(positions.filter(pos => pos.asset_id).map(pos => [pos.asset_id as string, pos]))
  const assetRows = Array.from([
    ...assets.reduce((rows, asset) => {
      rows.set(asset.id, { asset, devices: [], position: positionByAsset.get(asset.id), key: asset.id })
      return rows
    }, new Map<string, MapAssetRow>()),
    ...devices.reduce((rows, device) => {
      const asset = device.bound_asset
      if (!asset?.id) return rows
      const current = rows.get(asset.id)
      const mergedAsset = current?.asset || asset
      const position = positionByAsset.get(asset.id) || current?.position
      rows.set(asset.id, {
        asset: mergedAsset,
        devices: [...(current?.devices || []), device],
        position,
        key: asset.id,
      })
      return rows
    }, new Map<string, MapAssetRow>()),
  ].reduce((rows, [, row]) => {
    const current = rows.get(row.key)
    if (!current) {
      rows.set(row.key, row)
      return rows
    }
    rows.set(row.key, {
      ...current,
      asset: current.asset || row.asset,
      devices: [...current.devices, ...row.devices],
      position: current.position || row.position,
    })
    return rows
  }, new Map<string, MapAssetRow>()).values())
  const filteredAssetRows = assetRows.filter(row => {
    const keyword = assetKeyword.trim().toLowerCase()
    const matchesKeyword = !keyword || [
      row.asset?.name,
      row.asset?.code,
      'plate_no' in row.asset ? row.asset.plate_no : undefined,
      ...row.devices.map(device => device.name),
      ...row.devices.map(device => device.device_id),
    ].some(value => value?.toLowerCase().includes(keyword))
    const status = mapAssetStatus(row)
    const matchesStatus = !assetStatusFilter || status === assetStatusFilter
    return matchesKeyword && matchesStatus
  })

  return (
    <div className="map-page">
      <div className="map-header">
        <h2>{t('nav.map')}</h2>
      </div>
      {displaySettings.runtime_warning || (displaySettings.render_mode && displaySettings.render_mode !== 'native') ? (
        <div className="warning-banner">
          {displaySettings.runtime_warning ? t(displaySettings.runtime_warning) : t('map.adapter_status')}: {displaySettings.provider} / {displaySettings.render_mode}
        </div>
      ) : null}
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
                  <option value="stale">{t('dashboard.stale')}</option>
                  <option value="no_position">{t('map.no_position')}</option>
                </select>
                <button className="btn-secondary" type="button" disabled={!focusedAssetKey && !focusAssetId} onClick={fitAllPositions}>{t('map.clear_focus')}</button>
              </div>
              {!filteredAssetRows.length ? <p className="empty-block">{t('map.no_assets')}</p> : (
                <div className="map-asset-list-items">
                  {filteredAssetRows.map(row => {
                    const position = row.position || null
                    const focused = focusedAssetKey === row.key
                    const status = mapAssetStatus(row)
                    const assetTitle = row.asset?.name || row.asset?.code || row.key
                    const assetCode = row.asset?.code || row.key
                    const lastSeen = position?.ts || ('last_telemetry_at' in row.asset ? row.asset.last_telemetry_at : undefined)
                    return (
                      <button
                        type="button"
                        className={`map-asset-list-row${focused ? ' selected' : ''}`}
                        key={row.key}
                        disabled={!position}
                        onClick={() => position && focusPosition(position)}
                      >
                        <strong>{assetTitle}</strong>
                        <span>{assetCode}</span>
                        <span className="map-asset-list-meta">{t('map.last_seen')}: {formatDate(lastSeen)}</span>
                        <em className={`badge badge-${status === 'no_position' ? 'offline' : status}`} style={position ? { color: buildAssetMarkerVisual(position, row.asset, markerRules).color } : undefined}>
                          {status === 'no_position' ? t('map.no_position') : status === 'stale' ? t('dashboard.stale') : t(`status.${status}`)}
                        </em>
                      </button>
                    )
                  })}
                </div>
              )}
            </section>
          </aside>
          <div className="map-canvas-wrap">
            <div ref={mapContainer} className="map-container" />
            <div className="map-marker-legend" aria-label={t('map.marker_legend')}>
              <strong>{t('map.marker_legend')}</strong>
              {markerRules.filter(rule => rule.enabled).map(rule => (
                <span key={`${rule.asset_type}-${rule.state_key}`}><i style={{ backgroundColor: rule.color }} />{rule.label}</span>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
