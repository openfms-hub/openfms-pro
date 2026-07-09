import type { MapProvider } from '../types'

export function canSelectMapProvider(provider: MapProvider) {
  return provider.enabled && Boolean(provider.tile_url_template || provider.style_url)
}

export function getCoordinateWarning(provider?: MapProvider | null) {
  if (!provider) return ''
  return provider.requires_coordinate_correction ? 'map_settings.coordinate_warning' : ''
}
