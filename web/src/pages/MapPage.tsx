import { useEffect, useRef, useState, useCallback } from 'react'
import { useTranslation } from 'react-i18next'
import maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import { useWebSocket, useRealtimePositions } from '../hooks/useWebSocket'
import type { DevicePosition } from '../types'

const STATUS_COLORS: Record<string, string> = {
  online: '#22c55e',
  offline: '#6b7280',
  alert: '#ef4444',
}

export default function MapPage() {
  const { t } = useTranslation()
  const mapContainer = useRef<HTMLDivElement>(null)
  const mapRef = useRef<maplibregl.Map | null>(null)
  const markersRef = useRef<Map<string, maplibregl.Marker>>(new Map())
  const [positions, setPositions] = useState<DevicePosition[]>([])
  const popupRef = useRef<maplibregl.Popup | null>(null)

  const onPositions = useCallback((ps: DevicePosition[]) => {
    setPositions(ps)
    ps.forEach(pos => {
      const existing = markersRef.current.get(pos.device_id)
      const color = STATUS_COLORS[pos.status] || STATUS_COLORS.online
      const el = document.createElement('div')
      el.className = 'vehicle-marker'
      el.style.backgroundColor = color
      el.style.width = '16px'
      el.style.height = '16px'
      el.style.borderRadius = '50%'
      el.style.border = '3px solid white'
      el.style.boxShadow = '0 2px 6px rgba(0,0,0,0.3)'
      el.style.cursor = 'pointer'
      el.title = `${pos.device_id} — ${pos.speed.toFixed(1)} km/h`

      el.addEventListener('click', () => {
        popupRef.current?.remove()
        popupRef.current = new maplibregl.Popup({ offset: 25 })
          .setLngLat([pos.longitude, pos.latitude])
          .setHTML(`<strong>${pos.device_id}</strong><br/>Speed: ${pos.speed.toFixed(1)} km/h<br/>Status: ${pos.status}`)
          .addTo(mapRef.current!)
      })

      if (existing) {
        existing.setLngLat([pos.longitude, pos.latitude])
        existing.getElement().style.backgroundColor = color
      } else if (mapRef.current) {
        const marker = new maplibregl.Marker({ element: el })
          .setLngLat([pos.longitude, pos.latitude])
          .addTo(mapRef.current)
        markersRef.current.set(pos.device_id, marker)
      }
    })
  }, [])

  const handleMessage = useRealtimePositions(onPositions)

  const { connected } = useWebSocket(handleMessage)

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
    mapRef.current = map
    return () => { map.remove(); mapRef.current = null }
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
      <div ref={mapContainer} className="map-container" />
    </div>
  )
}