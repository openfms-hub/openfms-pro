import { useEffect, useRef, useState, useCallback } from 'react'
import { useTranslation } from 'react-i18next'
import maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import { useWebSocket, useRealtimePositions } from '../hooks/useWebSocket'
import { getDeviceLocation, getDevices } from '../api/client'
import { NoScopeState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { Device, DevicePosition, TelemetryRecord } from '../types'

const STATUS_COLORS: Record<string, string> = {
  online: '#22c55e',
  offline: '#6b7280',
  alert: '#ef4444',
}

export default function MapPage() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const mapContainer = useRef<HTMLDivElement>(null)
  const mapRef = useRef<maplibregl.Map | null>(null)
  const markersRef = useRef<Map<string, maplibregl.Marker>>(new Map())
  const [positions, setPositions] = useState<DevicePosition[]>([])
  const [devices, setDevices] = useState<Device[]>([])
  const popupRef = useRef<maplibregl.Popup | null>(null)
  const [mapReady, setMapReady] = useState(false)
  const hasFitBoundsRef = useRef(false)

  const onPositions = useCallback((ps: DevicePosition[]) => {
    setPositions(ps)
  }, [])

  useEffect(() => {
    const map = mapRef.current
    if (!mapReady || !map || positions.length === 0) return

    positions.forEach(pos => {
      const markerKey = pos.asset_id ?? pos.device_id
      const existing = markersRef.current.get(markerKey)
      const color = STATUS_COLORS[pos.status] || STATUS_COLORS.online
      if (existing) {
        existing.setLngLat([pos.longitude, pos.latitude])
        existing.getElement().style.backgroundColor = color
        existing.getElement().title = `${markerKey} - ${pos.speed.toFixed(1)} km/h`
      } else {
        const el = document.createElement('div')
        el.className = 'vehicle-marker'
        el.style.backgroundColor = color
        el.style.width = '16px'
        el.style.height = '16px'
        el.style.borderRadius = '50%'
        el.style.border = '3px solid white'
        el.style.boxShadow = '0 2px 6px rgba(0,0,0,0.3)'
        el.style.cursor = 'pointer'
        el.title = `${markerKey} - ${pos.speed.toFixed(1)} km/h`

        el.addEventListener('click', () => {
          popupRef.current?.remove()
          popupRef.current = new maplibregl.Popup({ offset: 25 })
            .setLngLat([pos.longitude, pos.latitude])
            .setHTML(`<strong>${markerKey}</strong><br/>Speed: ${pos.speed.toFixed(1)} km/h<br/>Status: ${pos.status}`)
            .addTo(map)
        })

        const marker = new maplibregl.Marker({ element: el })
          .setLngLat([pos.longitude, pos.latitude])
          .addTo(map)
        markersRef.current.set(markerKey, marker)
      }
    })

    if (!hasFitBoundsRef.current) {
      const bounds = new maplibregl.LngLatBounds()
      positions.forEach(pos => bounds.extend([pos.longitude, pos.latitude]))
      if (!bounds.isEmpty()) {
        map.fitBounds(bounds, { padding: 80, maxZoom: 12, duration: 0 })
        hasFitBoundsRef.current = true
      }
    }
  }, [mapReady, positions])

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
              const status: DevicePosition['status'] = device.status === 'offline' ? 'offline' : 'online'
              return {
                device_id: loc.device_id,
                asset_id: loc.asset_id,
                latitude: loc.latitude,
                longitude: loc.longitude,
                speed: loc.speed,
                heading: loc.heading,
                ts: loc.ts,
                status,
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
  }, [scopeLoading, hasBusinessScope, onPositions])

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
      style: {
        version: 8,
        name: 'OpenStreetMap',
        sources: {
          'osm-tiles': {
            type: 'raster',
            tiles: ['https://tile.openstreetmap.org/{z}/{x}/{y}.png'],
            tileSize: 256,
            attribution: '© OpenStreetMap contributors',
          },
        },
        layers: [
          {
            id: 'osm-tiles',
            type: 'raster',
            source: 'osm-tiles',
            minzoom: 0,
            maxzoom: 19,
          },
        ],
      },
      center: [116.4074, 39.9042],
      zoom: 11,
    })
    map.addControl(new maplibregl.NavigationControl(), 'top-right')
    map.on('load', () => setMapReady(true))
    mapRef.current = map
    return () => { map.remove(); mapRef.current = null; setMapReady(false) }
  }, [])

  return (
    <div className="map-page">
      <div className="map-header">
        <h2>{t('nav.map')}</h2>
        <div className="map-status">
          <span className={`ws-indicator ${connected ? 'connected' : 'disconnected'}`} />
          {connected ? t('status.online') : t('common.loading')}
          <span className="position-count">{positions.length} devices</span>
        </div>
      </div>
      {!scopeLoading && !hasBusinessScope ? <NoScopeState /> : <div ref={mapContainer} className="map-container" />}
    </div>
  )
}
