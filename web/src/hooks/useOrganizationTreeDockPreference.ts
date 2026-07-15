import { useCallback, useEffect, useState } from 'react'

export type OrganizationTreeDockPosition = 'hidden' | 'left' | 'right'

const STORAGE_KEY = 'openfms.organization_tree_dock'
const CHANGE_EVENT = 'openfms:organization-tree-dock-change'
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

  useEffect(() => {
    const handleChange = (event: Event) => {
      const next = event instanceof CustomEvent ? event.detail : readDockPosition()
      setDockPositionState(normalizeOrganizationTreeDockPosition(next))
    }
    window.addEventListener(CHANGE_EVENT, handleChange)
    window.addEventListener('storage', handleChange)
    return () => {
      window.removeEventListener(CHANGE_EVENT, handleChange)
      window.removeEventListener('storage', handleChange)
    }
  }, [])

  const setDockPosition = useCallback((next: OrganizationTreeDockPosition) => {
    const normalized = normalizeOrganizationTreeDockPosition(next)
    setDockPositionState(normalized)
    try {
      localStorage.setItem(STORAGE_KEY, normalized)
    } catch {
      // Ignore storage failures; the current session state still updates.
    }
    window.dispatchEvent(new CustomEvent(CHANGE_EVENT, { detail: normalized }))
  }, [])

  return { dockPosition, setDockPosition }
}

export const ORGANIZATION_TREE_DOCK_STORAGE_KEY = STORAGE_KEY
export const ORGANIZATION_TREE_DOCK_CHANGE_EVENT = CHANGE_EVENT
