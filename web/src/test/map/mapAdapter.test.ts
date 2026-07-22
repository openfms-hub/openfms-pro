import { describe, expect, it, vi } from 'vitest'

const maplibreMocks = vi.hoisted(() => {
  const mapMock = {
    addControl: vi.fn(),
    on: vi.fn(),
    fitBounds: vi.fn(),
    remove: vi.fn(),
  }
  return {
    mapMock,
    Map: vi.fn(() => mapMock),
    NavigationControl: vi.fn(),
    Marker: vi.fn(),
    Popup: vi.fn(),
    LngLatBounds: vi.fn(),
  }
})

vi.mock('maplibre-gl', () => ({
  default: maplibreMocks,
  Map: maplibreMocks.Map,
  NavigationControl: maplibreMocks.NavigationControl,
  Marker: maplibreMocks.Marker,
  Popup: maplibreMocks.Popup,
  LngLatBounds: maplibreMocks.LngLatBounds,
}))

import { createMapAdapter, normalizeMapSettings } from '../../map/adapterFactory'
import type { MapSettings } from '../../types'

describe('MapAdapter', () => {
  it('normalizes placeholder settings and exposes capabilities', () => {
    const settings: MapSettings = {
      provider: 'amap',
      tile_url_template: '',
      display_coord_system: 'gcj02',
      attribution: '',
      requires_coordinate_correction: true,
      adapter_kind: 'maplibre_raster',
      render_mode: 'placeholder',
    }
    const normalized = normalizeMapSettings(settings)
    const container = document.createElement('div')
    const adapter = createMapAdapter({ container, settings: normalized, center: { lng: 121.47, lat: 31.23 }, zoom: 12 })
    const capabilities = adapter.getCapabilities()

    expect(normalized.tile_url_template).toContain('openstreetmap')
    expect(capabilities.supportsMarkers).toBe(true)
    expect(capabilities.supportsPolylines).toBe(true)
    expect(capabilities.supportsPolygons).toBe(true)
    expect(capabilities.coordinateCorrectionHint).toBe('gcj02')
  })
})
