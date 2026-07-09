import { describe, expect, it } from 'vitest'
import { canSelectMapProvider, getCoordinateWarning } from '../../utils/mapProviders'
import type { MapProvider } from '../../types'

const osm: MapProvider = {
  id: 'provider-osm',
  code: 'osm',
  name: 'OpenStreetMap',
  provider_type: 'tile',
  enabled: true,
  is_default: true,
  style_url: null,
  tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
  display_coord_system: 'wgs84',
  attribution: 'OpenStreetMap contributors',
  requires_coordinate_correction: false,
  metadata: {},
}

describe('mapProviders', () => {
  it('allows renderable enabled providers to be selected', () => {
    expect(canSelectMapProvider(osm)).toBe(true)
  })

  it('blocks disabled or unrenderable providers', () => {
    expect(canSelectMapProvider({ ...osm, enabled: false })).toBe(false)
    expect(canSelectMapProvider({ ...osm, tile_url_template: '', style_url: null })).toBe(false)
  })

  it('warns when provider needs corrected coordinates', () => {
    expect(getCoordinateWarning({ ...osm, code: 'amap', display_coord_system: 'gcj02', requires_coordinate_correction: true })).toBe('map_settings.coordinate_warning')
    expect(getCoordinateWarning(osm)).toBe('')
  })
})
