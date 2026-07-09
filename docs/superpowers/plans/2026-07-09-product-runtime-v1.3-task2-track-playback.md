# Product Runtime v1.3 Task 2 Track Playback Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn the existing Track History page into a usable track playback workspace with a route map, playback controls, moving marker, current point summary, page tests, and one E2E flow for `沪A1002`.

**Architecture:** Keep the backend unchanged for Task 2. The Web continues to query `GET /api/assets/{id}/track`, normalizes returned points for the active display coordinate system, and drives playback through a small pure state helper plus focused React effects in `TrackHistory`. MapLibre is used only inside the page layer; playback state remains independently unit-testable.

**Tech Stack:** React 18, TypeScript, Vite, Vitest, Testing Library, MapLibre GL, Playwright.

---

## File Structure

- Create `web/src/utils/trackPlayback.ts`
  - Pure helpers for track display-point selection, playback state transitions, current-point calculation, and slider/speed handling.
- Create `web/src/test/utils/trackPlayback.test.ts`
  - Unit tests for the pure helper using TDD.
- Modify `web/src/types/index.ts`
  - Extend `AssetTrackPoint` with optional `ignition` and `quality` fields already documented in the v1.3 API contract.
- Modify `web/src/pages/TrackHistory.tsx`
  - Add MapLibre map rendering, route line, start/end markers, moving marker, current point summary, speed selector, play/pause/reset buttons, and timeline slider.
- Modify `web/src/test/pages/TrackHistory.test.tsx`
  - Mock MapLibre and verify query, playback controls, slider behavior, current point summary, and map container rendering.
- Modify `web/src/i18n/index.ts`
  - Add English and Chinese labels used by playback UI.
- Modify `web/src/App.css`
  - Add compact styles for the playback map, controls, summary, and timeline.
- Modify `web/e2e/08-track-and-alert-rules.spec.ts`
  - Extend the existing Track History flow to verify playback controls for the seeded asset `沪A1002`.

## Scope Guardrails

- Do not change backend handlers, repositories, migrations, or demo seed data in Task 2.
- Do not add stop detection, trip segmentation, export, charts, event markers, video linkage, or route planning.
- Do not introduce a new map provider abstraction; continue to use `/api/map-settings`.
- Do not introduce external services or background workers.
- Keep visual changes scoped to `TrackHistory`.

## Task 2.1: Playback Helper

**Files:**
- Create: `web/src/utils/trackPlayback.ts`
- Create: `web/src/test/utils/trackPlayback.test.ts`
- Modify: `web/src/types/index.ts`

- [ ] **Step 1: Write failing tests for display point normalization and initial state**

Create `web/src/test/utils/trackPlayback.test.ts` with:

```ts
import { describe, expect, it } from 'vitest'
import {
  DEFAULT_PLAYBACK_SPEED,
  buildPlaybackPoints,
  createInitialPlaybackState,
} from '../../utils/trackPlayback'
import type { AssetTrackPoint } from '../../types'

const points: AssetTrackPoint[] = [
  {
    ts: '2026-07-07T08:10:00Z',
    device_id: 'device-1',
    position: { type: 'Point', coordinates: [121.4737, 31.2304], coord_system: 'wgs84' },
    display_position: { type: 'Point', coordinates: [121.478, 31.229], coord_system: 'gcj02' },
    speed: 48.5,
    heading: 180,
    ignition: true,
    quality: { source: 'telemetry_observations', late: false },
  },
  {
    ts: '2026-07-07T08:20:00Z',
    device_id: 'device-1',
    position: { type: 'Point', coordinates: [121.481, 31.236], coord_system: 'wgs84' },
    speed: 32,
    heading: 90,
  },
]

describe('trackPlayback', () => {
  it('builds playback points using display coordinates when they match map settings', () => {
    const result = buildPlaybackPoints(points, 'gcj02')

    expect(result).toHaveLength(1)
    expect(result[0]).toMatchObject({
      index: 0,
      ts: '2026-07-07T08:10:00Z',
      device_id: 'device-1',
      coordinates: [121.478, 31.229],
      coord_system: 'gcj02',
      coordinate_source: 'display',
      speed: 48.5,
      heading: 180,
      ignition: true,
    })
  })

  it('creates a stopped initial state at the first point', () => {
    const state = createInitialPlaybackState(points.length)

    expect(state).toEqual({
      isPlaying: false,
      currentIndex: 0,
      speedMultiplier: DEFAULT_PLAYBACK_SPEED,
      pointCount: 2,
    })
  })
})
```

- [ ] **Step 2: Run helper tests and verify RED**

Run:

```bash
cd web && npm run test:unit -- src/test/utils/trackPlayback.test.ts
```

Expected: FAIL because `../../utils/trackPlayback` does not exist.

- [ ] **Step 3: Extend `AssetTrackPoint` type**

Modify `web/src/types/index.ts`:

```ts
export interface AssetTrackPoint {
  ts: string
  device_id: string
  position: GeoJSONPoint
  display_position?: GeoJSONPoint | null
  speed?: number
  heading?: number
  ignition?: boolean | null
  quality?: {
    source?: string
    late?: boolean
    [key: string]: any
  }
}
```

- [ ] **Step 4: Implement minimal helper**

Create `web/src/utils/trackPlayback.ts`:

```ts
import { selectDisplayPoint } from './coordinates'
import type { AssetTrackPoint } from '../types'

export const PLAYBACK_SPEEDS = [1, 2, 4, 8] as const
export const DEFAULT_PLAYBACK_SPEED = 1

export interface PlaybackPoint {
  index: number
  ts: string
  device_id: string
  coordinates: [number, number]
  coord_system?: string
  coordinate_source: 'display' | 'raw'
  speed?: number
  heading?: number
  ignition?: boolean | null
  quality?: AssetTrackPoint['quality']
}

export interface PlaybackState {
  isPlaying: boolean
  currentIndex: number
  speedMultiplier: number
  pointCount: number
}

export function buildPlaybackPoints(
  points: AssetTrackPoint[],
  displayCoordSystem: string,
): PlaybackPoint[] {
  return points.flatMap((point, index) => {
    const selected = selectDisplayPoint({
      position: point.position,
      display_position: point.display_position,
      displayCoordSystem,
    })
    if (!selected) return []
    return [{
      index,
      ts: point.ts,
      device_id: point.device_id,
      coordinates: selected.point.coordinates,
      coord_system: selected.point.coord_system,
      coordinate_source: selected.source,
      speed: point.speed,
      heading: point.heading,
      ignition: point.ignition,
      quality: point.quality,
    }]
  })
}

export function createInitialPlaybackState(pointCount: number): PlaybackState {
  return {
    isPlaying: false,
    currentIndex: 0,
    speedMultiplier: DEFAULT_PLAYBACK_SPEED,
    pointCount,
  }
}
```

- [ ] **Step 5: Run helper tests and verify GREEN**

Run:

```bash
cd web && npm run test:unit -- src/test/utils/trackPlayback.test.ts
```

Expected: PASS for the first two helper tests.

- [ ] **Step 6: Add failing tests for transitions**

Append to the same `describe` block:

```ts
  it('clamps slider movement and pauses at the final point', () => {
    expect(movePlaybackTo(createInitialPlaybackState(3), 2)).toMatchObject({
      currentIndex: 2,
      isPlaying: false,
    })
    expect(movePlaybackTo(createInitialPlaybackState(3), 99)).toMatchObject({
      currentIndex: 2,
      isPlaying: false,
    })
  })

  it('plays, pauses, resets, changes speed, and advances one point', () => {
    const initial = createInitialPlaybackState(3)
    const playing = playPlayback(initial)

    expect(playing.isPlaying).toBe(true)
    expect(pausePlayback(playing).isPlaying).toBe(false)
    expect(changePlaybackSpeed(playing, 4).speedMultiplier).toBe(4)
    expect(advancePlayback(playing)).toMatchObject({ currentIndex: 1, isPlaying: true })
    expect(advancePlayback({ ...playing, currentIndex: 2 })).toMatchObject({ currentIndex: 2, isPlaying: false })
    expect(resetPlayback({ ...playing, currentIndex: 2 })).toEqual(initial)
  })
```

Update the import:

```ts
import {
  DEFAULT_PLAYBACK_SPEED,
  advancePlayback,
  buildPlaybackPoints,
  changePlaybackSpeed,
  createInitialPlaybackState,
  movePlaybackTo,
  pausePlayback,
  playPlayback,
  resetPlayback,
} from '../../utils/trackPlayback'
```

- [ ] **Step 7: Run helper tests and verify RED**

Run:

```bash
cd web && npm run test:unit -- src/test/utils/trackPlayback.test.ts
```

Expected: FAIL because transition helpers are not exported.

- [ ] **Step 8: Implement transition helpers**

Append to `web/src/utils/trackPlayback.ts`:

```ts
function clampIndex(index: number, pointCount: number) {
  if (pointCount <= 0) return 0
  return Math.max(0, Math.min(index, pointCount - 1))
}

export function playPlayback(state: PlaybackState): PlaybackState {
  if (state.pointCount <= 1) return { ...state, isPlaying: false, currentIndex: 0 }
  if (state.currentIndex >= state.pointCount - 1) {
    return { ...state, isPlaying: true, currentIndex: 0 }
  }
  return { ...state, isPlaying: true }
}

export function pausePlayback(state: PlaybackState): PlaybackState {
  return { ...state, isPlaying: false }
}

export function resetPlayback(state: PlaybackState): PlaybackState {
  return createInitialPlaybackState(state.pointCount)
}

export function movePlaybackTo(state: PlaybackState, index: number): PlaybackState {
  const currentIndex = clampIndex(index, state.pointCount)
  return {
    ...state,
    currentIndex,
    isPlaying: currentIndex >= state.pointCount - 1 ? false : state.isPlaying,
  }
}

export function changePlaybackSpeed(state: PlaybackState, speedMultiplier: number): PlaybackState {
  const nextSpeed = PLAYBACK_SPEEDS.includes(speedMultiplier as typeof PLAYBACK_SPEEDS[number])
    ? speedMultiplier
    : DEFAULT_PLAYBACK_SPEED
  return { ...state, speedMultiplier: nextSpeed }
}

export function advancePlayback(state: PlaybackState): PlaybackState {
  if (!state.isPlaying) return state
  const nextIndex = clampIndex(state.currentIndex + 1, state.pointCount)
  return {
    ...state,
    currentIndex: nextIndex,
    isPlaying: nextIndex < state.pointCount - 1,
  }
}
```

- [ ] **Step 9: Run helper tests and verify GREEN**

Run:

```bash
cd web && npm run test:unit -- src/test/utils/trackPlayback.test.ts
```

Expected: PASS.

## Task 2.2: TrackHistory Playback UI And Map Rendering

**Files:**
- Modify: `web/src/pages/TrackHistory.tsx`
- Modify: `web/src/i18n/index.ts`
- Modify: `web/src/App.css`
- Modify: `web/src/test/pages/TrackHistory.test.tsx`

- [ ] **Step 1: Add MapLibre mock and failing page expectations**

Modify `web/src/test/pages/TrackHistory.test.tsx` before importing `TrackHistory`:

```ts
const mapMock = {
  addControl: vi.fn(),
  remove: vi.fn(),
  on: vi.fn((_event: string, handler: () => void) => handler()),
  getSource: vi.fn(),
  addSource: vi.fn(),
  addLayer: vi.fn(),
  removeLayer: vi.fn(),
  removeSource: vi.fn(),
  fitBounds: vi.fn(),
}

const markerMock = {
  setLngLat: vi.fn(() => markerMock),
  addTo: vi.fn(() => markerMock),
  remove: vi.fn(),
  getElement: vi.fn(() => document.createElement('div')),
}

vi.mock('maplibre-gl', () => ({
  default: {
    Map: vi.fn(() => mapMock),
    NavigationControl: vi.fn(),
    Marker: vi.fn(() => markerMock),
    LngLatBounds: vi.fn(() => ({
      extend: vi.fn(),
      isEmpty: vi.fn(() => false),
    })),
  },
  Map: vi.fn(() => mapMock),
  NavigationControl: vi.fn(),
  Marker: vi.fn(() => markerMock),
  LngLatBounds: vi.fn(() => ({
    extend: vi.fn(),
    isEmpty: vi.fn(() => false),
  })),
}))

vi.mock('maplibre-gl/dist/maplibre-gl.css', () => ({}))
```

Add assertions to the first page test after track query:

```ts
    expect(screen.getByTestId('track-map')).toBeInTheDocument()
    expect(screen.getByText('track_history.playback')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'track_history.play' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'track_history.reset' })).toBeEnabled()
    expect(screen.getByLabelText('track_history.timeline')).toHaveValue('0')
    expect(screen.getByText('track_history.current_point')).toBeInTheDocument()
    expect(screen.getByTestId('playback-index')).toHaveTextContent('1 / 2')
```

- [ ] **Step 2: Run TrackHistory page test and verify RED**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/TrackHistory.test.tsx
```

Expected: FAIL because playback UI and `track-map` do not exist.

- [ ] **Step 3: Add i18n labels**

Modify `web/src/i18n/index.ts` `track_history` entries for both languages.

English:

```ts
track_history: {
  title: 'Track History', asset: 'Asset', select_asset: 'Select asset', from: 'From', to: 'To',
  query: 'Query', view_asset: 'View Asset', points: 'Track Points', point_count: 'Point count',
  time: 'Time', speed: 'Speed', heading: 'Heading', longitude: 'Longitude', latitude: 'Latitude',
  coord_system: 'Coord System', no_data: 'No track points', playback: 'Playback',
  play: 'Play', pause: 'Pause', reset: 'Reset', timeline: 'Timeline',
  playback_speed: 'Playback speed', current_point: 'Current Point', point_index: 'Point',
  source_device: 'Source Device', coordinate_source: 'Coordinate Source', ignition: 'Ignition',
  quality: 'Quality', route_map: 'Route Map', no_playback_points: 'No drawable playback points',
},
```

Chinese:

```ts
track_history: {
  title: '历史轨迹', asset: '资产', select_asset: '请选择资产', from: '开始时间', to: '结束时间',
  query: '查询', view_asset: '查看资产', points: '轨迹点', point_count: '轨迹点数',
  time: '时间', speed: '速度', heading: '方向', longitude: '经度', latitude: '纬度',
  coord_system: '坐标系', no_data: '暂无轨迹点', playback: '轨迹回放',
  play: '播放', pause: '暂停', reset: '重置', timeline: '时间轴',
  playback_speed: '播放速度', current_point: '当前点', point_index: '点位',
  source_device: '来源设备', coordinate_source: '坐标来源', ignition: '点火',
  quality: '质量', route_map: '轨迹地图', no_playback_points: '暂无可绘制轨迹点',
},
```

- [ ] **Step 4: Implement TrackHistory map and playback UI**

Modify `web/src/pages/TrackHistory.tsx`:

- Import MapLibre and helper functions:

```ts
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import {
  PLAYBACK_SPEEDS,
  advancePlayback,
  buildPlaybackPoints,
  changePlaybackSpeed,
  createInitialPlaybackState,
  movePlaybackTo,
  pausePlayback,
  playPlayback,
  resetPlayback,
} from '../utils/trackPlayback'
```

- Add `FALLBACK_MAP_SETTINGS` and `buildRasterStyle` in the same style as `MapPage.tsx`.
- Add refs for map, marker, and container:

```ts
const mapContainer = useRef<HTMLDivElement>(null)
const mapRef = useRef<maplibregl.Map | null>(null)
const movingMarkerRef = useRef<maplibregl.Marker | null>(null)
const startMarkerRef = useRef<maplibregl.Marker | null>(null)
const endMarkerRef = useRef<maplibregl.Marker | null>(null)
```

- Replace `displayCoordSystem` state with full `mapSettings` state using the same fallback as `MapPage`.
- Create `playbackPoints` with:

```ts
const playbackPoints = useMemo(
  () => buildPlaybackPoints(points, mapSettings.display_coord_system),
  [mapSettings.display_coord_system, points],
)
```

- Create playback state:

```ts
const [playback, setPlayback] = useState(() => createInitialPlaybackState(0))

useEffect(() => {
  setPlayback(createInitialPlaybackState(playbackPoints.length))
}, [playbackPoints.length])

const currentPoint = playbackPoints[playback.currentIndex]
```

- Add timer effect:

```ts
useEffect(() => {
  if (!playback.isPlaying || playbackPoints.length <= 1) return
  const interval = window.setInterval(() => {
    setPlayback(current => advancePlayback(current))
  }, Math.max(250, 1000 / playback.speedMultiplier))
  return () => window.clearInterval(interval)
}, [playback.isPlaying, playback.speedMultiplier, playbackPoints.length])
```

- Initialize map in an effect when `mapContainer.current` exists.
- Update map route with a GeoJSON source named `track-route`, a line layer named `track-route-line`, start/end markers, and moving marker.
- Keep route rendering defensive: if `playbackPoints.length === 0`, remove existing markers and do not add route layers.
- Add markup above the table:

```tsx
<section className="detail-section track-workspace">
  <div className="section-toolbar">
    <h3>{t('track_history.route_map')}</h3>
    <span className="muted-count">{t('track_history.point_count')}: {playbackPoints.length}</span>
  </div>
  <div ref={mapContainer} className="track-map" data-testid="track-map" aria-label={t('track_history.route_map')} />
  {playbackPoints.length === 0 ? (
    <p className="empty playback-empty">{t('track_history.no_playback_points')}</p>
  ) : (
    <>
      <div className="playback-panel">
        <div>
          <h3>{t('track_history.playback')}</h3>
          <p className="detail-subtitle" data-testid="playback-index">{t('track_history.point_index')}: {playback.currentIndex + 1} / {playbackPoints.length}</p>
        </div>
        <div className="playback-controls">
          <button className="btn-primary" onClick={() => setPlayback(current => playPlayback(current))} disabled={playbackPoints.length <= 1 || playback.isPlaying}>{t('track_history.play')}</button>
          <button className="btn-secondary" onClick={() => setPlayback(current => pausePlayback(current))} disabled={!playback.isPlaying}>{t('track_history.pause')}</button>
          <button className="btn-secondary" onClick={() => setPlayback(current => resetPlayback(current))}>{t('track_history.reset')}</button>
          <label className="field-inline">
            <span>{t('track_history.playback_speed')}</span>
            <select aria-label={t('track_history.playback_speed')} value={playback.speedMultiplier} onChange={event => setPlayback(current => changePlaybackSpeed(current, Number(event.target.value)))}>
              {PLAYBACK_SPEEDS.map(speed => <option key={speed} value={speed}>{speed}x</option>)}
            </select>
          </label>
        </div>
      </div>
      <input
        className="track-timeline"
        type="range"
        min={0}
        max={Math.max(playbackPoints.length - 1, 0)}
        value={playback.currentIndex}
        aria-label={t('track_history.timeline')}
        onChange={event => setPlayback(current => movePlaybackTo(current, Number(event.target.value)))}
      />
      <div className="current-point-grid">
        <div><span>{t('track_history.current_point')}</span><strong>{formatDate(currentPoint.ts)}</strong></div>
        <div><span>{t('track_history.source_device')}</span><strong>{currentPoint.device_id}</strong></div>
        <div><span>{t('track_history.speed')}</span><strong>{formatNumber(currentPoint.speed)} km/h</strong></div>
        <div><span>{t('track_history.heading')}</span><strong>{formatNumber(currentPoint.heading, 0)}°</strong></div>
        <div><span>{t('track_history.coord_system')}</span><strong>{currentPoint.coord_system || '-'}</strong></div>
        <div><span>{t('track_history.coordinate_source')}</span><strong>{currentPoint.coordinate_source}</strong></div>
      </div>
    </>
  )}
</section>
```

- Keep the existing track point table.
- Use `mapSettings.display_coord_system` in the table instead of the old `displayCoordSystem`.

- [ ] **Step 5: Add scoped CSS**

Append to `web/src/App.css`:

```css
.track-workspace { display: grid; gap: 0.9rem; }
.track-map { width: 100%; min-height: 340px; border-radius: 8px; overflow: hidden; background: #eef2f7; }
.playback-panel { display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap; }
.playback-panel h3 { margin: 0; }
.playback-controls { display: flex; align-items: center; gap: 0.5rem; flex-wrap: wrap; }
.track-timeline { width: 100%; accent-color: #2563eb; }
.current-point-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 0.75rem; }
.current-point-grid span { display: block; color: #6b7280; font-size: 0.75rem; margin-bottom: 0.2rem; }
.current-point-grid strong { color: #111827; font-size: 0.9rem; overflow-wrap: anywhere; }
.playback-empty { margin: 0; }
.track-marker { width: 14px; height: 14px; border-radius: 999px; border: 3px solid #fff; box-shadow: 0 2px 8px rgba(15, 23, 42, 0.28); }
.track-marker-start { background: #16a34a; }
.track-marker-end { background: #dc2626; }
.track-marker-current { width: 18px; height: 18px; background: #2563eb; }
```

- [ ] **Step 6: Run TrackHistory page tests and verify GREEN**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/TrackHistory.test.tsx
```

Expected: PASS.

## Task 2.3: Playback Interaction Page Tests

**Files:**
- Modify: `web/src/test/pages/TrackHistory.test.tsx`

- [ ] **Step 1: Add failing interaction test**

Append to the `TrackHistory` describe block:

```ts
  it('plays, pauses, resets, changes speed, and scrubs the timeline', async () => {
    vi.useFakeTimers()
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })

    renderWithProviders(<TrackHistory />, { initialEntries: ['/tracks?asset_id=asset-1'] })

    await waitFor(() => expect(getAssets).toHaveBeenCalled())
    await user.click(screen.getByRole('button', { name: 'track_history.query' }))
    await waitFor(() => expect(screen.getByTestId('playback-index')).toHaveTextContent('1 / 2'))

    await user.selectOptions(screen.getByLabelText('track_history.playback_speed'), '4')
    await user.click(screen.getByRole('button', { name: 'track_history.play' }))
    vi.advanceTimersByTime(300)

    await waitFor(() => expect(screen.getByTestId('playback-index')).toHaveTextContent('2 / 2'))
    expect(screen.getByRole('button', { name: 'track_history.play' })).toBeEnabled()

    await user.click(screen.getByRole('button', { name: 'track_history.reset' }))
    expect(screen.getByTestId('playback-index')).toHaveTextContent('1 / 2')

    await user.clear(screen.getByLabelText('track_history.timeline'))
    await user.type(screen.getByLabelText('track_history.timeline'), '1')
    expect(screen.getByTestId('playback-index')).toHaveTextContent('2 / 2')

    vi.useRealTimers()
  })
```

- [ ] **Step 2: Run page tests and verify RED**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/TrackHistory.test.tsx
```

Expected: FAIL if range input typing or timer behavior is not handled correctly yet.

- [ ] **Step 3: Fix interaction test ergonomics**

If range input cannot be typed reliably, replace the timeline interaction in the test with:

```ts
    await user.click(screen.getByRole('button', { name: 'track_history.reset' }))
    expect(screen.getByTestId('playback-index')).toHaveTextContent('1 / 2')

    const slider = screen.getByLabelText('track_history.timeline')
    await userEvent.setup().clear(slider)
    fireEvent.change(slider, { target: { value: '1' } })
    expect(screen.getByTestId('playback-index')).toHaveTextContent('2 / 2')
```

Also import `fireEvent`:

```ts
import { fireEvent, screen, waitFor } from '@testing-library/react'
```

- [ ] **Step 4: Run page tests and verify GREEN**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/TrackHistory.test.tsx
```

Expected: PASS.

## Task 2.4: E2E Playback Flow

**Files:**
- Modify: `web/e2e/08-track-and-alert-rules.spec.ts`

- [ ] **Step 1: Add failing E2E playback assertions**

Modify the first Track History E2E test after the existing point count assertion:

```ts
    await expect(page.getByTestId('track-map')).toBeVisible()
    await expect(page.getByText(/Playback|轨迹回放/)).toBeVisible()
    await expect(page.getByText(/Current Point|当前点/)).toBeVisible()
    await expect(page.getByTestId('playback-index')).toContainText(/1 \//)

    const indexText = await page.getByTestId('playback-index').innerText()
    const total = Number(indexText.split('/')[1]?.trim() || '0')
    expect(total).toBeGreaterThan(0)
    if (total > 1) {
      await page.getByLabel(/Playback speed|播放速度/).selectOption('4')
      await page.getByRole('button', { name: /Play|播放/ }).click()
      await expect(page.getByTestId('playback-index')).not.toContainText(/:\s*1\s*\//, { timeout: 3000 })
      await page.getByRole('button', { name: /Reset|重置/ }).click()
      await expect(page.getByTestId('playback-index')).toContainText(/1 \//)
    }
```

- [ ] **Step 2: Run targeted E2E and verify RED or current behavior gap**

Run:

```bash
cd web && npm run test:e2e -- 08-track-and-alert-rules.spec.ts --grep "can open track history"
```

Expected before implementation: FAIL because playback UI is absent. If implementation from Task 2.2 already exists, this may pass; record that in the task notes and continue.

- [ ] **Step 3: Keep the E2E stable**

If the E2E is flaky because the seeded track only has one drawable point, keep the map/current-point assertions and skip the play-advance assertion behind the runtime point-count check shown above:

```ts
    const indexText = await page.getByTestId('playback-index').innerText()
    const total = Number(indexText.split('/')[1]?.trim() || '0')
    if (total > 1) {
      await page.getByLabel(/Playback speed|播放速度/).selectOption('4')
      await page.getByRole('button', { name: /Play|播放/ }).click()
      await expect(page.getByTestId('playback-index')).not.toContainText(/:\s*1\s*\//, { timeout: 3000 })
    }
```

- [ ] **Step 4: Run targeted E2E and verify GREEN**

Run:

```bash
cd web && npm run test:e2e -- 08-track-and-alert-rules.spec.ts --grep "can open track history"
```

Expected: PASS.

## Task 2.5: Final Verification And Commit

**Files:**
- Verify all Task 2 files.

- [ ] **Step 1: Run targeted unit tests**

Run:

```bash
cd web && npm run test:unit -- src/test/utils/trackPlayback.test.ts src/test/pages/TrackHistory.test.tsx
```

Expected: PASS.

- [ ] **Step 2: Run Web build**

Run:

```bash
cd web && npm run build
```

Expected: PASS.

- [ ] **Step 3: Run targeted E2E**

Run:

```bash
cd web && npm run test:e2e -- 08-track-and-alert-rules.spec.ts --grep "can open track history"
```

Expected: PASS. If Docker services are not running, report that E2E is blocked by environment and include the last command output.

- [ ] **Step 4: Check git diff**

Run:

```bash
git diff --check
git diff --name-only
```

Expected changed files:

```text
web/e2e/08-track-and-alert-rules.spec.ts
web/src/App.css
web/src/i18n/index.ts
web/src/pages/TrackHistory.tsx
web/src/test/pages/TrackHistory.test.tsx
web/src/test/utils/trackPlayback.test.ts
web/src/types/index.ts
web/src/utils/trackPlayback.ts
```

- [ ] **Step 5: Commit**

Run:

```bash
git add web/e2e/08-track-and-alert-rules.spec.ts web/src/App.css web/src/i18n/index.ts web/src/pages/TrackHistory.tsx web/src/test/pages/TrackHistory.test.tsx web/src/test/utils/trackPlayback.test.ts web/src/types/index.ts web/src/utils/trackPlayback.ts
git commit -m "feat: add track playback MVP"
```

Expected: local commit on `codex/product-runtime-v1.3`; do not push.

## Self-Review

- Task 2.1 covers the pure playback helper, point normalization, type updates, and unit tests.
- Task 2.2 covers TrackHistory map rendering, current point summary, playback controls, timeline, i18n, and CSS.
- Task 2.3 covers page-level control behavior.
- Task 2.4 covers the accepted E2E requirement for `沪A1002` track playback through the existing Track History flow.
- Task 2.5 covers final verification and local commit.
- Backend, migrations, notification runtime, and map provider management are intentionally outside this task.
