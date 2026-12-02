import type { GoogleInfoWindow, GoogleLatLng, GoogleListener, GoogleMap, GoogleNamespace, GooglePathOverlay } from './googleTypes'
import type { MapAdapter, MapAdapterCapabilities, MapAdapterOptions, MapBoundsOptions, MapControlPosition, MapMarkerHandle, MapMarkerInput, MapPoint, MapPolygonInput, MapPolylineInput } from './types'

export const GOOGLE_ADAPTER_KIND = 'google_maps_js'

// Pages hand over WGS84 and Google Maps takes WGS84, so there is no conversion. Inside mainland
// China Google itself shifts its imagery, which this adapter does not compensate for: Google is
// meant for overseas devices (see the v1.91 plan).
export function toGoogleLatLng(point: MapPoint): GoogleLatLng {
  return { lat: point.lat, lng: point.lng }
}

function defaultMarkerElement(): HTMLElement {
  const element = document.createElement('div')
  element.style.cssText = 'width:14px;height:14px;border-radius:50%;background:#2563eb;border:2px solid #fff;box-shadow:0 0 2px rgba(0,0,0,.5)'
  return element
}

export class GoogleAdapter implements MapAdapter {
  private readonly map: GoogleMap
  private readonly container: HTMLElement
  private readonly lines = new Map<string, GooglePathOverlay>()
  private readonly polygons = new Map<string, GooglePathOverlay>()
  private readonly markers = new Set<MapMarkerHandle>()
  private readonly loadListeners = new Set<() => void>()
  private tilesListener: GoogleListener | null = null
  private fitListener: GoogleListener | null = null
  private loaded = false
  private destroyed = false
  // Several InfoWindows can be open at once in Google Maps; the page expects one at a time, so
  // opening a popup closes the previous one. This holds the close function of the open marker.
  private activePopupClose: (() => void) | null = null

  constructor(options: MapAdapterOptions, private readonly sdk: GoogleNamespace) {
    this.container = options.container
    this.map = new sdk.Map(options.container, {
      center: toGoogleLatLng(options.center),
      zoom: options.zoom,
      disableDefaultUI: true,
      gestureHandling: 'greedy',
      clickableIcons: false,
    })
    this.tilesListener = this.map.addListener('tilesloaded', this.onTilesLoaded)
  }

  private readonly onTilesLoaded = () => {
    if (this.destroyed || this.loaded) return
    this.loaded = true
    this.tilesListener?.remove()
    this.tilesListener = null
    this.loadListeners.forEach(listener => listener())
    this.loadListeners.clear()
  }

  getCapabilities(): MapAdapterCapabilities {
    return { adapterKind: GOOGLE_ADAPTER_KIND, renderMode: 'native', supportsMarkers: true, supportsPopups: true, supportsPolylines: true, supportsPolygons: true, supportsFitBounds: true, supportsNavigationControl: true }
  }

  onLoad(callback: () => void) {
    if (this.loaded) callback()
    else if (!this.destroyed) this.loadListeners.add(callback)
  }

  addNavigationControl(position: MapControlPosition = 'top-right') {
    if (this.destroyed) return
    const positions = {
      'top-left': this.sdk.ControlPosition.TOP_LEFT,
      'top-right': this.sdk.ControlPosition.TOP_RIGHT,
      'bottom-left': this.sdk.ControlPosition.BOTTOM_LEFT,
      'bottom-right': this.sdk.ControlPosition.BOTTOM_RIGHT,
    }
    this.map.setOptions({ zoomControl: true, zoomControlOptions: { position: positions[position] } })
  }

  fitBounds(points: MapPoint[], options: MapBoundsOptions = {}) {
    if (this.destroyed || !points.length) return
    if (points.length === 1) {
      this.map.setCenter(toGoogleLatLng(points[0]))
      this.map.setZoom(options.maxZoom ?? 15)
      return
    }
    const bounds = new this.sdk.LatLngBounds()
    points.forEach(point => bounds.extend(toGoogleLatLng(point)))
    this.fitListener?.remove()
    this.fitListener = null
    const maxZoom = options.maxZoom
    if (maxZoom !== undefined) {
      // fitBounds is asynchronous; clamp the zoom once the map has settled on the new view.
      const listener = this.map.addListener('idle', () => {
        listener.remove()
        if (this.fitListener === listener) this.fitListener = null
        if (!this.destroyed && (this.map.getZoom() ?? 0) > maxZoom) this.map.setZoom(maxZoom)
      })
      this.fitListener = listener
    }
    this.map.fitBounds(bounds, options.padding ?? 0)
  }

  createMarker(input: MapMarkerInput): MapMarkerHandle {
    const element = input.element ?? defaultMarkerElement()
    if (input.title) element.title = input.title
    const sdk = this.sdk
    let position = toGoogleLatLng(input.position)
    // An OverlayView keeps the original DOM element alive: MapPage mutates it in place, which
    // AdvancedMarkerElement content or a Symbol icon would not preserve.
    class MarkerOverlay extends sdk.OverlayView {
      onAdd() {
        element.style.position = 'absolute'
        this.getPanes()?.overlayMouseTarget.appendChild(element)
      }
      draw() {
        const pixel = this.getProjection()?.fromLatLngToDivPixel(position)
        if (!pixel) return
        element.style.left = `${pixel.x - element.offsetWidth / 2}px`
        element.style.top = `${pixel.y - element.offsetHeight / 2}px`
      }
      onRemove() {
        element.remove()
      }
    }
    const overlay = new MarkerOverlay()
    let popup: GoogleInfoWindow | null = null
    let popupCloseListener: GoogleListener | null = null
    let open = false
    let removed = false
    const closePopup = () => {
      if (popup && open) popup.close()
      open = false
      if (this.activePopupClose === closePopup) this.activePopupClose = null
    }
    // The user closed the InfoWindow with its own x: Google fires closeclick for that.
    const onPopupClosedByUser = () => {
      open = false
      if (this.activePopupClose === closePopup) this.activePopupClose = null
    }
    const setPopupHtml = (html: string) => {
      if (popup) {
        popup.setContent(html)
        return
      }
      popup = new sdk.InfoWindow({ content: html, pixelOffset: new sdk.Size(0, -12) })
      popupCloseListener = popup.addListener('closeclick', onPopupClosedByUser)
    }
    if (input.popupHtml) setPopupHtml(input.popupHtml)
    const handle: MapMarkerHandle = {
      remove: () => {
        if (removed) return
        removed = true
        element.removeEventListener('click', click)
        closePopup()
        popupCloseListener?.remove()
        if (!this.destroyed) overlay.setMap(null)
        this.markers.delete(handle)
      },
      setPosition: next => {
        if (removed || this.destroyed) return
        position = toGoogleLatLng(next)
        overlay.draw()
        if (open && popup) popup.setPosition(position)
      },
      setPopupHtml,
      togglePopup: () => {
        if (removed || this.destroyed || !popup) return
        if (open) {
          closePopup()
          return
        }
        // Close another marker's popup first, without relying on its close event.
        this.activePopupClose?.()
        popup.setPosition(position)
        popup.open(this.map)
        open = true
        this.activePopupClose = closePopup
      },
      getElement: () => element,
    }
    const click = () => handle.togglePopup()
    element.addEventListener('click', click)
    overlay.setMap(this.map)
    this.markers.add(handle)
    return handle
  }

  setPolyline(input: MapPolylineInput) {
    if (this.destroyed) return
    const path = input.points.map(toGoogleLatLng)
    const existing = this.lines.get(input.id)
    if (existing) { existing.setPath(path); return }
    const line = new this.sdk.Polyline({ path, strokeColor: input.color || '#2563eb', strokeWeight: input.width ?? 4, strokeOpacity: input.opacity ?? 0.85, map: this.map })
    this.lines.set(input.id, line)
  }

  removePolyline(id: string) {
    const line = this.lines.get(id)
    if (line) { this.lines.delete(id); line.setMap(null) }
  }

  setPolygon(input: MapPolygonInput) {
    if (this.destroyed) return
    const path = input.points.map(toGoogleLatLng)
    const existing = this.polygons.get(input.id)
    if (existing) { existing.setPath(path); return }
    const polygon = new this.sdk.Polygon({ paths: path, strokeColor: input.color || '#2563eb', strokeWeight: 2, fillColor: input.fillColor || input.color || '#2563eb', fillOpacity: input.opacity ?? 0.18, map: this.map })
    this.polygons.set(input.id, polygon)
  }

  removePolygon(id: string) {
    const polygon = this.polygons.get(id)
    if (polygon) { this.polygons.delete(id); polygon.setMap(null) }
  }

  resize() { if (!this.destroyed) this.sdk.event.trigger(this.map, 'resize') }

  destroy() {
    if (this.destroyed) return
    this.markers.forEach(marker => marker.remove())
    this.lines.forEach(line => line.setMap(null))
    this.polygons.forEach(polygon => polygon.setMap(null))
    this.lines.clear()
    this.polygons.clear()
    this.tilesListener?.remove()
    this.fitListener?.remove()
    this.tilesListener = null
    this.fitListener = null
    this.loadListeners.clear()
    this.activePopupClose = null
    this.destroyed = true
    // Google Maps has no destroy(); drop the DOM it created so nothing is left behind.
    this.container.replaceChildren()
  }
}

export function createGoogleAdapter(options: MapAdapterOptions, sdk: GoogleNamespace): GoogleAdapter {
  return new GoogleAdapter(options, sdk)
}
