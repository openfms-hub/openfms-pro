import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { getOrganizationScope } from '../api/client'
import type { OrganizationScope } from '../types'

const STORAGE_KEY = 'openfms.active_organization_scope'

export type ActiveOrganizationScope =
  | { kind: 'tenant' }
  | { kind: 'organization'; organization_id: string }
  | { kind: 'none' }

interface OrganizationScopeValue {
  scope: OrganizationScope | null
  activeScope: ActiveOrganizationScope
  setActiveScope: (activeScope: ActiveOrganizationScope) => void
  loading: boolean
  error: boolean
  hasBusinessScope: boolean
  hasTenantScope: boolean
}

const OrganizationScopeContext = createContext<OrganizationScopeValue | null>(null)

function readPersistedScope(): ActiveOrganizationScope | null {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEY) || 'null') as ActiveOrganizationScope | null
    if (value?.kind === 'tenant' || value?.kind === 'none') return value
    if (value?.kind === 'organization' && typeof value.organization_id === 'string') return value
  } catch {
    // Invalid browser state is ignored and replaced with an API-derived scope.
  }
  return null
}

export function deriveActiveOrganizationScope(
  scope: OrganizationScope | null,
  persisted: ActiveOrganizationScope | null = null,
): ActiveOrganizationScope {
  if (!scope) return { kind: 'none' }

  if (persisted?.kind === 'tenant' && scope.has_tenant_scope) return persisted
  if (
    persisted?.kind === 'organization'
    && scope.organization_ids.includes(persisted.organization_id)
  ) return persisted

  if (scope.has_tenant_scope) return { kind: 'tenant' }

  const organizationId = scope.root_organization_ids.find(id => scope.organization_ids.includes(id))
    || scope.organization_ids[0]
  return organizationId
    ? { kind: 'organization', organization_id: organizationId }
    : { kind: 'none' }
}

function hasBusinessScope(scope: OrganizationScope | null) {
  return !!scope && (
    scope.has_tenant_scope
    || scope.organization_ids.length > 0
    || !!scope.asset_ids?.length
    || !!scope.device_ids?.length
  )
}

function useOrganizationScopeLoader(enabled: boolean): OrganizationScopeValue {
  const [scope, setScope] = useState<OrganizationScope | null>(null)
  const [activeScope, setActiveScopeState] = useState<ActiveOrganizationScope>({ kind: 'none' })
  const [loading, setLoading] = useState(enabled)
  const [error, setError] = useState(false)

  useEffect(() => {
    if (!enabled) return
    let cancelled = false
    setLoading(true)
    setError(false)
    getOrganizationScope()
      .then(data => {
        if (cancelled) return
        setScope(data)
        const next = deriveActiveOrganizationScope(data, readPersistedScope())
        setActiveScopeState(next)
        localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
      })
      .catch(() => {
        if (!cancelled) setError(true)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => { cancelled = true }
  }, [enabled])

  const setActiveScope = useCallback((next: ActiveOrganizationScope) => {
    if (!scope) return
    const validated = deriveActiveOrganizationScope(scope, next)
    setActiveScopeState(validated)
    localStorage.setItem(STORAGE_KEY, JSON.stringify(validated))
  }, [scope])

  return useMemo(() => ({
    scope,
    activeScope,
    setActiveScope,
    loading,
    error,
    hasBusinessScope: hasBusinessScope(scope),
    hasTenantScope: !!scope?.has_tenant_scope,
  }), [scope, activeScope, setActiveScope, loading, error])
}

export function OrganizationScopeProvider({ children }: { children: ReactNode }) {
  const value = useOrganizationScopeLoader(true)
  return <OrganizationScopeContext.Provider value={value}>{children}</OrganizationScopeContext.Provider>
}

export function useOrganizationScope() {
  const context = useContext(OrganizationScopeContext)
  const fallback = useOrganizationScopeLoader(context === null)
  return context || fallback
}
