import { describe, expect, it } from 'vitest'
import { getDrawCoordSystem, selectDisplayPoint } from '../../utils/coordinates'
import type { GeoJSONPoint } from '../../types'
import { wgs84ToBd09, wgs84ToGcj02 } from '../../utils/coordTransform'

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

  it('converts raw WGS84 into the provider coordinate system instead of dropping the point', () => {
    const gcj = selectDisplayPoint({ position: raw, display_position: null, displayCoordSystem: 'gcj02' })
    expect(gcj?.source).toBe('converted')
    expect(gcj?.point.coord_system).toBe('gcj02')
    expect(gcj?.point.coordinates).toEqual(wgs84ToGcj02(raw.coordinates[0], raw.coordinates[1]))
    expect(gcj?.point.coordinates).not.toEqual(raw.coordinates)

    const bd = selectDisplayPoint({ position: raw, display_position: null, displayCoordSystem: 'bd09' })
    expect(bd?.source).toBe('converted')
    expect(bd?.point.coord_system).toBe('bd09')
    expect(bd?.point.coordinates).toEqual(wgs84ToBd09(raw.coordinates[0], raw.coordinates[1]))
  })

  it('treats a position without coord_system as WGS84', () => {
    const result = selectDisplayPoint({
      position: { type: 'Point', coordinates: [121.4737, 31.2304] },
      display_position: null,
      displayCoordSystem: 'gcj02',
    })
    expect(result?.source).toBe('converted')
  })

  it('returns null when no point exists or a coordinate system is unknown', () => {
    expect(selectDisplayPoint({ position: null, display_position: null, displayCoordSystem: 'gcj02' })).toBeNull()
    expect(selectDisplayPoint({
      position: { type: 'Point', coordinates: [121.4737, 31.2304], coord_system: 'cgcs2000' },
      display_position: null,
      displayCoordSystem: 'gcj02',
    })).toBeNull()
  })

  it('does not shift points outside China when converting to GCJ-02', () => {
    const london: GeoJSONPoint = { type: 'Point', coordinates: [-0.1276, 51.5072], coord_system: 'wgs84' }
    const result = selectDisplayPoint({ position: london, display_position: null, displayCoordSystem: 'gcj02' })
    expect(result?.point.coordinates).toEqual(london.coordinates)
  })

  it('rejects invalid coordinates in both raw and display points, but falls back to a valid raw point', () => {
    const bad = (coordinates: unknown): GeoJSONPoint => ({ type: 'Point', coordinates: coordinates as [number, number], coord_system: 'wgs84' })
    for (const coordinates of [[4220.98, 31], [121, 91], [-181, 0], [0, -91], [NaN, 0], [Infinity, 0], [0, -Infinity], [null, 31], [121, null], [121], []]) {
      expect(selectDisplayPoint({ position: bad(coordinates), displayCoordSystem: 'wgs84' })).toBeNull()
      expect(selectDisplayPoint({ position: bad(coordinates), displayCoordSystem: 'gcj02' })).toBeNull()
      expect(selectDisplayPoint({ position: raw, display_position: bad(coordinates), displayCoordSystem: 'wgs84' }))
        .toEqual({ point: raw, source: 'raw' })
    }
    expect(selectDisplayPoint({ position: null, display_position: null, displayCoordSystem: 'wgs84' })).toBeNull()
  })

  it('accepts inclusive coordinate boundaries without changing them', () => {
    for (const lng of [-180, 180]) {
      for (const lat of [-90, 90]) {
        const point: GeoJSONPoint = { type: 'Point', coordinates: [lng, lat], coord_system: 'wgs84' }
        expect(selectDisplayPoint({ position: point, displayCoordSystem: 'wgs84' }))
          .toEqual({ point, source: 'raw' })
      }
    }
  })

  it('always hands WGS84 to the map adapters, which convert to their own system internally', () => {
    expect(getDrawCoordSystem()).toBe('wgs84')
  })
})
