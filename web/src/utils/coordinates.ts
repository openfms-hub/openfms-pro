import type { GeoJSONPoint, GeoPosition } from '../types'
import { convertCoordinates, isKnownCoordSystem } from './coordTransform'

export type DisplayPointSource = 'display' | 'raw' | 'converted'

const warnedInvalidPoints = new WeakSet<GeoJSONPoint>()

// Coordinate system pages use for the points they hand to a MapAdapter. Always WGS84: each
// adapter converts to its own map's system internally (AMap draws GCJ-02, OSM stays WGS84),
// so converting here as well would shift points twice. display_coord_system stays an
// informational field on the settings pages.
export function getDrawCoordSystem(): string {
  return 'wgs84'
}

export function geoPositionToPoint(position?: GeoPosition | null): GeoJSONPoint | null {
  if (!position) return null
  return {
    type: 'Point',
    coordinates: [position.longitude, position.latitude],
    coord_system: position.coord_system,
  }
}

// Pick the point to draw for the active map provider.
//   1. display_position when it already uses the provider's coordinate system
//   2. the raw position when it already uses that system (e.g. WGS84 on OSM/Google)
//   3. otherwise convert the raw position (WGS84 from devices) into the display system
// Returns null only when no usable point exists or a coordinate system is unknown.
export function selectDisplayPoint(input: {
  position?: GeoJSONPoint | null
  display_position?: GeoJSONPoint | null
  displayCoordSystem: string
}): { point: GeoJSONPoint; source: DisplayPointSource } | null {
  const displayCoordSystem = input.displayCoordSystem || 'wgs84'
  // Reject bad inputs before either matching or transforming them. In particular, never
  // allow an invalid raw position to become a valid-looking converted coordinate.
  const position = validPoint(input.position) ? input.position : null
  const displayPosition = validPoint(input.display_position) ? input.display_position : null
  for (const invalid of [input.position && !position ? input.position : null, input.display_position && !displayPosition ? input.display_position : null]) {
    if (invalid && !warnedInvalidPoints.has(invalid)) {
      warnedInvalidPoints.add(invalid)
      console.warn('[map] Ignored out-of-range or non-finite coordinates')
    }
  }
  if (pointMatchesCoordSystem(displayPosition, displayCoordSystem)) {
    return { point: displayPosition, source: 'display' }
  }
  if (pointMatchesCoordSystem(position, displayCoordSystem)) {
    return { point: position, source: 'raw' }
  }

  const converted = convertPoint(position, displayCoordSystem) ?? convertPoint(displayPosition, displayCoordSystem)
  return converted ? { point: converted, source: 'converted' } : null
}

function validPoint(point: GeoJSONPoint | null | undefined): point is GeoJSONPoint {
  if (!point || !Array.isArray(point.coordinates) || point.coordinates.length !== 2) return false
  const [lng, lat] = point.coordinates
  return typeof lng === 'number' && Number.isFinite(lng) && lng >= -180 && lng <= 180
    && typeof lat === 'number' && Number.isFinite(lat) && lat >= -90 && lat <= 90
}

function convertPoint(point: GeoJSONPoint | null | undefined, displayCoordSystem: string): GeoJSONPoint | null {
  if (!point) return null
  const from = point.coord_system || 'wgs84'
  if (!isKnownCoordSystem(from) || !isKnownCoordSystem(displayCoordSystem)) return null
  return {
    type: 'Point',
    coordinates: convertCoordinates(point.coordinates, from, displayCoordSystem),
    coord_system: displayCoordSystem,
  }
}

function pointMatchesCoordSystem(
  point: GeoJSONPoint | null | undefined,
  displayCoordSystem: string,
): point is GeoJSONPoint {
  if (!point) return false
  return (point.coord_system || 'wgs84') === displayCoordSystem
}
