import type { MapSDKConfig, MapSettings } from '../types'
import { FALLBACK_RASTER_MAP_SETTINGS } from './osmFallback'
import { DEFAULT_SDK_TIMEOUT_MS, SdkLoadError, forgetSdkScript, loadScriptOnce } from './sdkLoader'

declare global {
  interface Window {
    BMapGL?: { Map?: unknown }
    __openfmsBmapReady?: () => void
    AMap?: unknown
    _AMapSecurityConfig?: { serviceHost?: string; securityJsCode?: string }
    google?: { maps?: { Map?: unknown } }
    __openfmsGoogleReady?: () => void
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
const SDK_KIND_BMAP = 'bmapgl'
const SDK_KIND_GOOGLE = 'google_maps_js'
const bmapReadiness = new Map<string, { promise: Promise<void>; cancel: () => void }>()
const bmapReadyUrls = new Set<string>()
const googleReadiness = new Map<string, { promise: Promise<void>; cancel: () => void }>()
const googleReadyUrls = new Set<string>()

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

async function loadBmap(sdk: MapSDKConfig, timeoutMs: number): Promise<string | null> {
  if (!sdk.key) return MAP_FALLBACK_REASONS.sdkConfigMissing
  // JS API GL v1.0 uses the browser AK directly; service-side AKs are not valid here.
  // Without callback the loader response uses document.write(), which cannot bootstrap
  // the SDK when this URL is injected dynamically. The callback is the actual readiness
  // signal; the loader creates window.BMapGL before invoking it, so presence alone is not
  // sufficient.
  const callbackName = '__openfmsBmapReady'
  const url = `https://api.map.baidu.com/api?v=1.0&type=webgl&ak=${encodeURIComponent(sdk.key)}&callback=${callbackName}`
  if (bmapReadyUrls.has(url) && window.BMapGL?.Map) return null
  let readiness = bmapReadiness.get(url)
  if (!readiness) {
    let cancel = () => {}
    const promise = new Promise<void>((resolve, reject) => {
      const timer = window.setTimeout(() => reject(new SdkLoadError('timeout')), timeoutMs)
      cancel = () => window.clearTimeout(timer)
      window[callbackName] = () => {
        cancel()
        resolve()
      }
    })
    readiness = { promise, cancel }
    bmapReadiness.set(url, readiness)
  }
  let reason: string | null = null
  try {
    await Promise.all([loadScriptOnce(url, timeoutMs), readiness.promise])
    if (!window.BMapGL?.Map) reason = MAP_FALLBACK_REASONS.sdkLoadFailed
    else bmapReadyUrls.add(url)
  } catch (error) {
    reason = loadFailureReason(error)
  } finally {
    if (bmapReadiness.get(url) === readiness) {
      readiness.cancel()
      bmapReadiness.delete(url)
      delete window[callbackName]
      if (reason) forgetSdkScript(url)
    }
  }
  return reason
}

async function loadGoogle(sdk: MapSDKConfig, timeoutMs: number): Promise<string | null> {
  if (!sdk.key) return MAP_FALLBACK_REASONS.sdkConfigMissing
  // The Maps JavaScript API loader invokes the callback only after the API itself is ready, so
  // the callback is the actual readiness signal. window.google.maps.Map may not exist yet when the
  // <script> onload fires (the loader then fetches the API asynchronously), so presence of the
  // callback alone is not sufficient either: require both.
  const callbackName = '__openfmsGoogleReady'
  const url = `https://maps.googleapis.com/maps/api/js?key=${encodeURIComponent(sdk.key)}&callback=${callbackName}`
  if (googleReadyUrls.has(url) && window.google?.maps?.Map) return null
  let readiness = googleReadiness.get(url)
  if (!readiness) {
    let cancel = () => {}
    const promise = new Promise<void>((resolve, reject) => {
      const timer = window.setTimeout(() => reject(new SdkLoadError('timeout')), timeoutMs)
      cancel = () => window.clearTimeout(timer)
      window[callbackName] = () => {
        cancel()
        resolve()
      }
    })
    readiness = { promise, cancel }
    googleReadiness.set(url, readiness)
  }
  let reason: string | null = null
  try {
    await Promise.all([loadScriptOnce(url, timeoutMs), readiness.promise])
    if (!window.google?.maps?.Map) reason = MAP_FALLBACK_REASONS.sdkLoadFailed
    else googleReadyUrls.add(url)
  } catch (error) {
    reason = loadFailureReason(error)
  } finally {
    if (googleReadiness.get(url) === readiness) {
      readiness.cancel()
      googleReadiness.delete(url)
      delete window[callbackName]
      if (reason) forgetSdkScript(url)
    }
  }
  return reason
}

// Loads the browser SDK the settings ask for before any adapter is created.
// Settings without an sdk object (OSM, or credentials missing) are returned unchanged.
// Any failure resolves to OSM settings plus a fallbackReason; it never rejects.
//
// Not covered: an invalid key. Its failure shows up after the script loads, in SDK
// callbacks that differ per vendor, and has not been verified with a real key.
export function resetMapRuntimeForTests() {
  bmapReadiness.forEach(entry => entry.cancel())
  bmapReadiness.clear()
  bmapReadyUrls.clear()
  googleReadiness.forEach(entry => entry.cancel())
  googleReadiness.clear()
  googleReadyUrls.clear()
}

export async function resolveMapRuntime(settings: MapSettings, options: ResolveMapRuntimeOptions = {}): Promise<MapRuntime> {
  const sdk = settings.sdk
  if (!sdk) return { settings }

  const timeoutMs = options.timeoutMs ?? DEFAULT_SDK_TIMEOUT_MS
  let reason: string | null
  switch (sdk.kind) {
    case SDK_KIND_AMAP:
      reason = await loadAmap(sdk, timeoutMs)
      break
    case SDK_KIND_BMAP:
      reason = await loadBmap(sdk, timeoutMs)
      break
    case SDK_KIND_GOOGLE:
      reason = await loadGoogle(sdk, timeoutMs)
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
