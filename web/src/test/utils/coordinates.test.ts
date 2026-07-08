import { describe, expect, it } from 'vitest'
import { selectDisplayPoint } from '../../utils/coordinates'
import type { GeoJSONPoint } from '../../types'

describe('coordinates', () => {
  const raw: GeoJSONPoint = { type: 'Point', coordinates: [121.4737, 31.2304], coord_system: 'wgs84' }
  const display: GeoJSONPoint = { type: 'Point', coordinates: [121.478, 31.229], coord_system: 'gcj02' }

  it('prefers display_position when it matches the map display coordinate system', () => {
    expect(selectDisplayPoint({
      position: raw,
      display_position: display,
      displayCoordSystem: 'gcj02',
    })).toEqual({ point: display, source: 'display' })
  })

  it('uses raw WGS84 position for WGS84 map display', () => {
    expect(selectDisplayPoint({
      position: raw,
      display_position: display,
      displayCoordSystem: 'wgs84',
    })).toEqual({ point: raw, source: 'raw' })
  })

  it('does not silently draw mismatched raw coordinates for China map providers', () => {
    expect(selectDisplayPoint({
      position: raw,
      display_position: null,
      displayCoordSystem: 'gcj02',
    })).toBeNull()
  })
})
