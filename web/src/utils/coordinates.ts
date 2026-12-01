import type { GeoJSONPoint, GeoPosition } from '../types'
import { convertCoordinates, isKnownCoordSystem } from './coordTransform'

export type DisplayPointSource = 'display' | 'raw' | 'converted'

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
  if (pointMatchesCoordSystem(input.display_position, displayCoordSystem)) {
    return { point: input.display_position, source: 'display' }
  }
  if (pointMatchesCoordSystem(input.position, displayCoordSystem)) {
    return { point: input.position, source: 'raw' }
  }

  const converted = convertPoint(input.position, displayCoordSystem) ?? convertPoint(input.display_position, displayCoordSystem)
  return converted ? { point: converted, source: 'converted' } : null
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
