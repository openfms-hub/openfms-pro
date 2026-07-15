import { useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { ActiveOrganizationScope } from '../../hooks/useOrganizationScope'
import type { OrganizationScopeNode } from '../../types'
import { OrganizationTree } from './OrganizationTree'

interface PageOrganizationTreeFilterProps {
  organizations: OrganizationScopeNode[]
  activeScope: ActiveOrganizationScope
  selectedId?: string
  onChange: (organizationId: string) => void
  onClear: () => void
}

export function PageOrganizationTreeFilter({
  organizations,
  activeScope,
  selectedId,
  onChange,
  onClear,
}: PageOrganizationTreeFilterProps) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const rootRef = useRef<HTMLDivElement | null>(null)
  const selectedOrganization = useMemo(
    () => selectedId ? organizations.find(organization => organization.id === selectedId) : null,
    [organizations, selectedId],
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

  const fallbackLabel = activeScope.kind === 'tenant'
    ? t('scope.all_organizations')
    : t('scope.current_scope')

  return (
    <div className="field-inline page-organization-tree-filter" ref={rootRef}>
      <span>{t('scope.organization_filter')}</span>
      <div className="page-organization-tree-control">
        <button
          type="button"
          className="page-organization-tree-trigger"
          aria-label={t('scope.organization_filter')}
          aria-expanded={open}
          onClick={() => setOpen(current => !current)}
        >
          <strong>{selectedOrganization?.name || fallbackLabel}</strong>
          <span aria-hidden="true">▾</span>
        </button>
        {selectedId && (
          <button type="button" className="page-organization-tree-clear" onClick={onClear}>
            {t('common.clear')}
          </button>
        )}
        {open && (
          <div className="page-organization-tree-popover" role="dialog" aria-label={t('scope.organization_filter')}>
            <OrganizationTree
              organizations={organizations}
              selectedId={selectedId}
              variant="compact"
              onSelectOrganization={organizationId => {
                onChange(organizationId)
                setOpen(false)
              }}
            />
          </div>
        )}
      </div>
    </div>
  )
}
