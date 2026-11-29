import type { MapSDKConfig, MapSettings } from '../types'
import { FALLBACK_RASTER_MAP_SETTINGS } from './osmFallback'
import { DEFAULT_SDK_TIMEOUT_MS, SdkLoadError, loadScriptOnce } from './sdkLoader'

declare global {
  interface Window {
    AMap?: unknown
    _AMapSecurityConfig?: { serviceHost?: string; securityJsCode?: string }
  }
}

// i18n keys, shown through the existing runtime_warning banner.
export const MAP_FALLBACK_REASONS = {
  sdkLoadFailed: 'map_provider.sdk_load_failed',
  sdkTimeout: 'map_provider.sdk_timeout',
  sdkConfigMissing: 'map_provider.sdk_config_missing',
  adapterUnavailable: 'map_provider.adapter_unavailable',
} as const

export type MapRuntime = {
  settings: MapSettings
  fallbackReason?: string
}

export type ResolveMapRuntimeOptions = {
  timeoutMs?: number
}

const SDK_KIND_AMAP = 'amap_js'

function fallbackRuntime(settings: MapSettings, reason: string): MapRuntime {
  return {
    // The sdk object (browser key, proxy token) is dropped so nothing downstream can use it.
    settings: {
      ...FALLBACK_RASTER_MAP_SETTINGS,
      provider: settings.provider,
      display_coord_system: settings.display_coord_system,
      adapter_kind: 'maplibre_raster',
      render_mode: 'fallback',
      runtime_warning: reason,
    },
    fallbackReason: reason,
  }
}

function loadFailureReason(error: unknown): string {
  if (error instanceof SdkLoadError && error.reason === 'timeout') return MAP_FALLBACK_REASONS.sdkTimeout
  return MAP_FALLBACK_REASONS.sdkLoadFailed
}

async function loadAmap(sdk: MapSDKConfig, timeoutMs: number): Promise<string | null> {
  if (!sdk.key || !sdk.service_host) return MAP_FALLBACK_REASONS.sdkConfigMissing

  // AMap reads this when the script loads, so it must be set first. Only serviceHost is
  // set: the security code stays on the server and is appended by the proxy.
  window._AMapSecurityConfig = { serviceHost: new URL(sdk.service_host, window.location.origin).toString() }
  const url = `https://webapi.amap.com/maps?v=${encodeURIComponent(sdk.version || '2.0')}&key=${encodeURIComponent(sdk.key)}`
  try {
    await loadScriptOnce(url, timeoutMs)
  } catch (error) {
    return loadFailureReason(error)
  }
  return window.AMap ? null : MAP_FALLBACK_REASONS.sdkLoadFailed
}

// Loads the browser SDK the settings ask for before any adapter is created.
// Settings without an sdk object (OSM, or credentials missing) are returned unchanged.
// Any failure resolves to OSM settings plus a fallbackReason; it never rejects.
//
// Not covered: an invalid key. Its failure shows up after the script loads, in SDK
// callbacks that differ per vendor, and has not been verified with a real key.
export async function resolveMapRuntime(settings: MapSettings, options: ResolveMapRuntimeOptions = {}): Promise<MapRuntime> {
  const sdk = settings.sdk
  if (!sdk) return { settings }

  const timeoutMs = options.timeoutMs ?? DEFAULT_SDK_TIMEOUT_MS
  let reason: string | null
  switch (sdk.kind) {
    case SDK_KIND_AMAP:
      reason = await loadAmap(sdk, timeoutMs)
      break
    default:
      reason = MAP_FALLBACK_REASONS.adapterUnavailable
  }
  if (reason) return fallbackRuntime(settings, reason)

  // The backend keeps render_mode=placeholder, so the loaded SDK decides native rendering.
  return {
    settings: { ...settings, adapter_kind: sdk.kind, render_mode: 'native', runtime_warning: undefined },
  }
}
