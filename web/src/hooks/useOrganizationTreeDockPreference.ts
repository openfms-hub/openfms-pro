import { useCallback, useState } from 'react'

export type OrganizationTreeDockPosition = 'hidden' | 'left' | 'right'

const STORAGE_KEY = 'openfms.organization_tree_dock'
const DEFAULT_POSITION: OrganizationTreeDockPosition = 'hidden'

export function normalizeOrganizationTreeDockPosition(value: unknown): OrganizationTreeDockPosition {
  return value === 'left' || value === 'right' || value === 'hidden'
    ? value
    : DEFAULT_POSITION
}

function readDockPosition(): OrganizationTreeDockPosition {
  try {
    return normalizeOrganizationTreeDockPosition(localStorage.getItem(STORAGE_KEY))
  } catch {
    return DEFAULT_POSITION
  }
}

export function useOrganizationTreeDockPreference() {
  const [dockPosition, setDockPositionState] = useState<OrganizationTreeDockPosition>(() => readDockPosition())

  const setDockPosition = useCallback((next: OrganizationTreeDockPosition) => {
    const normalized = normalizeOrganizationTreeDockPosition(next)
    setDockPositionState(normalized)
    try {
      localStorage.setItem(STORAGE_KEY, normalized)
    } catch {
      // Ignore storage failures; the current session state still updates.
    }
  }, [])

  return { dockPosition, setDockPosition }
}

export const ORGANIZATION_TREE_DOCK_STORAGE_KEY = STORAGE_KEY
