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
  renderable: true,
  adapter_kind: 'maplibre_raster',
  render_mode: 'native',
  credential_required: false,
  credential_status: 'configured',
  credential_mask: {},
  public_config: {},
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
    expect(canSelectMapProvider({ ...osm, renderable: false, tile_url_template: '', style_url: null })).toBe(false)
    expect(canSelectMapProvider({ ...osm, credential_required: true, credential_status: 'not_configured' })).toBe(false)
  })

  it('allows configured placeholder providers to be selected', () => {
    expect(canSelectMapProvider({
      ...osm,
      code: 'amap',
      render_mode: 'placeholder',
      renderable: true,
      credential_required: true,
      credential_status: 'configured',
      tile_url_template: '',
      style_url: null,
    })).toBe(true)
  })

  it('warns when provider needs corrected coordinates', () => {
    expect(getCoordinateWarning({ ...osm, code: 'amap', display_coord_system: 'gcj02', requires_coordinate_correction: true })).toBe('map_settings.coordinate_warning')
    expect(getCoordinateWarning(osm)).toBe('')
  })
})
