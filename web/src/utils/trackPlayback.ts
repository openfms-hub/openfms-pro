import { selectDisplayPoint, type DisplayPointSource } from './coordinates'
import type { AssetTrackPoint } from '../types'

export const PLAYBACK_SPEEDS = [1, 2, 4, 8] as const
export const DEFAULT_PLAYBACK_SPEED = 1

export interface PlaybackPoint {
  index: number
  ts: string
  device_id: string
  coordinates: [number, number]
  coord_system?: string
  coordinate_source: DisplayPointSource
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
