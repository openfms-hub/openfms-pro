import { describe, expect, it, vi } from 'vitest'
import { createGoogleAdapter, toGoogleLatLng } from '../../map/googleAdapter'
import type { GoogleNamespace } from '../../map/googleTypes'
import type { MapSettings } from '../../types'

const settings: MapSettings = { provider: 'google', tile_url_template: '', display_coord_system: 'wgs84', attribution: '', requires_coordinate_correction: false, render_mode: 'native', adapter_kind: 'google_maps_js' }
const p = { lng: -122.4194, lat: 37.7749 }

// 注意：Google Maps JS API 的真实行为（tilesloaded/idle/closeclick 事件、OverlayView 回调、
// InfoWindow.open(map) 签名）来自官方参考，mock 只模拟这些假设，不等于真实验证。真实浏览器
// 验证需 Google Key，当前环境没有，见交接文档。
function mockSdk() {
  const panes = { overlayMouseTarget: document.createElement('div') }
  const mapEventHandlers: Record<string, Array<{ cb: () => void; removed: boolean }>> = {}
  const emitMap = (event: string) => (mapEventHandlers[event] ?? []).filter(h => !h.removed).forEach(h => h.cb())
  const mapListeners: Array<{ event: string; removed: boolean }> = []

  const map = {
    setCenter: vi.fn(),
    setZoom: vi.fn(),
    getZoom: vi.fn(() => 12),
    fitBounds: vi.fn(),
    setOptions: vi.fn(),
    addListener: vi.fn((event: string, cb: () => void) => {
      const record = { cb, removed: false }
      ;(mapEventHandlers[event] ??= []).push(record)
      const listener = { event, removed: false, remove: vi.fn(() => { record.removed = true; listener.removed = true }) }
      mapListeners.push(listener)
      return listener
    }),
  }

  const windows: Array<{
    options: Record<string, unknown>
    handlers: Record<string, () => void>
    listeners: Array<{ remove: ReturnType<typeof vi.fn> }>
    setContent: ReturnType<typeof vi.fn>
    setPosition: ReturnType<typeof vi.fn>
    open: ReturnType<typeof vi.fn>
    close: ReturnType<typeof vi.fn>
    emit: (event: string) => void
  }> = []
  class InfoWindow {
    options: Record<string, unknown>
    handlers: Record<string, () => void> = {}
    listeners: Array<{ remove: ReturnType<typeof vi.fn> }> = []
    setContent = vi.fn()
    setPosition = vi.fn()
    open = vi.fn()
    close = vi.fn()
    addListener = vi.fn((event: string, cb: () => void) => {
      this.handlers[event] = cb
      const listener = { remove: vi.fn(() => { delete this.handlers[event] }) }
      this.listeners.push(listener)
      return listener
    })
    emit(event: string) { this.handlers[event]?.() }
    constructor(options: Record<string, unknown>) {
      this.options = options
      windows.push(this)
    }
  }

  class OverlayView {
    static instances: OverlayView[] = []
    _map: unknown = null
    getPanes() { return panes }
    getProjection() { return { fromLatLngToDivPixel: () => ({ x: 100, y: 100 }) } }
    setMap(m: unknown) {
      this._map = m
      if (m) { this.onAdd(); this.draw() } else { this.onRemove() }
    }
    // Overridden by the adapter's subclass; present to satisfy this mock's own calls.
    onAdd() {}
    draw() {}
    onRemove() {}
    constructor() { OverlayView.instances.push(this) }
  }

  const paths: Array<{ options: Record<string, unknown>; setPath: ReturnType<typeof vi.fn>; setMap: ReturnType<typeof vi.fn> }> = []
  const makePath = () => vi.fn((options: Record<string, unknown>) => {
    const overlay = { options, setPath: vi.fn(), setMap: vi.fn() }
    paths.push(overlay)
    return overlay
  })

  class LatLngBounds {
    static instances: LatLngBounds[] = []
    points: Array<{ lat: number; lng: number }> = []
    extend = vi.fn((point: { lat: number; lng: number }) => { this.points.push(point) })
    constructor() { LatLngBounds.instances.push(this) }
  }

  const trigger = vi.fn()
  const sdk = {
    Map: vi.fn(() => map),
    InfoWindow,
    OverlayView,
    Polyline: makePath(),
    Polygon: makePath(),
    LatLngBounds,
    Size: vi.fn((w: number, h: number) => ({ w, h })),
    ControlPosition: { TOP_LEFT: 1, TOP_RIGHT: 2, BOTTOM_LEFT: 3, BOTTOM_RIGHT: 4 },
    event: { trigger },
  } as unknown as GoogleNamespace

  return { sdk, map, panes, emitMap, mapListeners, windows, paths, trigger, bounds: LatLngBounds.instances, overlays: OverlayView.instances }
}

function newAdapter(sdk: GoogleNamespace) {
  return createGoogleAdapter({ container: document.createElement('div'), settings, center: p, zoom: 12 }, sdk)
}

describe('toGoogleLatLng', () => {
  it('passes WGS84 through unchanged and ignores the declared coordinate system', () => {
    expect(toGoogleLatLng(p)).toEqual({ lat: 37.7749, lng: -122.4194 })
    expect(toGoogleLatLng({ ...p, coordSystem: 'gcj02' })).toEqual({ lat: 37.7749, lng: -122.4194 })
  })
})

describe('GoogleAdapter', () => {
  it('creates the map at the given centre with default UI disabled', () => {
    const { sdk, map, emitMap } = mockSdk()
    const container = document.createElement('div')
    const adapter = createGoogleAdapter({ container, settings, center: p, zoom: 12 }, sdk)

    expect(sdk.Map).toHaveBeenCalledWith(container, expect.objectContaining({ center: { lat: 37.7749, lng: -122.4194 }, zoom: 12, disableDefaultUI: true, gestureHandling: 'greedy', clickableIcons: false }))
    expect(adapter.getCapabilities()).toMatchObject({ adapterKind: 'google_maps_js', renderMode: 'native', supportsMarkers: true, supportsPopups: true, supportsPolylines: true, supportsPolygons: true, supportsFitBounds: true, supportsNavigationControl: true })

    const onLoad = vi.fn()
    adapter.onLoad(onLoad)
    expect(onLoad).not.toHaveBeenCalled()
    emitMap('tilesloaded')
    expect(onLoad).toHaveBeenCalledTimes(1)
    adapter.onLoad(onLoad)
    expect(onLoad).toHaveBeenCalledTimes(2)
    // tilesloaded is not delivered twice.
    emitMap('tilesloaded')
    expect(onLoad).toHaveBeenCalledTimes(2)
    expect(map.addListener).toHaveBeenCalledWith('tilesloaded', expect.any(Function))
  })

  it('adds the zoom control at the requested corner', () => {
    const { sdk, map } = mockSdk()
    const adapter = newAdapter(sdk)
    adapter.addNavigationControl('bottom-left')
    expect(map.setOptions).toHaveBeenCalledWith({ zoomControl: true, zoomControlOptions: { position: 3 } })
    adapter.addNavigationControl('top-right')
    expect(map.setOptions).toHaveBeenLastCalledWith({ zoomControl: true, zoomControlOptions: { position: 2 } })
  })

  it('centres on a single point and fits several points with padding and a zoom clamp', () => {
    const { sdk, map, emitMap, bounds } = mockSdk()
    const adapter = newAdapter(sdk)
    adapter.fitBounds([p], { maxZoom: 15 })
    expect(map.setCenter).toHaveBeenCalledWith({ lat: 37.7749, lng: -122.4194 })
    expect(map.setZoom).toHaveBeenCalledWith(15)

    const points = [p, { lng: -122.4, lat: 37.8 }]
    adapter.fitBounds(points, { padding: 20, maxZoom: 10 })
    expect(map.fitBounds).toHaveBeenCalledOnce()
    expect(map.fitBounds).toHaveBeenCalledWith(expect.anything(), 20)
    // The bounds instance is created inside fitBounds and extended for every point.
    expect(bounds).toHaveLength(1)
    expect(bounds[0].points).toEqual([{ lat: 37.7749, lng: -122.4194 }, { lat: 37.8, lng: -122.4 }])

    map.getZoom.mockReturnValue(17)
    emitMap('idle')
    expect(map.setZoom).toHaveBeenCalledWith(10)
  })

  it('does not touch the zoom when it is already within maxZoom', () => {
    const { sdk, map, emitMap } = mockSdk()
    const adapter = newAdapter(sdk)
    map.getZoom.mockReturnValue(8)
    adapter.fitBounds([p, { lng: -122.4, lat: 37.8 }], { maxZoom: 10 })
    emitMap('idle')
    expect(map.setZoom).not.toHaveBeenCalled()
  })

  it('ignores fitBounds with no points', () => {
    const { sdk, map } = mockSdk()
    const adapter = newAdapter(sdk)
    adapter.fitBounds([])
    expect(map.fitBounds).not.toHaveBeenCalled()
    expect(map.setCenter).not.toHaveBeenCalled()
  })

  it('keeps the caller element alive, sets the title, and toggles the popup', () => {
    const { sdk, map, panes, windows } = mockSdk()
    const adapter = newAdapter(sdk)
    const element = document.createElement('div')
    const marker = adapter.createMarker({ id: '1', position: p, element, popupHtml: 'one', title: 'Truck' })

    expect(marker.getElement()).toBe(element)
    expect(element.title).toBe('Truck')
    expect(panes.overlayMouseTarget.contains(element)).toBe(true)
    expect(windows).toHaveLength(1)
    expect(windows[0].options.content).toBe('one')
    expect(windows[0].options.pixelOffset).toEqual({ w: 0, h: -12 })

    element.click()
    expect(windows[0].open).toHaveBeenCalledWith(map)
    element.click()
    expect(windows[0].close).toHaveBeenCalledOnce()
  })

  it('re-opens after the user closes the InfoWindow with its own x', () => {
    const { sdk, windows } = mockSdk()
    const adapter = newAdapter(sdk)
    const marker = adapter.createMarker({ id: 'a', position: p, popupHtml: 'a' })
    marker.togglePopup()
    expect(windows[0].open).toHaveBeenCalledTimes(1)
    windows[0].emit('closeclick')
    marker.togglePopup()
    expect(windows[0].open).toHaveBeenCalledTimes(2)
    expect(windows[0].close).not.toHaveBeenCalled()
  })

  it('shows only one popup at a time and re-opens a marker after another took over', () => {
    const { sdk, windows } = mockSdk()
    const adapter = newAdapter(sdk)
    const a = adapter.createMarker({ id: 'a', position: p, popupHtml: 'a' })
    const b = adapter.createMarker({ id: 'b', position: p, popupHtml: 'b' })
    a.togglePopup()
    b.togglePopup()
    expect(windows[0].close).toHaveBeenCalledTimes(1)
    expect(windows[1].open).toHaveBeenCalledTimes(1)
    a.togglePopup()
    expect(windows[1].close).toHaveBeenCalledTimes(1)
    expect(windows[0].open).toHaveBeenCalledTimes(2)
  })

  it('creates a popup lazily and moves it with the marker', () => {
    const { sdk, windows } = mockSdk()
    const adapter = newAdapter(sdk)
    const marker = adapter.createMarker({ id: 'm', position: p })
    marker.togglePopup()
    expect(windows).toHaveLength(0)

    marker.setPopupHtml('<b>late</b>')
    expect(windows).toHaveLength(1)
    marker.togglePopup()
    marker.setPosition({ lng: -122.4, lat: 37.8 })
    expect(windows[0].setPosition).toHaveBeenCalledWith({ lat: 37.8, lng: -122.4 })
  })

  it('detaches the closeclick listener and removes the overlay on marker remove', () => {
    const { sdk, windows, overlays } = mockSdk()
    const adapter = newAdapter(sdk)
    const marker = adapter.createMarker({ id: 'm', position: p, popupHtml: 'x' })
    const window = windows[0]
    const overlay = overlays[0]
    marker.togglePopup()
    marker.remove()
    expect(window.close).toHaveBeenCalled()
    expect(window.listeners[0].remove).toHaveBeenCalled()
    expect(overlay._map).toBeNull()
    marker.togglePopup()
    expect(window.open).toHaveBeenCalledTimes(1)
  })

  it('draws a polyline once, updates it in place, then removes it', () => {
    const { sdk, paths, adapter } = (() => {
      const m = mockSdk()
      return { ...m, adapter: newAdapter(m.sdk) }
    })()
    adapter.setPolyline({ id: 'route', points: [p, { lng: -122.4, lat: 37.8 }], color: '#f00', width: 6, opacity: 0.5 })
    expect(sdk.Polyline).toHaveBeenCalledWith(expect.objectContaining({
      path: [{ lat: 37.7749, lng: -122.4194 }, { lat: 37.8, lng: -122.4 }],
      strokeColor: '#f00',
      strokeWeight: 6,
      strokeOpacity: 0.5,
      map: expect.anything(),
    }))
    adapter.setPolyline({ id: 'route', points: [p] })
    expect(sdk.Polyline).toHaveBeenCalledTimes(1)
    expect(paths[0].setPath).toHaveBeenCalledWith([{ lat: 37.7749, lng: -122.4194 }])
    adapter.removePolyline('route')
    expect(paths[0].setMap).toHaveBeenCalledWith(null)
    adapter.removePolyline('route')
    expect(paths[0].setMap).toHaveBeenCalledTimes(1)
  })

  it('draws, updates and removes polygons with the same fill defaults as the MapLibre adapter', () => {
    const { sdk, paths, adapter } = (() => {
      const m = mockSdk()
      return { ...m, adapter: newAdapter(m.sdk) }
    })()
    const ring = [p, { lng: -122.4, lat: 37.8 }, { lng: -122.5, lat: 37.7 }]
    adapter.setPolygon({ id: 'fence', points: ring, color: '#0a0' })
    expect(sdk.Polygon).toHaveBeenCalledWith(expect.objectContaining({
      paths: ring.map(q => ({ lat: q.lat, lng: q.lng })),
      strokeColor: '#0a0',
      strokeWeight: 2,
      fillColor: '#0a0',
      fillOpacity: 0.18,
      map: expect.anything(),
    }))
    adapter.setPolygon({ id: 'fence', points: ring, color: '#0a0', fillColor: '#00f', opacity: 0.4 })
    expect(sdk.Polygon).toHaveBeenCalledTimes(1)
    expect(paths[0].setPath).toHaveBeenCalledWith(ring.map(q => ({ lat: q.lat, lng: q.lng })))
    adapter.removePolygon('fence')
    expect(paths[0].setMap).toHaveBeenCalledWith(null)
  })

  it('resizes and destroys, cleaning up overlays and listeners, and becomes inert after destroy', () => {
    const { sdk, map, mapListeners, paths, overlays, panes, trigger } = mockSdk()
    const container = document.createElement('div')
    const adapter = createGoogleAdapter({ container, settings, center: p, zoom: 12 }, sdk)
    const marker = adapter.createMarker({ id: 'm', position: p, popupHtml: 'x' })
    const element = marker.getElement()
    adapter.setPolyline({ id: 'line', points: [p] })
    adapter.setPolygon({ id: 'poly', points: [p, p, p] })

    adapter.resize()
    expect(trigger).toHaveBeenCalledWith(map, 'resize')

    adapter.destroy()
    adapter.destroy()
    expect(paths[0].setMap).toHaveBeenCalledWith(null)
    expect(paths[1].setMap).toHaveBeenCalledWith(null)
    expect(overlays[0]._map).toBeNull()
    expect(panes.overlayMouseTarget.contains(element)).toBe(false)
    expect(container.childElementCount).toBe(0)
    expect(mapListeners.filter(l => !l.removed).length).toBe(0)

    trigger.mockClear()
    adapter.resize()
    adapter.setPolyline({ id: 'r', points: [p] })
    adapter.fitBounds([p])
    expect(trigger).not.toHaveBeenCalled()
    expect(sdk.Polyline).toHaveBeenCalledTimes(1)
    expect(map.setCenter).not.toHaveBeenCalled()
  })
})
