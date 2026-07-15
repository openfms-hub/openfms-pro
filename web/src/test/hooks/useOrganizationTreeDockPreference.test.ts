import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import {
  ORGANIZATION_TREE_DOCK_STORAGE_KEY,
  normalizeOrganizationTreeDockPosition,
  useOrganizationTreeDockPreference,
} from '../../hooks/useOrganizationTreeDockPreference'

describe('useOrganizationTreeDockPreference', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('defaults to hidden', () => {
    const { result } = renderHook(() => useOrganizationTreeDockPreference())

    expect(result.current.dockPosition).toBe('hidden')
  })

  it('reads a valid persisted value', () => {
    localStorage.setItem(ORGANIZATION_TREE_DOCK_STORAGE_KEY, 'left')

    const { result } = renderHook(() => useOrganizationTreeDockPreference())

    expect(result.current.dockPosition).toBe('left')
  })

  it('saves the selected dock position', () => {
    const { result } = renderHook(() => useOrganizationTreeDockPreference())

    act(() => result.current.setDockPosition('right'))

    expect(result.current.dockPosition).toBe('right')
    expect(localStorage.getItem(ORGANIZATION_TREE_DOCK_STORAGE_KEY)).toBe('right')
  })

  it('normalizes invalid values', () => {
    expect(normalizeOrganizationTreeDockPosition('floating')).toBe('hidden')
    expect(normalizeOrganizationTreeDockPosition(null)).toBe('hidden')
  })
})
