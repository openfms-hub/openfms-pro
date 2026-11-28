import { describe, expect, it } from 'vitest'
import {
  bd09ToGcj02,
  bd09ToWgs84,
  convertCoordinates,
  gcj02ToBd09,
  gcj02ToWgs84,
  outOfChina,
  wgs84ToBd09,
  wgs84ToGcj02,
} from '../../utils/coordTransform'

// Great-circle distance in metres.
function distanceM(a: [number, number], b: [number, number]) {
  const rad = Math.PI / 180
  const dLat = (b[1] - a[1]) * rad
  const dLng = (b[0] - a[0]) * rad
  const h = Math.sin(dLat / 2) ** 2 + Math.cos(a[1] * rad) * Math.cos(b[1] * rad) * Math.sin(dLng / 2) ** 2
  return 2 * 6371000 * Math.asin(Math.sqrt(h))
}

// Representative mainland China points (WGS84 lng, lat).
const CITIES: Record<string, [number, number]> = {
  shanghai: [121.4737, 31.2304],
  beijing: [116.3913, 39.9075],
  guangzhou: [113.2644, 23.1291],
  chengdu: [104.0665, 30.5728],
  urumqi: [87.6168, 43.8256],
}

// NOTE: these are property tests (offset magnitude, round-trip, out-of-China no-op), not
// comparisons against official provider coordinates. They catch formula regressions but do
// not prove agreement with AMap/Baidu base maps; that needs a real-key browser check.
describe('coordTransform', () => {
  it('shifts WGS84 to GCJ-02 by a few hundred metres inside China', () => {
    for (const [name, point] of Object.entries(CITIES)) {
      const shifted = wgs84ToGcj02(point[0], point[1])
      const offset = distanceM(point, shifted)
      expect(offset, name).toBeGreaterThan(50)
      expect(offset, name).toBeLessThan(800)
    }
  })

  it('round-trips WGS84 -> GCJ-02 -> WGS84 within half a metre', () => {
    for (const [name, point] of Object.entries(CITIES)) {
      const back = gcj02ToWgs84(...wgs84ToGcj02(point[0], point[1]))
      expect(distanceM(point, back), name).toBeLessThan(0.5)
    }
  })

  it('round-trips GCJ-02 -> BD-09 -> GCJ-02 within two metres', () => {
    for (const [name, point] of Object.entries(CITIES)) {
      const gcj = wgs84ToGcj02(point[0], point[1])
      const back = bd09ToGcj02(...gcj02ToBd09(gcj[0], gcj[1]))
      expect(distanceM(gcj, back), name).toBeLessThan(2)
    }
  })

  it('round-trips WGS84 -> BD-09 -> WGS84 within two metres', () => {
    for (const [name, point] of Object.entries(CITIES)) {
      const back = bd09ToWgs84(...wgs84ToBd09(point[0], point[1]))
      expect(distanceM(point, back), name).toBeLessThan(2)
    }
  })

  it('BD-09 is shifted further from WGS84 than GCJ-02 is', () => {
    const [lng, lat] = CITIES.shanghai
    expect(distanceM([lng, lat], wgs84ToBd09(lng, lat))).toBeGreaterThan(distanceM([lng, lat], wgs84ToGcj02(lng, lat)))
  })

  it('does not shift GCJ-02 outside China', () => {
    const outside: Array<[number, number]> = [
      [-0.1276, 51.5072], // London
      [-74.006, 40.7128], // New York
      [139.6917, 35.6895], // Tokyo
    ]
    for (const point of outside) {
      expect(outOfChina(point[0], point[1])).toBe(true)
      expect(wgs84ToGcj02(point[0], point[1])).toEqual(point)
      expect(gcj02ToWgs84(point[0], point[1])).toEqual(point)
    }
  })

  it('convertCoordinates is the identity for the same system and routes through GCJ-02', () => {
    const point = CITIES.shanghai
    expect(convertCoordinates(point, 'wgs84', 'wgs84')).toEqual(point)
    expect(convertCoordinates(point, 'wgs84', 'gcj02')).toEqual(wgs84ToGcj02(point[0], point[1]))
    expect(convertCoordinates(point, 'wgs84', 'bd09')).toEqual(wgs84ToBd09(point[0], point[1]))
    const gcj = wgs84ToGcj02(point[0], point[1])
    expect(convertCoordinates(gcj, 'gcj02', 'bd09')).toEqual(gcj02ToBd09(gcj[0], gcj[1]))
  })
})
