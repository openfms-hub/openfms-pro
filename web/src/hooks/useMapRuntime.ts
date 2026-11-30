import { useEffect, useMemo, useState } from 'react'
import { resolveMapRuntime, type MapRuntime } from '../map/mapRuntime'
import type { MapSettings } from '../types'

// Resolves the map runtime (SDK load or OSM fallback) for the given settings.
//
// runtime is null until the current settings have been resolved, so a page can wait for it
// before creating a map and never builds one from a previous settings object.
// displaySettings is what the page banner should describe: the resolved settings once known.
// While an SDK is still loading it hides the backend's placeholder warning, which would
// otherwise flash on screen for a provider that is about to render natively.
export function useMapRuntime(settings: MapSettings): { runtime: MapRuntime | null; displaySettings: MapSettings } {
  const [resolved, setResolved] = useState<{ input: MapSettings; runtime: MapRuntime } | null>(null)

  useEffect(() => {
    let cancelled = false
    resolveMapRuntime(settings).then(runtime => {
      if (!cancelled) setResolved({ input: settings, runtime })
    })
    return () => { cancelled = true }
  }, [settings])

  const runtime = resolved && resolved.input === settings ? resolved.runtime : null
  const displaySettings = useMemo<MapSettings>(() => {
    if (runtime) return runtime.settings
    if (settings.sdk) return { ...settings, render_mode: 'native', runtime_warning: undefined }
    return settings
  }, [runtime, settings])

  return { runtime, displaySettings }
}
