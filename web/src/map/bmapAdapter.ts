import { gcj02ToBd09, outOfChina, wgs84ToBd09 } from '../utils/coordTransform'
import type { BMapInfoWindow, BMapMap, BMapNamespace, BMapPathOverlay, BMapPoint } from './bmapTypes'
import type { MapAdapter, MapAdapterCapabilities, MapAdapterOptions, MapBoundsOptions, MapControlPosition, MapMarkerHandle, MapMarkerInput, MapPoint, MapPolygonInput, MapPolylineInput } from './types'

export const BMAP_ADAPTER_KIND = 'bmapgl'

// BMapGL defaults to BD-09 geographic coordinates (BD-09LL), not BD-09MC metres.
export function toBmapLngLat(point: MapPoint): [number, number] {
  if (point.coordSystem === 'bd09') return [point.lng, point.lat]
  if (point.coordSystem === 'gcj02') return gcj02ToBd09(point.lng, point.lat)
  return outOfChina(point.lng, point.lat) ? [point.lng, point.lat] : wgs84ToBd09(point.lng, point.lat)
}

function defaultMarkerElement(): HTMLElement {
  const element = document.createElement('div')
  element.style.cssText = 'width:14px;height:14px;border-radius:50%;background:#2563eb;border:2px solid #fff;box-shadow:0 0 2px rgba(0,0,0,.5)'
  return element
}

export class BmapAdapter implements MapAdapter {
  private readonly map: BMapMap
  private readonly lines = new Map<string, BMapPathOverlay>()
  private readonly polygons = new Map<string, BMapPathOverlay>()
  private readonly markers = new Set<MapMarkerHandle>()
  private readonly loadListeners = new Set<() => void>()
  private loaded = false
  private destroyed = false
  // BMapGL 同一时间只显示一个 InfoWindow；记录当前打开弹窗所属标记的复位函数。
  private activePopupReset: (() => void) | null = null

  constructor(options: MapAdapterOptions, private readonly sdk: BMapNamespace) {
    this.map = new sdk.Map(options.container)
    this.map.addEventListener('tilesloaded', this.onTilesLoaded)
    this.map.centerAndZoom(this.point(options.center), options.zoom)
    this.map.enableScrollWheelZoom()
  }

  private readonly onTilesLoaded = () => {
    if (this.destroyed || this.loaded) return
    this.loaded = true
    this.loadListeners.forEach(listener => listener())
    this.loadListeners.clear()
    this.map.removeEventListener('tilesloaded', this.onTilesLoaded)
  }

  private point(point: MapPoint): BMapPoint {
    return new this.sdk.Point(...toBmapLngLat(point))
  }

  getCapabilities(): MapAdapterCapabilities {
    return { adapterKind: BMAP_ADAPTER_KIND, renderMode: 'native', supportsMarkers: true, supportsPopups: true, supportsPolylines: true, supportsPolygons: true, supportsFitBounds: true, supportsNavigationControl: true, coordinateCorrectionHint: 'bd09' }
  }

  onLoad(callback: () => void) {
    if (this.loaded) callback()
    else if (!this.destroyed) this.loadListeners.add(callback)
  }

  addNavigationControl(position: MapControlPosition = 'top-right') {
    if (this.destroyed) return
    const anchors = {
      'top-left': this.sdk.BMAP_ANCHOR_TOP_LEFT,
      'top-right': this.sdk.BMAP_ANCHOR_TOP_RIGHT,
      'bottom-left': this.sdk.BMAP_ANCHOR_BOTTOM_LEFT,
      'bottom-right': this.sdk.BMAP_ANCHOR_BOTTOM_RIGHT,
    }
    this.map.addControl(new this.sdk.ZoomControl({ anchor: anchors[position], offset: new this.sdk.Size(10, 10) }))
  }

  fitBounds(points: MapPoint[], options: MapBoundsOptions = {}) {
    if (this.destroyed || !points.length) return
    const coords = points.map(point => this.point(point))
    if (coords.length === 1) {
      this.map.centerAndZoom(coords[0], options.maxZoom ?? 15)
      return
    }
    const pad = options.padding ?? 0
    // setViewport uses [top, right, bottom, left] pixel margins.
    this.map.setViewport(coords, { margins: [pad, pad, pad, pad], delay: options.duration === 0 ? 0 : undefined })
    if (options.maxZoom !== undefined && this.map.getZoom() > options.maxZoom) this.map.setZoom(options.maxZoom)
  }

  createMarker(input: MapMarkerInput): MapMarkerHandle {
    const element = input.element ?? defaultMarkerElement()
    if (input.title) element.title = input.title
    let point = this.point(input.position)
    // A CustomOverlay keeps the original DOM element alive: MapPage mutates it in place.
    // BMapGL.Label only accepts HTML strings and would discard those live mutations.
    const map = this.map
    const overlay = new (class extends this.sdk.Overlay {
      initialize() {
        element.style.position = 'absolute'
        map.getPanes().markerPane.appendChild(element)
        return element
      }
      draw() {
        const pixel = map.pointToOverlayPixel(point)
        element.style.left = `${pixel.x - element.offsetWidth / 2}px`
        element.style.top = `${pixel.y - element.offsetHeight / 2}px`
      }
    })()
    const marker = overlay as typeof overlay & { draw(): void }
    let popup: BMapInfoWindow | null = null
    let open = false
    let removed = false
    // 只复位本标记的 open 状态，不触碰 InfoWindow 本身。
    const resetOpen = () => {
      open = false
    }
    // 用户点 InfoWindow 自带的 × 时只有百度内部关闭，这里同步 open 状态。
    const onPopupClose = () => {
      resetOpen()
      if (this.activePopupReset === resetOpen) this.activePopupReset = null
    }
    const setPopupHtml = (html: string) => {
      if (popup) {
        popup.setContent(html)
        return
      }
      const created = new this.sdk.InfoWindow(html)
      created.addEventListener('close', onPopupClose)
      popup = created
    }
    if (input.popupHtml) setPopupHtml(input.popupHtml)
    const handle: MapMarkerHandle = {
      remove: () => {
        if (removed) return
        removed = true
        element.removeEventListener('click', click)
        if (popup) popup.removeEventListener('close', onPopupClose)
        if (open) this.map.closeInfoWindow()
        resetOpen()
        if (this.activePopupReset === resetOpen) this.activePopupReset = null
        if (!this.destroyed) this.map.removeOverlay(marker)
        this.markers.delete(handle)
      },
      setPosition: next => {
        if (removed || this.destroyed) return
        point = this.point(next)
        marker.draw()
        if (open && popup) this.map.openInfoWindow(popup, point)
      },
      setPopupHtml,
      togglePopup: () => {
        if (removed || this.destroyed || !popup) return
        if (open) {
          this.map.closeInfoWindow()
          resetOpen()
          if (this.activePopupReset === resetOpen) this.activePopupReset = null
          return
        }
        // 另一个标记的弹窗会被替换掉，先复位它的 open 状态，不依赖 close 事件是否触发。
        this.activePopupReset?.()
        this.map.openInfoWindow(popup, point)
        open = true
        this.activePopupReset = resetOpen
      },
      getElement: () => element,
    }
    const click = () => handle.togglePopup()
    element.addEventListener('click', click)
    this.map.addOverlay(marker)
    this.markers.add(handle)
    return handle
  }

  setPolyline(input: MapPolylineInput) {
    if (this.destroyed) return
    const path = input.points.map(point => this.point(point))
    const existing = this.lines.get(input.id)
    if (existing) { existing.setPath(path); return }
    const line = new this.sdk.Polyline(path, { strokeColor: input.color || '#2563eb', strokeWeight: input.width ?? 4, strokeOpacity: input.opacity ?? 0.85 })
    this.lines.set(input.id, line)
    this.map.addOverlay(line)
  }

  removePolyline(id: string) {
    const line = this.lines.get(id)
    if (line) { this.lines.delete(id); if (!this.destroyed) this.map.removeOverlay(line) }
  }

  setPolygon(input: MapPolygonInput) {
    if (this.destroyed) return
    const path = input.points.map(point => this.point(point))
    const existing = this.polygons.get(input.id)
    if (existing) { existing.setPath(path); return }
    const polygon = new this.sdk.Polygon(path, { strokeColor: input.color || '#2563eb', strokeWeight: 2, fillColor: input.fillColor || input.color || '#2563eb', fillOpacity: input.opacity ?? 0.18 })
    this.polygons.set(input.id, polygon)
    this.map.addOverlay(polygon)
  }

  removePolygon(id: string) {
    const polygon = this.polygons.get(id)
    if (polygon) { this.polygons.delete(id); if (!this.destroyed) this.map.removeOverlay(polygon) }
  }

  resize() { if (!this.destroyed) this.map.checkResize() }

  destroy() {
    if (this.destroyed) return
    this.map.removeEventListener('tilesloaded', this.onTilesLoaded)
    this.markers.forEach(marker => marker.remove())
    this.lines.forEach(line => this.map.removeOverlay(line))
    this.polygons.forEach(polygon => this.map.removeOverlay(polygon))
    this.lines.clear()
    this.polygons.clear()
    this.loadListeners.clear()
    this.activePopupReset = null
    this.destroyed = true
    this.map.destroy()
  }
}

export function createBmapAdapter(options: MapAdapterOptions, sdk: BMapNamespace): BmapAdapter {
  return new BmapAdapter(options, sdk)
}
