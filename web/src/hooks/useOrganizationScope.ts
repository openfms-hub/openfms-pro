import { useEffect, useState } from 'react'
import { getOrganizationScope } from '../api/client'
import type { OrganizationScope } from '../types'

export function useOrganizationScope() {
  const [scope, setScope] = useState<OrganizationScope | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError(false)
    getOrganizationScope()
      .then(data => {
        if (!cancelled) setScope(data)
      })
      .catch(() => {
        if (!cancelled) setError(true)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => { cancelled = true }
  }, [])

  const hasBusinessScope = !!scope && (
    scope.has_tenant_scope ||
    scope.organization_ids.length > 0 ||
    !!scope.asset_ids?.length ||
    !!scope.device_ids?.length
  )

  return {
    scope,
    loading,
    error,
    hasBusinessScope,
    hasTenantScope: !!scope?.has_tenant_scope,
  }
}
