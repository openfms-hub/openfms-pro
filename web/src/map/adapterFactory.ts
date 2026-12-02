import type { MapSettings } from '../types'
import { AMAP_ADAPTER_KIND, createAmapAdapter } from './amapAdapter'
import type { AMapNamespace } from './amapTypes'
import { BMAP_ADAPTER_KIND, createBmapAdapter } from './bmapAdapter'
import type { BMapNamespace } from './bmapTypes'
import { GOOGLE_ADAPTER_KIND, createGoogleAdapter } from './googleAdapter'
import type { GoogleNamespace } from './googleTypes'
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

// Stays synchronous: the SDK was already loaded by resolveMapRuntime. If the settings ask for
// a native SDK that is not on the page, the OSM raster map is used rather than throwing.
export function createMapAdapter(options: MapAdapterOptions): MapAdapter {
  const { settings } = options
  if (settings.adapter_kind === AMAP_ADAPTER_KIND && settings.render_mode === 'native') {
    const amap = window.AMap as AMapNamespace | undefined
    if (amap?.Map) return createAmapAdapter(options, amap)
    // The SDK is not on the page: draw on OSM and report it as a fallback, not as a native adapter.
    return createMapLibreAdapter({
      ...options,
      settings: {
        ...FALLBACK_RASTER_MAP_SETTINGS,
        provider: settings.provider,
        display_coord_system: settings.display_coord_system,
        adapter_kind: 'maplibre_raster',
        render_mode: 'fallback',
      },
    })
  }
  if (settings.adapter_kind === BMAP_ADAPTER_KIND && settings.render_mode === 'native') {
    const bmap = window.BMapGL as BMapNamespace | undefined
    if (bmap?.Map) return createBmapAdapter(options, bmap)
    return createMapLibreAdapter({
      ...options,
      settings: { ...FALLBACK_RASTER_MAP_SETTINGS, provider: settings.provider, display_coord_system: settings.display_coord_system, adapter_kind: 'maplibre_raster', render_mode: 'fallback' },
    })
  }
  if (settings.adapter_kind === GOOGLE_ADAPTER_KIND && settings.render_mode === 'native') {
    const googleMaps = window.google?.maps as GoogleNamespace | undefined
    if (googleMaps?.Map) return createGoogleAdapter(options, googleMaps)
    return createMapLibreAdapter({
      ...options,
      settings: { ...FALLBACK_RASTER_MAP_SETTINGS, provider: settings.provider, display_coord_system: settings.display_coord_system, adapter_kind: 'maplibre_raster', render_mode: 'fallback' },
    })
  }
  return createMapLibreAdapter({ ...options, settings: normalizeMapSettings(settings) })
}
