import { renderHook, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { MapSettings } from '../../types'

const resolveMock = vi.hoisted(() => vi.fn())
vi.mock('../../map/mapRuntime', () => ({ resolveMapRuntime: resolveMock }))

import { useMapRuntime } from '../../hooks/useMapRuntime'

function settings(provider: string, extra: Partial<MapSettings> = {}): MapSettings {
  return {
    provider,
    tile_url_template: '',
    display_coord_system: 'wgs84',
    attribution: '',
    requires_coordinate_correction: false,
    render_mode: 'placeholder',
    runtime_warning: 'map_provider.placeholder_rendering',
    ...extra,
  }
}

function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>(res => { resolve = res })
  return { promise, resolve }
}

describe('useMapRuntime', () => {
  it('returns null until the settings are resolved, then the runtime', async () => {
    const input = settings('osm')
    const pending = deferred<{ settings: MapSettings }>()
    resolveMock.mockReturnValueOnce(pending.promise)

    const { result } = renderHook(() => useMapRuntime(input))
    expect(result.current.runtime).toBeNull()

    const runtime = { settings: input }
    pending.resolve(runtime)
    await waitFor(() => expect(result.current.runtime).toBe(runtime))
  })

  it('never exposes a runtime resolved for older settings', async () => {
    const first = settings('amap')
    const second = settings('osm')
    const firstPending = deferred<{ settings: MapSettings }>()
    const secondRuntime = { settings: second }
    resolveMock.mockReturnValueOnce(firstPending.promise).mockResolvedValueOnce(secondRuntime)

    const { result, rerender } = renderHook(({ s }) => useMapRuntime(s), { initialProps: { s: first } })
    rerender({ s: second })
    await waitFor(() => expect(result.current.runtime).toBe(secondRuntime))

    // The slow first resolution finishes late and must be ignored.
    firstPending.resolve({ settings: first })
    await Promise.resolve()
    expect(result.current.runtime).toBe(secondRuntime)
  })

  it('drops the runtime while new settings are still resolving', async () => {
    const first = settings('osm')
    const second = settings('osm')
    const secondPending = deferred<{ settings: MapSettings }>()
    const firstRuntime = { settings: first }
    resolveMock.mockResolvedValueOnce(firstRuntime).mockReturnValueOnce(secondPending.promise)

    const { result, rerender } = renderHook(({ s }) => useMapRuntime(s), { initialProps: { s: first } })
    await waitFor(() => expect(result.current.runtime).toBe(firstRuntime))

    rerender({ s: second })
    expect(result.current.runtime).toBeNull()
  })

  it('hides the placeholder warning while an SDK is still loading, and shows the resolved settings after', async () => {
    const withSdk = settings('amap', { sdk: { kind: 'amap_js', key: 'K', service_host: '/api/map-proxy/amap/T' } })
    const pending = deferred<{ settings: MapSettings; fallbackReason?: string }>()
    resolveMock.mockReturnValueOnce(pending.promise)

    const { result } = renderHook(() => useMapRuntime(withSdk))
    expect(result.current.displaySettings.render_mode).toBe('native')
    expect(result.current.displaySettings.runtime_warning).toBeUndefined()

    const fallback = settings('amap', { render_mode: 'fallback', runtime_warning: 'map_provider.sdk_timeout' })
    pending.resolve({ settings: fallback, fallbackReason: 'map_provider.sdk_timeout' })
    await waitFor(() => expect(result.current.displaySettings).toBe(fallback))
  })

  it('leaves settings without an sdk untouched while resolving', () => {
    const plain = settings('osm')
    resolveMock.mockReturnValueOnce(new Promise(() => {}))
    const { result } = renderHook(() => useMapRuntime(plain))
    expect(result.current.displaySettings).toBe(plain)
  })
})
