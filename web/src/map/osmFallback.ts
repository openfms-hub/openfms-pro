import type { MapSettings } from '../types'

// Dependency-free so the runtime resolver can use it without pulling in maplibre-gl.
export const FALLBACK_RASTER_MAP_SETTINGS: MapSettings = {
  provider: 'osm',
  tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
  display_coord_system: 'wgs84',
  attribution: 'OpenStreetMap contributors',
  requires_coordinate_correction: false,
}
