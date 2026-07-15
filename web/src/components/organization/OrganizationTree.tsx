import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { OrganizationScopeNode } from '../../types'
import {
  buildOrganizationTree,
  filterOrganizationTree,
  flattenVisibleOrganizationTree,
  organizationAncestorIds,
} from '../../utils/organizationTree'

type OrganizationTreeVariant = 'compact' | 'panel'

interface OrganizationTreeProps {
  organizations: OrganizationScopeNode[]
  selectedId?: string | null
  searchPlaceholder?: string
  includeTenantOption?: boolean
  tenantSelected?: boolean
  variant?: OrganizationTreeVariant
  onSelectOrganization: (id: string) => void
  onSelectTenant?: () => void
}

export function OrganizationTree({
  organizations,
  selectedId,
  searchPlaceholder,
  includeTenantOption = false,
  tenantSelected = false,
  variant = 'panel',
  onSelectOrganization,
  onSelectTenant,
}: OrganizationTreeProps) {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const [expandedIds, setExpandedIds] = useState<Set<string>>(new Set())
  const tree = useMemo(() => buildOrganizationTree(organizations), [organizations])
  const filteredTree = useMemo(() => filterOrganizationTree(tree, search), [tree, search])
  const visibleTree = useMemo(() => {
    const expanded = search
      ? new Set(organizations.map(organization => organization.id))
      : expandedIds
    return flattenVisibleOrganizationTree(filteredTree, expanded)
  }, [expandedIds, filteredTree, organizations, search])

  useEffect(() => {
    setExpandedIds(current => {
      const next = new Set(current)
      if (!next.size) tree.forEach(root => next.add(root.id))
      if (selectedId) {
        next.add(selectedId)
        organizationAncestorIds(organizations, selectedId).forEach(id => next.add(id))
      }
      return next
    })
  }, [organizations, selectedId, tree])

  const toggleExpanded = (organizationId: string) => {
    setExpandedIds(current => {
      const next = new Set(current)
      if (next.has(organizationId)) next.delete(organizationId)
      else next.add(organizationId)
      return next
    })
  }

  return (
    <div className={`organization-tree-shell organization-tree-variant-${variant}`}>
      <label className="organization-tree-search">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('scope.search_organizations')}
          value={search}
          onChange={event => setSearch(event.target.value)}
          placeholder={searchPlaceholder || t('scope.search_organizations')}
        />
      </label>
      <div className="organization-tree" role="tree" aria-label={t('scope.organization_tree')}>
        {includeTenantOption && (
          <div className={`organization-tree-row tenant-row${tenantSelected ? ' selected' : ''}`} role="treeitem" aria-selected={tenantSelected}>
            <span className="organization-tree-toggle" aria-hidden="true">◎</span>
            <button type="button" className="organization-tree-select" onClick={onSelectTenant}>
              <strong>{t('scope.tenant_wide')}</strong>
              <span>{t('scope.all_organizations')}</span>
            </button>
            <span className="organization-tree-status status-active" />
          </div>
        )}
        {visibleTree.map(({ organization, level, hasChildren, expanded }) => (
          <div
            className={`organization-tree-row${organization.id === selectedId ? ' selected' : ''}`}
            key={organization.id}
            role="treeitem"
            aria-selected={organization.id === selectedId}
            style={{ paddingLeft: `${0.45 + level * 1.1}rem` }}
          >
            <button
              type="button"
              className="organization-tree-toggle"
              aria-label={expanded ? t('organization.collapse') : t('organization.expand')}
              disabled={!hasChildren}
              onClick={() => toggleExpanded(organization.id)}
            >
              {hasChildren ? (expanded ? '-' : '+') : '.'}
            </button>
            <button type="button" className="organization-tree-select" onClick={() => onSelectOrganization(organization.id)}>
              <strong>{organization.name}</strong>
              <span>{organization.code}</span>
            </button>
            <span className={`organization-tree-status status-${organization.status}`} title={organization.status} />
          </div>
        ))}
        {!visibleTree.length && !includeTenantOption && <p className="resource-state">{t('scope.no_organizations')}</p>}
        {!visibleTree.length && includeTenantOption && search && <p className="resource-state">{t('scope.no_organizations')}</p>}
      </div>
    </div>
  )
}
