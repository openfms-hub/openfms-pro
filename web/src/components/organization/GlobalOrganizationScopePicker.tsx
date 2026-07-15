import { useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { ActiveOrganizationScope } from '../../hooks/useOrganizationScope'
import type { OrganizationScope } from '../../types'
import { OrganizationTree } from './OrganizationTree'

interface GlobalOrganizationScopePickerProps {
  scope: OrganizationScope | null
  activeScope: ActiveOrganizationScope
  loading: boolean
  error: boolean
  onChange: (next: ActiveOrganizationScope) => void
}

export function GlobalOrganizationScopePicker({
  scope,
  activeScope,
  loading,
  error,
  onChange,
}: GlobalOrganizationScopePickerProps) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const rootRef = useRef<HTMLDivElement | null>(null)
  const selectedOrganization = useMemo(
    () => activeScope.kind === 'organization'
      ? scope?.organizations.find(organization => organization.id === activeScope.organization_id)
      : null,
    [activeScope, scope],
  )

  useEffect(() => {
    if (!open) return
    const closeOnOutsideClick = (event: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(event.target as Node)) setOpen(false)
    }
    const closeOnEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false)
    }
    window.addEventListener('mousedown', closeOnOutsideClick)
    window.addEventListener('keydown', closeOnEscape)
    return () => {
      window.removeEventListener('mousedown', closeOnOutsideClick)
      window.removeEventListener('keydown', closeOnEscape)
    }
  }, [open])

  const label = activeScope.kind === 'tenant'
    ? t('scope.tenant_wide')
    : activeScope.kind === 'organization'
      ? selectedOrganization?.name || t('scope.current_scope')
      : t('scope.no_scope')

  if (loading) return <strong>{t('common.loading')}</strong>
  if (error) return <strong className="context-error">{t('scope.load_failed')}</strong>
  if (activeScope.kind === 'none') return <strong>{t('scope.no_scope')}</strong>

  return (
    <div className="global-organization-scope-picker" ref={rootRef}>
      <button
        type="button"
        className="global-scope-trigger"
        aria-label={t('scope.global_scope')}
        aria-expanded={open}
        onClick={() => setOpen(current => !current)}
      >
        <strong>{label}</strong>
        <span aria-hidden="true">▾</span>
      </button>
      {open && (
        <div className="global-scope-popover" role="dialog" aria-label={t('scope.global_scope')}>
          <OrganizationTree
            organizations={scope?.organizations || []}
            selectedId={activeScope.kind === 'organization' ? activeScope.organization_id : null}
            includeTenantOption={!!scope?.has_tenant_scope}
            tenantSelected={activeScope.kind === 'tenant'}
            variant="compact"
            onSelectTenant={() => {
              onChange({ kind: 'tenant' })
              setOpen(false)
            }}
            onSelectOrganization={organizationId => {
              onChange({ kind: 'organization', organization_id: organizationId })
              setOpen(false)
            }}
          />
        </div>
      )}
    </div>
  )
}
