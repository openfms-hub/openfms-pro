import type { MapProvider } from '../types'

export function canSelectMapProvider(provider: MapProvider) {
  return provider.enabled && provider.renderable && (!provider.credential_required || provider.credential_status === 'configured')
}

export function getCoordinateWarning(provider?: MapProvider | null) {
  if (!provider) return ''
  return provider.requires_coordinate_correction ? 'map_settings.coordinate_warning' : ''
}
