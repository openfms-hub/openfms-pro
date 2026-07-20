import type { MapSettings } from '../types'
import { FALLBACK_RASTER_MAP_SETTINGS, createMapLibreAdapter } from './mapLibreAdapter'
import type { MapAdapter, MapAdapterOptions } from './types'

export function normalizeMapSettings(settings: MapSettings): MapSettings {
  if (settings.render_mode !== 'placeholder') return settings
  return {
    ...settings,
    tile_url_template: settings.tile_url_template || FALLBACK_RASTER_MAP_SETTINGS.tile_url_template,
    attribution: settings.attribution || FALLBACK_RASTER_MAP_SETTINGS.attribution,
  }
}

export function createMapAdapter(options: MapAdapterOptions): MapAdapter {
  const settings = normalizeMapSettings(options.settings)
  return createMapLibreAdapter({ ...options, settings })
}
