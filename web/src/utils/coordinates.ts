import type { GeoJSONPoint, GeoPosition } from '../types'

export function geoPositionToPoint(position?: GeoPosition | null): GeoJSONPoint | null {
  if (!position) return null
  return {
    type: 'Point',
    coordinates: [position.longitude, position.latitude],
    coord_system: position.coord_system,
  }
}

export function selectDisplayPoint(input: {
  position?: GeoJSONPoint | null
  display_position?: GeoJSONPoint | null
  displayCoordSystem: string
}): { point: GeoJSONPoint; source: 'display' | 'raw' } | null {
  const displayCoordSystem = input.displayCoordSystem || 'wgs84'
  if (pointMatchesCoordSystem(input.display_position, displayCoordSystem)) {
    return { point: input.display_position, source: 'display' }
  }
  if (pointMatchesCoordSystem(input.position, displayCoordSystem)) {
    return { point: input.position, source: 'raw' }
  }
  return null
}

function pointMatchesCoordSystem(
  point: GeoJSONPoint | null | undefined,
  displayCoordSystem: string,
): point is GeoJSONPoint {
  if (!point) return false
  return (point.coord_system || 'wgs84') === displayCoordSystem
}
