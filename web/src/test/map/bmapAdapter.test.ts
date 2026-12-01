import { describe, expect, it, vi } from 'vitest'
import { createBmapAdapter, toBmapLngLat } from '../../map/bmapAdapter'
import type { BMapNamespace } from '../../map/bmapTypes'
import type { MapSettings } from '../../types'

const settings: MapSettings = { provider: 'baidu', tile_url_template: '', display_coord_system: 'bd09', attribution: '', requires_coordinate_correction: true, render_mode: 'native', adapter_kind: 'bmapgl' }
const p = { lng: 116.4, lat: 39.9 }

function mockSdk() {
  const listeners = new Map<string, () => void>()
  const panes = { markerPane: document.createElement('div') }
  class MapMock {
    centerAndZoom = vi.fn()
    enableScrollWheelZoom = vi.fn()
    addEventListener = vi.fn((event: string, cb: () => void) => { listeners.set(event, cb) })
    removeEventListener = vi.fn((event: string) => { listeners.delete(event) })
    addOverlay = vi.fn((overlay: { initialize?: () => void }) => { overlay.initialize?.() })
    removeOverlay = vi.fn()
    addControl = vi.fn()
    setViewport = vi.fn()
    getZoom = vi.fn(() => 17)
    setZoom = vi.fn()
    checkResize = vi.fn()
    destroy = vi.fn()
    openInfoWindow = vi.fn()
    closeInfoWindow = vi.fn()
    getPanes = () => panes
    pointToOverlayPixel = () => ({ x: 100, y: 100 })
  }
  const map = new MapMock()
  class Point { constructor(public lng: number, public lat: number) {} }
  class Overlay {}
  class InfoWindow { constructor(public html: string) {} setContent(html: string) { this.html = html } }
  class Path { path: Point[]; constructor(path: Point[]) { this.path = path } setPath(path: Point[]) { this.path = path } }
  const sdk = { Map: class { constructor() { return map } }, Point, Overlay, InfoWindow, Polyline: Path, Polygon: Path, ZoomControl: class {}, Size: class {}, BMAP_ANCHOR_TOP_LEFT: 0, BMAP_ANCHOR_TOP_RIGHT: 1, BMAP_ANCHOR_BOTTOM_LEFT: 2, BMAP_ANCHOR_BOTTOM_RIGHT: 3 } as unknown as BMapNamespace
  return { sdk, map, listeners, panes }
}

describe('BMapGL adapter', () => {
  it('converts WGS84 once into BD-09LL, preserving already BD-09 and foreign points', () => {
    const converted = toBmapLngLat(p)
    expect(converted[0]).toBeGreaterThan(p.lng + 0.01)
    expect(toBmapLngLat({ ...p, coordSystem: 'bd09' })).toEqual([p.lng, p.lat])
    expect(toBmapLngLat({ lng: 139.7, lat: 35.6 })).toEqual([139.7, 35.6])
  })

  it('covers load, controls, bounds, live DOM markers, popup, paths, resize and destroy', () => {
    const { sdk, map, listeners, panes } = mockSdk()
    const adapter = createBmapAdapter({ container: document.createElement('div'), settings, center: p, zoom: 12 }, sdk)
    const onLoad = vi.fn()
    adapter.onLoad(onLoad)
    listeners.get('tilesloaded')?.()
    expect(onLoad).toHaveBeenCalledOnce()
    adapter.onLoad(onLoad)
    expect(onLoad).toHaveBeenCalledTimes(2)
    expect(adapter.getCapabilities().coordinateCorrectionHint).toBe('bd09')
    adapter.addNavigationControl('bottom-left')
    expect(map.addControl).toHaveBeenCalledOnce()
    adapter.fitBounds([p])
    adapter.fitBounds([p, { lng: 121.4, lat: 31.2 }], { padding: 20, maxZoom: 14 })
    expect(map.setViewport).toHaveBeenCalledOnce()
    expect(map.setZoom).toHaveBeenCalledWith(14)
    const el = document.createElement('div')
    const marker = adapter.createMarker({ id: '1', position: p, element: el, popupHtml: 'one' })
    expect(marker.getElement()).toBe(el)
    expect(panes.markerPane.contains(el)).toBe(true)
    marker.setPopupHtml('two')
    el.click()
    expect(map.openInfoWindow).toHaveBeenCalledOnce()
    marker.setPosition({ lng: 121.4, lat: 31.2 })
    marker.togglePopup()
    expect(map.closeInfoWindow).toHaveBeenCalledOnce()
    adapter.setPolyline({ id: 'line', points: [p] })
    adapter.setPolyline({ id: 'line', points: [p, p] })
    adapter.setPolygon({ id: 'polygon', points: [p, p, p] })
    adapter.setPolygon({ id: 'polygon', points: [p, p, p, p] })
    adapter.removePolyline('line')
    adapter.removePolygon('polygon')
    adapter.resize()
    expect(map.checkResize).toHaveBeenCalledOnce()
    adapter.destroy()
    adapter.destroy()
    expect(map.destroy).toHaveBeenCalledOnce()
    expect(listeners.size).toBe(0)
    marker.remove()
  })
})
