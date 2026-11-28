import { describe, expect, it } from 'vitest'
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

    // The second point only has WGS84; it is converted to GCJ-02 instead of being dropped.
    expect(result).toHaveLength(2)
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
    expect(result[0].quality).toEqual({ source: 'telemetry_observations', late: false })
    expect(result[1]).toMatchObject({
      index: 1,
      coord_system: 'gcj02',
      coordinate_source: 'converted',
    })
    expect(result[1].coordinates).not.toEqual([121.481, 31.236])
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
})
