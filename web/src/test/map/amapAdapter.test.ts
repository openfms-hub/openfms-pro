import { describe, expect, it, vi } from 'vitest'
import { createAmapAdapter, toAmapLngLat } from '../../map/amapAdapter'
import type { AMapNamespace } from '../../map/amapTypes'
import { wgs84ToGcj02 } from '../../utils/coordTransform'

type Handlers = Record<string, () => void>

function createFakeAmap() {
  // The real SDK supports several listeners per event, so the fake keeps all of them.
  const mapHandlers: Record<string, Array<() => void>> = {}
  const emit = (event: string) => (mapHandlers[event] ?? []).forEach(cb => cb())
  const map = {
    on: vi.fn((event: string, cb: () => void) => { (mapHandlers[event] ??= []).push(cb) }),
    add: vi.fn(),
    remove: vi.fn(),
    addControl: vi.fn(),
    setBounds: vi.fn(),
    setZoomAndCenter: vi.fn(),
    getZoom: vi.fn(() => 10),
    setZoom: vi.fn(),
    resize: vi.fn(),
    destroy: vi.fn(),
  }
  const markers: Array<{ options: Record<string, unknown>; handlers: Handlers; setPosition: ReturnType<typeof vi.fn> }> = []
  const windows: Array<{ options: Record<string, unknown>; handlers: Handlers; open: ReturnType<typeof vi.fn>; close: ReturnType<typeof vi.fn>; setContent: ReturnType<typeof vi.fn>; setPosition: ReturnType<typeof vi.fn> }> = []
  const paths: Array<{ kind: 'line' | 'polygon'; options: Record<string, unknown>; setPath: ReturnType<typeof vi.fn>; setOptions: ReturnType<typeof vi.fn> }> = []

  const makePath = (kind: 'line' | 'polygon') => vi.fn((options: Record<string, unknown>) => {
    const overlay = { kind, options, setPath: vi.fn(), setOptions: vi.fn() }
    paths.push(overlay)
    return overlay
  })

  const amap = {
    Map: vi.fn(() => map),
    Marker: vi.fn((options: Record<string, unknown>) => {
      const handlers: Handlers = {}
      const marker = { options, handlers, setPosition: vi.fn(), on: vi.fn((e: string, cb: () => void) => { handlers[e] = cb }) }
      markers.push(marker)
      return marker
    }),
    InfoWindow: vi.fn((options: Record<string, unknown>) => {
      const handlers: Handlers = {}
      const win = {
        options,
        handlers,
        open: vi.fn(),
        close: vi.fn(),
        setContent: vi.fn(),
        setPosition: vi.fn(),
        on: vi.fn((e: string, cb: () => void) => { handlers[e] = cb }),
      }
      windows.push(win)
      return win
    }),
    Polyline: makePath('line'),
    Polygon: makePath('polygon'),
    Bounds: vi.fn((sw: number[], ne: number[]) => ({ sw, ne })),
    Pixel: vi.fn((x: number, y: number) => ({ x, y })),
    ToolBar: vi.fn((options: Record<string, unknown>) => ({ options })),
    plugin: vi.fn((_names: string | string[], cb: () => void) => cb()),
  }
  return { amap, map, markers, windows, paths, emit }
}

function setup() {
  const fake = createFakeAmap()
  const container = document.createElement('div')
  const adapter = createAmapAdapter(
    { container, settings: { provider: 'amap', tile_url_template: '', display_coord_system: 'gcj02', attribution: '', requires_coordinate_correction: true }, center: { lng: 116.4074, lat: 39.9042 }, zoom: 11 },
    fake.amap as unknown as AMapNamespace,
  )
  return { ...fake, adapter, container }
}

describe('toAmapLngLat', () => {
  it('converts WGS84 to GCJ-02 by default and respects declared systems', () => {
    const shifted = toAmapLngLat({ lng: 116.4074, lat: 39.9042 })
    expect(shifted).toEqual(wgs84ToGcj02(116.4074, 39.9042))
    expect(shifted[0]).not.toBe(116.4074)
    expect(toAmapLngLat({ lng: 116.4074, lat: 39.9042, coordSystem: 'wgs84' })).toEqual(shifted)
    expect(toAmapLngLat({ lng: 116.4074, lat: 39.9042, coordSystem: 'gcj02' })).toEqual([116.4074, 39.9042])
    // BD-09 is converted to GCJ-02, so it lands near the point but is not identical.
    const fromBd = toAmapLngLat({ lng: 116.4074, lat: 39.9042, coordSystem: 'bd09' })
    expect(fromBd).not.toEqual([116.4074, 39.9042])
    expect(Math.abs(fromBd[0] - 116.4074)).toBeLessThan(0.02)
  })

  it('does not shift points outside China', () => {
    expect(toAmapLngLat({ lng: -122.4194, lat: 37.7749 })).toEqual([-122.4194, 37.7749])
  })
})

describe('AmapAdapter', () => {
  it('creates the map at the converted centre and reports native capabilities', () => {
    const { amap, adapter, container } = setup()
    expect(amap.Map).toHaveBeenCalledWith(container, expect.objectContaining({ zoom: 11, center: wgs84ToGcj02(116.4074, 39.9042) }))
    const caps = adapter.getCapabilities()
    expect(caps).toMatchObject({ adapterKind: 'amap_js', renderMode: 'native', supportsMarkers: true, supportsPopups: true, supportsPolylines: true, supportsPolygons: true, supportsFitBounds: true, supportsNavigationControl: true, coordinateCorrectionHint: 'gcj02' })
  })

  it('runs onLoad callbacks on the complete event, and immediately once loaded', () => {
    const { adapter, emit } = setup()
    const early = vi.fn()
    adapter.onLoad(early)
    expect(early).not.toHaveBeenCalled()
    emit('complete')
    expect(early).toHaveBeenCalledTimes(1)

    const late = vi.fn()
    adapter.onLoad(late)
    expect(late).toHaveBeenCalledTimes(1)
  })

  it('adds the toolbar through the plugin loader at the requested corner', () => {
    const { amap, map, adapter } = setup()
    adapter.addNavigationControl('top-right')
    expect(amap.plugin).toHaveBeenCalledWith('AMap.ToolBar', expect.any(Function))
    expect(amap.ToolBar).toHaveBeenCalledWith({ position: 'RT' })
    expect(map.addControl).toHaveBeenCalledTimes(1)

    adapter.addNavigationControl('bottom-left')
    expect(amap.ToolBar).toHaveBeenLastCalledWith({ position: 'LB' })
  })

  it('does not add the toolbar if the map was destroyed before the plugin loaded', () => {
    const { amap, map, adapter } = setup()
    let ready: () => void = () => {}
    amap.plugin.mockImplementationOnce((_n: string | string[], cb: () => void) => { ready = cb })
    adapter.addNavigationControl()
    adapter.destroy()
    ready()
    expect(map.addControl).not.toHaveBeenCalled()
  })

  it('creates markers with the caller element at the converted position', () => {
    const { amap, map, markers, adapter } = setup()
    const element = document.createElement('div')
    const handle = adapter.createMarker({ id: 'm1', element, title: 'Truck 1', position: { lng: 116.4074, lat: 39.9042 } })

    expect(amap.Marker).toHaveBeenCalledWith(expect.objectContaining({ position: wgs84ToGcj02(116.4074, 39.9042), content: element, anchor: 'center' }))
    expect(element.title).toBe('Truck 1')
    expect(handle.getElement()).toBe(element)
    expect(map.add).toHaveBeenCalledWith(markers[0])

    handle.setPosition({ lng: 121.4737, lat: 31.2304 })
    expect(markers[0].setPosition).toHaveBeenCalledWith(wgs84ToGcj02(121.4737, 31.2304))

    handle.remove()
    expect(map.remove).toHaveBeenCalledWith(markers[0])
  })

  it('falls back to a default element when none is given', () => {
    const { adapter } = setup()
    const handle = adapter.createMarker({ id: 'm1', position: { lng: 116.4, lat: 39.9 } })
    expect(handle.getElement()).toBeInstanceOf(HTMLElement)
  })

  it('toggles the popup on click and keeps its state in sync with the SDK close event', () => {
    const { map, markers, windows, adapter } = setup()
    const handle = adapter.createMarker({ id: 'm1', popupHtml: '<b>hi</b>', position: { lng: 116.4074, lat: 39.9042 } })
    const expected = wgs84ToGcj02(116.4074, 39.9042)

    expect(windows).toHaveLength(1)
    expect(windows[0].options.content).toBe('<b>hi</b>')

    markers[0].handlers.click()
    expect(windows[0].open).toHaveBeenCalledWith(map, expected)

    handle.togglePopup()
    expect(windows[0].close).toHaveBeenCalledTimes(1)

    // The user closed it with the window's own close button.
    handle.togglePopup()
    expect(windows[0].open).toHaveBeenCalledTimes(2)
    windows[0].handlers.close()
    handle.togglePopup()
    expect(windows[0].open).toHaveBeenCalledTimes(3)

    handle.setPopupHtml('<i>new</i>')
    expect(windows[0].setContent).toHaveBeenCalledWith('<i>new</i>')
    expect(windows).toHaveLength(1)
  })

  it('moves an open popup with its marker and creates a popup lazily', () => {
    const { windows, adapter } = setup()
    const handle = adapter.createMarker({ id: 'm1', position: { lng: 116.4074, lat: 39.9042 } })
    handle.togglePopup() // no popup yet: nothing happens
    expect(windows).toHaveLength(0)

    handle.setPopupHtml('<b>late</b>')
    expect(windows).toHaveLength(1)
    handle.togglePopup()
    handle.setPosition({ lng: 121.4737, lat: 31.2304 })
    expect(windows[0].setPosition).toHaveBeenCalledWith(wgs84ToGcj02(121.4737, 31.2304))
  })

  it('closes the popup when its marker is removed', () => {
    const { windows, adapter } = setup()
    const handle = adapter.createMarker({ id: 'm1', popupHtml: 'x', position: { lng: 116.4, lat: 39.9 } })
    handle.remove()
    expect(windows[0].close).toHaveBeenCalled()
  })

  it('draws a polyline once, then updates it in place, then removes it', () => {
    const { amap, map, paths, adapter } = setup()
    adapter.setPolyline({ id: 'route', points: [{ lng: 116.4, lat: 39.9 }, { lng: 116.5, lat: 40 }], color: '#f00', width: 6, opacity: 0.5 })
    expect(amap.Polyline).toHaveBeenCalledWith({
      path: [wgs84ToGcj02(116.4, 39.9), wgs84ToGcj02(116.5, 40)],
      strokeColor: '#f00',
      strokeWeight: 6,
      strokeOpacity: 0.5,
    })
    expect(map.add).toHaveBeenCalledWith(paths[0])

    adapter.setPolyline({ id: 'route', points: [{ lng: 116.6, lat: 40.1 }] })
    expect(amap.Polyline).toHaveBeenCalledTimes(1)
    expect(paths[0].setPath).toHaveBeenCalledWith([wgs84ToGcj02(116.6, 40.1)])
    expect(paths[0].setOptions).toHaveBeenCalledWith({ strokeColor: '#2563eb', strokeWeight: 4, strokeOpacity: 0.85 })

    adapter.removePolyline('route')
    expect(map.remove).toHaveBeenCalledWith(paths[0])
    adapter.removePolyline('route') // unknown id is a no-op
    expect(map.remove).toHaveBeenCalledTimes(1)
  })

  it('draws, updates and removes polygons with the same fill defaults as the MapLibre adapter', () => {
    const { amap, map, paths, adapter } = setup()
    const ring = [{ lng: 116.4, lat: 39.9 }, { lng: 116.5, lat: 39.9 }, { lng: 116.5, lat: 40 }]
    adapter.setPolygon({ id: 'fence', points: ring, color: '#0a0' })
    expect(amap.Polygon).toHaveBeenCalledWith({
      path: ring.map(p => wgs84ToGcj02(p.lng, p.lat)),
      strokeColor: '#0a0',
      strokeWeight: 2,
      fillColor: '#0a0',
      fillOpacity: 0.18,
    })

    adapter.setPolygon({ id: 'fence', points: ring, color: '#0a0', fillColor: '#00f', opacity: 0.4 })
    expect(amap.Polygon).toHaveBeenCalledTimes(1)
    expect(paths[0].setOptions).toHaveBeenCalledWith(expect.objectContaining({ fillColor: '#00f', fillOpacity: 0.4 }))

    adapter.removePolygon('fence')
    expect(map.remove).toHaveBeenCalledWith(paths[0])
  })

  it('fits several points with padding and clamps the zoom', () => {
    const { amap, map, adapter } = setup()
    map.getZoom.mockReturnValue(17)
    adapter.fitBounds([{ lng: 116.4, lat: 39.9 }, { lng: 116.5, lat: 40.0 }], { padding: 80, maxZoom: 12, duration: 0 })

    const sw = wgs84ToGcj02(116.4, 39.9)
    const ne = wgs84ToGcj02(116.5, 40.0)
    expect(amap.Bounds).toHaveBeenCalledWith(
      [Math.min(sw[0], ne[0]), Math.min(sw[1], ne[1])],
      [Math.max(sw[0], ne[0]), Math.max(sw[1], ne[1])],
    )
    expect(map.setBounds).toHaveBeenCalledWith(expect.anything(), true, [80, 80, 80, 80])
    expect(map.setZoom).toHaveBeenCalledWith(12, true)
  })

  it('does not touch the zoom when it is already within maxZoom', () => {
    const { map, adapter } = setup()
    map.getZoom.mockReturnValue(9)
    adapter.fitBounds([{ lng: 116.4, lat: 39.9 }, { lng: 116.5, lat: 40.0 }], { maxZoom: 12 })
    expect(map.setZoom).not.toHaveBeenCalled()
  })

  it('centres on a single point instead of fitting a zero-size box', () => {
    const { map, adapter } = setup()
    adapter.fitBounds([{ lng: 116.4, lat: 39.9 }, { lng: 116.4, lat: 39.9 }], { maxZoom: 12, duration: 0 })
    expect(map.setBounds).not.toHaveBeenCalled()
    expect(map.setZoomAndCenter).toHaveBeenCalledWith(12, wgs84ToGcj02(116.4, 39.9), true)
  })

  it('ignores fitBounds with no points', () => {
    const { map, adapter } = setup()
    adapter.fitBounds([])
    expect(map.setBounds).not.toHaveBeenCalled()
    expect(map.setZoomAndCenter).not.toHaveBeenCalled()
  })

  it('resizes and destroys, and becomes inert after destroy', () => {
    const { map, adapter } = setup()
    const handle = adapter.createMarker({ id: 'm1', position: { lng: 116.4, lat: 39.9 } })
    adapter.resize()
    expect(map.resize).toHaveBeenCalledTimes(1)

    adapter.destroy()
    adapter.destroy()
    expect(map.destroy).toHaveBeenCalledTimes(1)

    map.remove.mockClear()
    map.add.mockClear()
    adapter.resize()
    adapter.setPolyline({ id: 'r', points: [{ lng: 116.4, lat: 39.9 }] })
    adapter.setPolygon({ id: 'p', points: [{ lng: 116.4, lat: 39.9 }] })
    adapter.fitBounds([{ lng: 116.4, lat: 39.9 }])
    handle.remove()
    expect(map.resize).toHaveBeenCalledTimes(1)
    expect(map.add).not.toHaveBeenCalled()
    expect(map.remove).not.toHaveBeenCalled()
    expect(map.setZoomAndCenter).not.toHaveBeenCalled()
  })
})
