import { afterEach, describe, expect, it, vi } from 'vitest'

const maplibreMocks = vi.hoisted(() => {
  const mapMock = { addControl: vi.fn(), on: vi.fn(), fitBounds: vi.fn(), remove: vi.fn() }
  return { mapMock, Map: vi.fn(() => mapMock) }
})

vi.mock('maplibre-gl', () => ({
  default: maplibreMocks,
  Map: maplibreMocks.Map,
  NavigationControl: vi.fn(),
  Marker: vi.fn(),
  Popup: vi.fn(),
  LngLatBounds: vi.fn(),
}))

import { createMapAdapter } from '../../map/adapterFactory'
import type { MapSettings } from '../../types'

const nativeAmap: MapSettings = {
  provider: 'amap',
  tile_url_template: '',
  display_coord_system: 'gcj02',
  attribution: '',
  requires_coordinate_correction: true,
  adapter_kind: 'amap_js',
  render_mode: 'native',
}

function options(settings: MapSettings) {
  return { container: document.createElement('div'), settings, center: { lng: 116.4, lat: 39.9 }, zoom: 11 }
}

afterEach(() => {
  delete window.AMap
  delete window.BMapGL
  delete window.google
  maplibreMocks.Map.mockClear()
})

describe('createMapAdapter', () => {
  it('uses the AMap adapter for native amap_js settings when the SDK is on the page', () => {
    const mapInstance = { on: vi.fn() }
    const AMapMap = vi.fn(() => mapInstance)
    window.AMap = { Map: AMapMap }

    const adapter = createMapAdapter(options(nativeAmap))
    expect(AMapMap).toHaveBeenCalledTimes(1)
    expect(maplibreMocks.Map).not.toHaveBeenCalled()
    expect(adapter.getCapabilities().adapterKind).toBe('amap_js')
  })

  it('selects BMapGL only when the native SDK is present, else OSM', () => {
    const settings: MapSettings = { ...nativeAmap, provider: 'baidu', adapter_kind: 'bmapgl', display_coord_system: 'bd09' }
    const fallback = createMapAdapter(options(settings))
    expect(fallback.getCapabilities().adapterKind).toBe('maplibre_raster')
    maplibreMocks.Map.mockClear()
    const mapInstance = { addEventListener: vi.fn(), centerAndZoom: vi.fn(), enableScrollWheelZoom: vi.fn() }
    const sdkMap = vi.fn(() => mapInstance)
    window.BMapGL = { Map: sdkMap, Point: class { constructor(public lng: number, public lat: number) {} } }
    const native = createMapAdapter(options(settings))
    expect(native.getCapabilities().adapterKind).toBe('bmapgl')
    expect(sdkMap).toHaveBeenCalledOnce()
    expect(maplibreMocks.Map).not.toHaveBeenCalled()
  })

  it('selects the Google adapter only when the native SDK is present, else OSM', () => {
    const settings: MapSettings = { ...nativeAmap, provider: 'google', adapter_kind: 'google_maps_js', display_coord_system: 'wgs84' }
    const fallback = createMapAdapter(options(settings))
    expect(fallback.getCapabilities().adapterKind).toBe('maplibre_raster')
    maplibreMocks.Map.mockClear()
    const mapInstance = { addListener: vi.fn(() => ({ remove: vi.fn() })) }
    const sdkMap = vi.fn(() => mapInstance)
    window.google = { maps: { Map: sdkMap } }
    const native = createMapAdapter(options(settings))
    expect(native.getCapabilities().adapterKind).toBe('google_maps_js')
    expect(sdkMap).toHaveBeenCalledOnce()
    expect(maplibreMocks.Map).not.toHaveBeenCalled()
  })

  it('falls back to the OSM raster map when the SDK is not on the page', () => {
    const adapter = createMapAdapter(options(nativeAmap))
    expect(maplibreMocks.Map).toHaveBeenCalledTimes(1)
    const style = (maplibreMocks.Map.mock.calls[0] as unknown as [{ style: { sources: Record<string, { tiles: string[] }> } }])[0].style
    expect(style.sources['base-tiles'].tiles[0]).toContain('openstreetmap')
    expect(adapter.getCapabilities().adapterKind).not.toBe('amap_js')
  })

  it('keeps using MapLibre for placeholder and fallback settings even if AMap is loaded', () => {
    window.AMap = { Map: vi.fn() }
    for (const render_mode of ['placeholder', 'fallback']) {
      maplibreMocks.Map.mockClear()
      createMapAdapter(options({ ...nativeAmap, adapter_kind: 'maplibre_raster', render_mode }))
      expect(maplibreMocks.Map).toHaveBeenCalledTimes(1)
    }
  })
})
