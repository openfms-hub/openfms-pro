import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { getOrganizationScope } from '../api/client'
import type { OrganizationScope, OrganizationScopeNode } from '../types'

const STORAGE_KEY = 'openfms.active_organization_scope'

export type ActiveOrganizationScope =
  | { kind: 'tenant' }
  | { kind: 'organization'; organization_id: string }
  | { kind: 'none' }

interface OrganizationScopeValue {
  scope: OrganizationScope | null
  activeScope: ActiveOrganizationScope
  setActiveScope: (activeScope: ActiveOrganizationScope) => void
  reloadScope: () => Promise<void>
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

export function organizationsWithinActiveScope(
  scope: OrganizationScope | null,
  activeScope: ActiveOrganizationScope,
): OrganizationScopeNode[] {
  if (!scope || activeScope.kind === 'none') return []
  if (activeScope.kind === 'tenant') return scope.organizations

  const visibleIds = new Set<string>([activeScope.organization_id])
  let changed = true
  while (changed) {
    changed = false
    for (const organization of scope.organizations) {
      if (organization.parent_id && visibleIds.has(organization.parent_id) && !visibleIds.has(organization.id)) {
        visibleIds.add(organization.id)
        changed = true
      }
    }
  }
  return scope.organizations.filter(organization => visibleIds.has(organization.id))
}

export function resolvePageOrganizationScope(
  activeScope: ActiveOrganizationScope,
  organizations: OrganizationScopeNode[],
  requestedOrganizationId?: string,
) {
  const requestedIsVisible = !requestedOrganizationId
    || organizations.some(organization => organization.id === requestedOrganizationId)
  const outOfScope = activeScope.kind === 'organization' && !requestedIsVisible
  const organizationId = requestedOrganizationId
    || (activeScope.kind === 'organization' ? activeScope.organization_id : undefined)
  return { organizationId, outOfScope }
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
  const activeScopeRef = useRef<ActiveOrganizationScope>({ kind: 'none' })
  const requestSequenceRef = useRef(0)

  const loadScope = useCallback(async (usePersistedScope: boolean) => {
    if (!enabled) return
    const requestSequence = ++requestSequenceRef.current
    setLoading(true)
    setError(false)
    try {
      const data = await getOrganizationScope()
      if (requestSequence !== requestSequenceRef.current) return
      setScope(data)
      const candidate = usePersistedScope ? readPersistedScope() : activeScopeRef.current
      const next = deriveActiveOrganizationScope(data, candidate)
      activeScopeRef.current = next
      setActiveScopeState(next)
      localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
    } catch (loadError) {
      if (requestSequence === requestSequenceRef.current) setError(true)
      throw loadError
    } finally {
      if (requestSequence === requestSequenceRef.current) setLoading(false)
    }
  }, [enabled])

  useEffect(() => {
    if (!enabled) return
    void loadScope(true).catch(() => undefined)
    return () => { requestSequenceRef.current += 1 }
  }, [enabled, loadScope])

  const setActiveScope = useCallback((next: ActiveOrganizationScope) => {
    if (!scope) return
    const validated = deriveActiveOrganizationScope(scope, next)
    activeScopeRef.current = validated
    setActiveScopeState(validated)
    localStorage.setItem(STORAGE_KEY, JSON.stringify(validated))
  }, [scope])

  const reloadScope = useCallback(() => loadScope(false), [loadScope])

  return useMemo(() => ({
    scope,
    activeScope,
    setActiveScope,
    reloadScope,
    loading,
    error,
    hasBusinessScope: hasBusinessScope(scope),
    hasTenantScope: !!scope?.has_tenant_scope,
  }), [scope, activeScope, setActiveScope, reloadScope, loading, error])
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
