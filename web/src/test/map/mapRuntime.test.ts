import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { MAP_FALLBACK_REASONS, resetMapRuntimeForTests, resolveMapRuntime } from '../../map/mapRuntime'
import { resetSdkLoaderForTests } from '../../map/sdkLoader'
import type { MapSettings } from '../../types'

const amapSettings: MapSettings = {
  provider: 'amap',
  tile_url_template: '',
  display_coord_system: 'gcj02',
  attribution: '',
  requires_coordinate_correction: true,
  adapter_kind: 'maplibre_raster',
  render_mode: 'placeholder',
  runtime_warning: 'map_provider.placeholder_rendering',
  sdk: { kind: 'amap_js', key: 'BROWSER-KEY', version: '2.0', service_host: '/_AMapService/TOKEN' },
}

let appended: HTMLScriptElement[]

function fire(script: HTMLScriptElement, type: 'load' | 'error') {
  script.dispatchEvent(new Event(type))
}

beforeEach(() => {
  appended = []
  resetSdkLoaderForTests()
  resetMapRuntimeForTests()
  delete window.AMap
  delete window.BMapGL
  delete window._AMapSecurityConfig
  delete window.google
  delete window.__openfmsGoogleReady
  // jsdom never fetches scripts, so capture them and fire load/error by hand.
  vi.spyOn(document.head, 'appendChild').mockImplementation(((node: Node) => {
    appended.push(node as HTMLScriptElement)
    return node
  }) as typeof document.head.appendChild)
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('resolveMapRuntime', () => {
  it('returns settings without an sdk unchanged and loads nothing', async () => {
    const settings: MapSettings = { ...amapSettings, sdk: undefined }
    const runtime = await resolveMapRuntime(settings)

    expect(runtime.settings).toBe(settings)
    expect(runtime.fallbackReason).toBeUndefined()
    expect(appended).toHaveLength(0)
  })

  it('loads the AMap SDK with the proxy serviceHost and never sets the security code', async () => {
    const pending = resolveMapRuntime(amapSettings)

    expect(appended).toHaveLength(1)
    const url = new URL(appended[0].src)
    expect(url.origin + url.pathname).toBe('https://webapi.amap.com/maps')
    expect(url.searchParams.get('v')).toBe('2.0')
    expect(url.searchParams.get('key')).toBe('BROWSER-KEY')
    expect(window._AMapSecurityConfig?.serviceHost).toBe(`${window.location.origin}/_AMapService/TOKEN`)
    // AMap's security mode alerts unless the first path segment is exactly _AMapService.
    expect(new URL(window._AMapSecurityConfig?.serviceHost ?? '').pathname.split('/')[1]).toBe('_AMapService')
    expect(window._AMapSecurityConfig?.securityJsCode).toBeUndefined()

    window.AMap = {}
    fire(appended[0], 'load')
    const runtime = await pending

    expect(runtime.fallbackReason).toBeUndefined()
    expect(runtime.settings.render_mode).toBe('native')
    expect(runtime.settings.adapter_kind).toBe('amap_js')
    expect(runtime.settings.runtime_warning).toBeUndefined()
    expect(runtime.settings.sdk?.kind).toBe('amap_js')
  })

  it('loads a given SDK script only once per page', async () => {
    const first = resolveMapRuntime(amapSettings)
    const second = resolveMapRuntime(amapSettings)
    expect(appended).toHaveLength(1)

    window.AMap = {}
    fire(appended[0], 'load')
    await Promise.all([first, second])
    await resolveMapRuntime(amapSettings)
    expect(appended).toHaveLength(1)
  })

  it('falls back to OSM when the script fails to load, and can retry afterwards', async () => {
    const pending = resolveMapRuntime(amapSettings)
    fire(appended[0], 'error')
    const runtime = await pending

    expect(runtime.fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkLoadFailed)
    expect(runtime.settings.runtime_warning).toBe(MAP_FALLBACK_REASONS.sdkLoadFailed)
    expect(runtime.settings.render_mode).toBe('fallback')
    expect(runtime.settings.adapter_kind).toBe('maplibre_raster')
    expect(runtime.settings.provider).toBe('amap')
    expect(runtime.settings.tile_url_template).toContain('openstreetmap')
    expect(runtime.settings.sdk).toBeUndefined()
    expect(JSON.stringify(runtime.settings)).not.toContain('BROWSER-KEY')

    const retry = resolveMapRuntime(amapSettings)
    expect(appended).toHaveLength(2)
    window.AMap = {}
    fire(appended[1], 'load')
    expect((await retry).fallbackReason).toBeUndefined()
  })

  it('falls back with a timeout reason when the script never answers', async () => {
    vi.useFakeTimers()
    const pending = resolveMapRuntime(amapSettings, { timeoutMs: 10_000 })
    await vi.advanceTimersByTimeAsync(10_000)
    const runtime = await pending

    expect(runtime.fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkTimeout)
    expect(runtime.settings.render_mode).toBe('fallback')
  })

  it('falls back when the script loads but does not define AMap', async () => {
    const pending = resolveMapRuntime(amapSettings)
    fire(appended[0], 'load')
    const runtime = await pending

    expect(runtime.fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkLoadFailed)
  })

  it('falls back without loading anything when the key or proxy host is missing', async () => {
    for (const sdk of [
      { kind: 'amap_js', key: '', service_host: '/_AMapService/T' },
      { kind: 'amap_js', key: 'K' },
    ]) {
      const runtime = await resolveMapRuntime({ ...amapSettings, sdk })
      expect(runtime.fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkConfigMissing)
    }
    expect(appended).toHaveLength(0)
  })

  it('loads BMapGL once, with only the browser AK and GL coordinate mode', async () => {
    const settings = { ...amapSettings, provider: 'baidu', sdk: { kind: 'bmapgl', key: 'BROWSER-AK' } }
    const first = resolveMapRuntime(settings)
    const second = resolveMapRuntime(settings)
    expect(appended).toHaveLength(1)
    const url = new URL(appended[0].src)
    expect(url.origin + url.pathname).toBe('https://api.map.baidu.com/api')
    expect(url.searchParams.get('ak')).toBe('BROWSER-AK')
    expect(url.searchParams.get('type')).toBe('webgl')
    expect(url.searchParams.get('v')).toBe('1.0')
    expect(url.searchParams.get('callback')).toBe('__openfmsBmapReady')
    window.BMapGL = {}
    fire(appended[0], 'load')
    expect((await Promise.race([first, Promise.resolve({ fallbackReason: 'not-ready' })])).fallbackReason).toBe('not-ready')
    window.BMapGL.Map = class {}
    window.__openfmsBmapReady?.()
    await Promise.resolve()
    await Promise.resolve()
    expect((await first).settings.adapter_kind).toBe('bmapgl')
    expect((await second).settings.render_mode).toBe('native')
    expect(window.__openfmsBmapReady).toBeUndefined()
    await resolveMapRuntime(settings)
    expect(appended).toHaveLength(1)
  })

  it('does not treat an empty BMapGL as ready until callback, then times out if callback never fires', async () => {
    vi.useFakeTimers()
    const settings = { ...amapSettings, provider: 'baidu', sdk: { kind: 'bmapgl', key: 'AK' } }
    const pending = resolveMapRuntime(settings, { timeoutMs: 10 })
    window.BMapGL = {}
    fire(appended[0], 'load')
    await vi.advanceTimersByTimeAsync(10)
    expect((await pending).fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkTimeout)
    expect(window.__openfmsBmapReady).toBeUndefined()
  })

  it('falls back when the BMapGL callback fires without a Map constructor', async () => {
    const settings = { ...amapSettings, provider: 'baidu', sdk: { kind: 'bmapgl', key: 'AK' } }
    const pending = resolveMapRuntime(settings)
    fire(appended[0], 'load')
    window.BMapGL = {}
    window.__openfmsBmapReady?.()
    expect((await pending).fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkLoadFailed)
    expect(window.__openfmsBmapReady).toBeUndefined()
  })

  it('falls back on missing AK, load error, and timeout for BMapGL', async () => {
    const settings = { ...amapSettings, provider: 'baidu', sdk: { kind: 'bmapgl', key: '' } }
    expect((await resolveMapRuntime(settings)).fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkConfigMissing)
    const first = resolveMapRuntime({ ...settings, sdk: { kind: 'bmapgl', key: 'AK' } })
    expect(new URL(appended[0].src).searchParams.get('callback')).toBe('__openfmsBmapReady')
    fire(appended[0], 'error')
    expect((await first).fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkLoadFailed)
    expect(window.__openfmsBmapReady).toBeUndefined()
    vi.useFakeTimers()
    const second = resolveMapRuntime({ ...settings, sdk: { kind: 'bmapgl', key: 'AK' } }, { timeoutMs: 10 })
    await vi.advanceTimersByTimeAsync(10)
    expect((await second).fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkTimeout)
    expect(window.__openfmsBmapReady).toBeUndefined()
  })

  it('falls back for providers that have no browser adapter yet', async () => {
    for (const kind of ['mapbox_js']) {
      const runtime = await resolveMapRuntime({ ...amapSettings, provider: kind, sdk: { kind, key: 'K' } })
      expect(runtime.fallbackReason).toBe(MAP_FALLBACK_REASONS.adapterUnavailable)
      expect(runtime.settings.sdk).toBeUndefined()
    }
    expect(appended).toHaveLength(0)
  })

  it('loads Google Maps once with callback, requiring window.google.maps.Map', async () => {
    const settings = { ...amapSettings, provider: 'google', sdk: { kind: 'google_maps_js', key: 'BROWSER-GOOGLE-KEY' } }
    const first = resolveMapRuntime(settings)
    const second = resolveMapRuntime(settings)
    expect(appended).toHaveLength(1)
    const url = new URL(appended[0].src)
    expect(url.origin + url.pathname).toBe('https://maps.googleapis.com/maps/api/js')
    expect(url.searchParams.get('key')).toBe('BROWSER-GOOGLE-KEY')
    expect(url.searchParams.get('callback')).toBe('__openfmsGoogleReady')

    // The loader script finishing alone is not enough: the API callback must have run.
    fire(appended[0], 'load')
    await Promise.resolve()
    await Promise.resolve()
    expect((await Promise.race([first, Promise.resolve({ fallbackReason: 'not-ready' })])).fallbackReason).toBe('not-ready')

    window.google = { maps: { Map: class {} } }
    window.__openfmsGoogleReady?.()
    await Promise.resolve()
    await Promise.resolve()
    expect((await first).settings.adapter_kind).toBe('google_maps_js')
    expect((await second).settings.render_mode).toBe('native')
    expect(window.__openfmsGoogleReady).toBeUndefined()
    await resolveMapRuntime(settings)
    expect(appended).toHaveLength(1)
  })

  it('falls back when the Google callback fires without a Map constructor', async () => {
    const settings = { ...amapSettings, provider: 'google', sdk: { kind: 'google_maps_js', key: 'K' } }
    const pending = resolveMapRuntime(settings)
    fire(appended[0], 'load')
    window.google = {}
    window.__openfmsGoogleReady?.()
    expect((await pending).fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkLoadFailed)
    expect(window.__openfmsGoogleReady).toBeUndefined()
  })

  it('falls back on missing key, load error, and timeout for Google, cleaning up callback', async () => {
    const settings = { ...amapSettings, provider: 'google', sdk: { kind: 'google_maps_js', key: '' } }
    expect((await resolveMapRuntime(settings)).fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkConfigMissing)
    expect(appended).toHaveLength(0)

    const first = resolveMapRuntime({ ...settings, sdk: { kind: 'google_maps_js', key: 'K' } })
    expect(new URL(appended[0].src).searchParams.get('callback')).toBe('__openfmsGoogleReady')
    fire(appended[0], 'error')
    expect((await first).fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkLoadFailed)
    expect(window.__openfmsGoogleReady).toBeUndefined()

    vi.useFakeTimers()
    const second = resolveMapRuntime({ ...settings, sdk: { kind: 'google_maps_js', key: 'K' } }, { timeoutMs: 10 })
    await vi.advanceTimersByTimeAsync(10)
    expect((await second).fallbackReason).toBe(MAP_FALLBACK_REASONS.sdkTimeout)
    expect(window.__openfmsGoogleReady).toBeUndefined()
  })

  it('drops the sdk key from fallback settings when Google fails to load', async () => {
    const settings = { ...amapSettings, provider: 'google', sdk: { kind: 'google_maps_js', key: 'BROWSER-GOOGLE-KEY' } }
    const pending = resolveMapRuntime(settings)
    fire(appended[0], 'error')
    const runtime = await pending
    expect(runtime.settings.sdk).toBeUndefined()
    expect(runtime.settings.adapter_kind).toBe('maplibre_raster')
    expect(runtime.settings.render_mode).toBe('fallback')
    expect(JSON.stringify(runtime.settings)).not.toContain('BROWSER-GOOGLE-KEY')
  })
})
