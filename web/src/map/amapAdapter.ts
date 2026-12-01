import { bd09ToGcj02, wgs84ToGcj02 } from '../utils/coordTransform'
import type { LngLat } from '../utils/coordTransform'
import type {
  AMapInfoWindowInstance,
  AMapMapInstance,
  AMapNamespace,
  AMapPathOverlayInstance,
} from './amapTypes'
import type {
  MapAdapter,
  MapAdapterCapabilities,
  MapAdapterOptions,
  MapBoundsOptions,
  MapControlPosition,
  MapMarkerHandle,
  MapMarkerInput,
  MapPoint,
  MapPolygonInput,
  MapPolylineInput,
} from './types'

export const AMAP_ADAPTER_KIND = 'amap_js'

const TOOLBAR_POSITION: Record<MapControlPosition, string> = {
  'top-left': 'LT',
  'top-right': 'RT',
  'bottom-left': 'LB',
  'bottom-right': 'RB',
}

// Pages hand the adapter WGS84 points. AMap draws in GCJ-02, so every point is
// converted here and nowhere else. A point that says it is already GCJ-02 or BD-09 is
// respected; anything else is treated as WGS84.
export function toAmapLngLat(point: MapPoint): LngLat {
  switch (point.coordSystem) {
    case 'gcj02':
      return [point.lng, point.lat]
    case 'bd09':
      return bd09ToGcj02(point.lng, point.lat)
    default:
      return wgs84ToGcj02(point.lng, point.lat)
  }
}

function defaultMarkerElement(): HTMLElement {
  const element = document.createElement('div')
  element.style.cssText = 'width:14px;height:14px;border-radius:50%;background:#2563eb;border:2px solid #fff;box-shadow:0 0 2px rgba(0,0,0,.5)'
  return element
}

export class AmapAdapter implements MapAdapter {
  private readonly map: AMapMapInstance
  private readonly amap: AMapNamespace
  private readonly polylines = new Map<string, AMapPathOverlayInstance>()
  private readonly polygons = new Map<string, AMapPathOverlayInstance>()
  private loaded = false
  private destroyed = false

  constructor(options: MapAdapterOptions, amap: AMapNamespace) {
    this.amap = amap
    this.map = new amap.Map(options.container, {
      zoom: options.zoom,
      center: toAmapLngLat(options.center),
      viewMode: '2D',
      resizeEnable: true,
    })
    this.map.on('complete', () => { this.loaded = true })
  }

  getCapabilities(): MapAdapterCapabilities {
    return {
      adapterKind: AMAP_ADAPTER_KIND,
      renderMode: 'native',
      supportsMarkers: true,
      supportsPopups: true,
      supportsPolylines: true,
      supportsPolygons: true,
      supportsFitBounds: true,
      supportsNavigationControl: true,
      coordinateCorrectionHint: 'gcj02',
    }
  }

  onLoad(callback: () => void) {
    if (this.loaded) {
      callback()
      return
    }
    this.map.on('complete', callback)
  }

  addNavigationControl(position: MapControlPosition = 'top-right') {
    // ToolBar is a plugin: it only exists on the namespace after plugin() calls back.
    this.amap.plugin('AMap.ToolBar', () => {
      if (this.destroyed) return
      this.map.addControl(new this.amap.ToolBar({ position: TOOLBAR_POSITION[position] }))
    })
  }

  fitBounds(points: MapPoint[], options: MapBoundsOptions = {}) {
    if (this.destroyed || !points.length) return
    const coords = points.map(toAmapLngLat)
    const lngs = coords.map(c => c[0])
    const lats = coords.map(c => c[1])
    const minLng = Math.min(...lngs)
    const maxLng = Math.max(...lngs)
    const minLat = Math.min(...lats)
    const maxLat = Math.max(...lats)
    const maxZoom = options.maxZoom
    // The zoom clamp below reads getZoom(), which is only current after an instant move.
    const immediately = options.duration === 0 || maxZoom !== undefined

    // A single point has no extent for setBounds to fit; centre on it instead.
    if (maxLng - minLng < 1e-9 && maxLat - minLat < 1e-9) {
      this.map.setZoomAndCenter(maxZoom ?? 15, [minLng, minLat], immediately)
      return
    }
    const pad = options.padding ?? 0
    this.map.setBounds(new this.amap.Bounds([minLng, minLat], [maxLng, maxLat]), immediately, [pad, pad, pad, pad])
    if (maxZoom !== undefined && this.map.getZoom() > maxZoom) {
      this.map.setZoom(maxZoom, immediately)
    }
  }

  createMarker(input: MapMarkerInput): MapMarkerHandle {
    const element = input.element ?? defaultMarkerElement()
    if (input.title) element.title = input.title
    let position = toAmapLngLat(input.position)
    const marker = new this.amap.Marker({ position, content: element, anchor: 'center' })

    let popup: AMapInfoWindowInstance | null = null
    let popupOpen = false
    const setPopupHtml = (html: string) => {
      if (popup) {
        popup.setContent(html)
        return
      }
      popup = new this.amap.InfoWindow({ content: html, offset: new this.amap.Pixel(0, -25) })
      popup.on('close', () => { popupOpen = false })
    }
    if (input.popupHtml) setPopupHtml(input.popupHtml)

    const handle: MapMarkerHandle = {
      remove: () => {
        if (this.destroyed) return
        popup?.close()
        popupOpen = false
        this.map.remove(marker)
      },
      setPosition: point => {
        position = toAmapLngLat(point)
        marker.setPosition(position)
        if (popupOpen) popup?.setPosition(position)
      },
      setPopupHtml,
      togglePopup: () => {
        if (!popup) return
        if (popupOpen) {
          popup.close()
          // Reset here instead of waiting for the SDK's close event, which is unverified.
          popupOpen = false
          return
        }
        popup.open(this.map, position)
        popupOpen = true
      },
      getElement: () => element,
    }
    marker.on('click', () => handle.togglePopup())
    this.map.add(marker)
    return handle
  }

  setPolyline(input: MapPolylineInput) {
    if (this.destroyed) return
    const path = input.points.map(toAmapLngLat)
    const style = {
      strokeColor: input.color || '#2563eb',
      strokeWeight: input.width ?? 4,
      strokeOpacity: input.opacity ?? 0.85,
    }
    const existing = this.polylines.get(input.id)
    if (existing) {
      existing.setPath(path)
      existing.setOptions(style)
      return
    }
    const polyline = new this.amap.Polyline({ path, ...style })
    this.polylines.set(input.id, polyline)
    this.map.add(polyline)
  }

  removePolyline(id: string) {
    const polyline = this.polylines.get(id)
    if (!polyline) return
    this.polylines.delete(id)
    if (!this.destroyed) this.map.remove(polyline)
  }

  setPolygon(input: MapPolygonInput) {
    if (this.destroyed) return
    const path = input.points.map(toAmapLngLat)
    const style = {
      strokeColor: input.color || '#2563eb',
      strokeWeight: 2,
      fillColor: input.fillColor || input.color || '#2563eb',
      fillOpacity: input.opacity ?? 0.18,
    }
    const existing = this.polygons.get(input.id)
    if (existing) {
      existing.setPath(path)
      existing.setOptions(style)
      return
    }
    const polygon = new this.amap.Polygon({ path, ...style })
    this.polygons.set(input.id, polygon)
    this.map.add(polygon)
  }

  removePolygon(id: string) {
    const polygon = this.polygons.get(id)
    if (!polygon) return
    this.polygons.delete(id)
    if (!this.destroyed) this.map.remove(polygon)
  }

  resize() {
    if (!this.destroyed) this.map.resize()
  }

  destroy() {
    if (this.destroyed) return
    this.destroyed = true
    this.polylines.clear()
    this.polygons.clear()
    this.map.destroy()
  }
}

export function createAmapAdapter(options: MapAdapterOptions, amap: AMapNamespace): AmapAdapter {
  return new AmapAdapter(options, amap)
}
