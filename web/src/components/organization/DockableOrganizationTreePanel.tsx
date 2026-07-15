import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import type { ActiveOrganizationScope } from '../../hooks/useOrganizationScope'
import type { OrganizationScopeNode } from '../../types'
import { OrganizationTree } from './OrganizationTree'

interface DockableOrganizationTreePanelProps {
  position: 'left' | 'right'
  organizations: OrganizationScopeNode[]
  activeScope: ActiveOrganizationScope
  selectedId?: string
  onSelect: (organizationId: string) => void
  onClear: () => void
}

export function DockableOrganizationTreePanel({
  position,
  organizations,
  activeScope,
  selectedId,
  onSelect,
  onClear,
}: DockableOrganizationTreePanelProps) {
  const { t } = useTranslation()
  const selectedOrganization = useMemo(
    () => selectedId ? organizations.find(organization => organization.id === selectedId) : null,
    [organizations, selectedId],
  )
  const scopeLabel = activeScope.kind === 'tenant'
    ? t('scope.all_organizations')
    : t('scope.current_scope')

  return (
    <aside className={`dockable-organization-tree-panel dock-${position}`} aria-label={t('scope.dock_panel')}>
      <div className="dockable-organization-tree-header">
        <div>
          <strong>{t('scope.organization_tree')}</strong>
          <span>{selectedOrganization?.name || scopeLabel}</span>
        </div>
        {selectedId && (
          <button type="button" className="btn-secondary" onClick={onClear}>{t('common.clear')}</button>
        )}
      </div>
      <OrganizationTree
        organizations={organizations}
        selectedId={selectedId}
        variant="panel"
        onSelectOrganization={onSelect}
      />
    </aside>
  )
}
