import { useCallback, useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router-dom'
import { getOrganizationsPage } from '../api/client'
import {
  buildResourceSearchParams,
  parseResourceQuery,
  resetResourcePage,
  RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceDrawer,
  ResourceEmptyState,
  ResourceErrorState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  ResourceWorkspaceDockLayout,
  useResourceFilterDraft,
  type ResourceColumn,
} from '../components/resource'
import { DockableOrganizationTreePanel, PageOrganizationTreeFilter } from '../components/organization'
import { NoScopeState } from '../components/ScopeState'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import type { OrganizationListItem, Pagination, ResourceListParams } from '../types'

const defaultPageSize = 20
const defaultSort = 'updated_at:desc'

const emptyPagination: Pagination = {
  page: 1,
  page_size: defaultPageSize,
  total: 0,
  total_pages: 0,
}

function formatDate(value?: string) {
  return value ? new Date(value).toLocaleString() : '-'
}

export default function Fleets() {
  const { t } = useTranslation()
  const { scope, activeScope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const { dockPosition } = useOrganizationTreeDockPreference()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(
    () => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }),
    [searchParams],
  )
  const [fleets, setFleets] = useState<OrganizationListItem[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const [drawerFleet, setDrawerFleet] = useState<OrganizationListItem | null>(null)

  const stringParam = (key: string) => {
    const value = query[key]
    return typeof value === 'string' && value !== '' ? value : undefined
  }
  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const visibleOrganizations = useMemo(
    () => organizationsWithinActiveScope(scope, activeScope),
    [scope, activeScope],
  )
  const pageOrganizationScope = useMemo(
    () => resolvePageOrganizationScope(activeScope, visibleOrganizations, stringParam('organization_id')),
    [activeScope, visibleOrganizations, query],
  )
  const organizationsByID = useMemo(
    () => new Map(scope?.organizations.map(organization => [organization.id, organization.name]) || []),
    [scope],
  )

  const updateQuery = useCallback((nextQuery: ResourceListParams) => {
    setSearchParams(buildResourceSearchParams(nextQuery))
  }, [setSearchParams])
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword'])
  const submitFilters = () => updateQuery(applyDraft(query))

  const updateFilter = (key: string, value: string) => {
    updateQuery(resetResourcePage({ ...query, [key]: value || undefined }))
  }

  const load = useCallback(async () => {
    if (!hasBusinessScope || pageOrganizationScope.outOfScope) {
      setFleets([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    setError(false)
    try {
      const page = await getOrganizationsPage({
        page: currentPage,
        page_size: currentPageSize,
        keyword: stringParam('keyword'),
        status: stringParam('status'),
        organization_id: pageOrganizationScope.organizationId,
        type: 'fleet',
        sort: stringParam('sort') || defaultSort,
      })
      setFleets(page.items)
      setPagination(page.pagination)
    } catch {
      setFleets([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setError(true)
    } finally {
      setLoading(false)
    }
  }, [currentPage, currentPageSize, hasBusinessScope, pageOrganizationScope, query])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, load])

  useEffect(() => {
    setDrawerFleet(fleet => fleet && fleets.some(item => item.id === fleet.id) ? fleet : null)
  }, [fleets])

  const resetFilters = () => {
    updateQuery(resetResourcePage({
      page_size: currentPageSize,
      sort: stringParam('sort') || defaultSort,
    }))
  }

  const columns = useMemo<ResourceColumn<OrganizationListItem>[]>(() => [
    {
      key: 'fleet',
      header: t('fleet.name'),
      render: fleet => (
        <div className="resource-asset-cell">
          <strong>{fleet.name}</strong>
          <span className="muted-count">{fleet.code || '-'}</span>
        </div>
      ),
    },
    { key: 'parent', header: t('fleet.parent'), render: fleet => fleet.parent_id ? organizationsByID.get(fleet.parent_id) || '-' : '-' },
    { key: 'path', header: t('fleet.path'), render: fleet => fleet.path || '-' },
    { key: 'status', header: t('fleet.status'), render: fleet => <span className={`badge badge-${fleet.status || 'offline'}`}>{fleet.status || '-'}</span> },
    { key: 'updated', header: t('fleet.updated_at'), render: fleet => formatDate(fleet.updated_at) },
    {
      key: 'actions',
      header: t('common.action'),
      render: fleet => (
        <div className="table-actions">
          <button className="btn-secondary" type="button" onClick={() => setDrawerFleet(fleet)}>{t('fleet.inspect')}</button>
          <Link className="text-link" to={`/vehicles?organization_id=${fleet.id}`}>{t('fleet.view_assets')}</Link>
        </div>
      ),
    },
  ], [organizationsByID, t])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={draftValue('keyword')}
          onChange={event => setDraftValue('keyword', event.target.value)}
          placeholder={t('fleet.name')}
        />
      </label>
      {visibleOrganizations.length ? (
        <PageOrganizationTreeFilter
          organizations={visibleOrganizations}
          activeScope={activeScope}
          selectedId={stringParam('organization_id')}
          onChange={organizationId => updateFilter('organization_id', organizationId)}
          onClear={() => updateFilter('organization_id', '')}
        />
      ) : null}
      <label className="field-inline">
        <span>{t('fleet.status')}</span>
        <select
          aria-label={t('fleet.status')}
          value={stringParam('status') || ''}
          onChange={event => updateFilter('status', event.target.value)}
        >
          <option value="">{t('fleet.all_statuses')}</option>
          <option value="active">active</option>
          <option value="inactive">inactive</option>
          <option value="archived">archived</option>
        </select>
      </label>
      <button className="btn-primary" type="submit">{t('common.filter')}</button>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </form>
  )

  const state = scopeLoading || loading
    ? <p>{t('common.loading')}</p>
    : !hasBusinessScope
      ? <NoScopeState />
      : pageOrganizationScope.outOfScope
        ? <ResourceErrorState label={t('scope.out_of_scope')} />
        : error
          ? <ResourceErrorState label={t('common.error')} />
          : undefined

  const drawer = drawerFleet ? (
    <ResourceDrawer title={t('fleet.drawer_title')} onClose={() => setDrawerFleet(null)}>
      <div className="detail-grid">
        <div><span>{t('fleet.name')}</span><strong>{drawerFleet.name}</strong></div>
        <div><span>{t('fleet.code')}</span><strong>{drawerFleet.code || '-'}</strong></div>
        <div><span>{t('fleet.parent')}</span><strong>{drawerFleet.parent_id ? organizationsByID.get(drawerFleet.parent_id) || '-' : '-'}</strong></div>
        <div><span>{t('fleet.path')}</span><strong>{drawerFleet.path || '-'}</strong></div>
        <div><span>{t('fleet.status')}</span><strong>{drawerFleet.status || '-'}</strong></div>
        <div><span>{t('fleet.updated_at')}</span><strong>{formatDate(drawerFleet.updated_at)}</strong></div>
      </div>
      <div className="table-actions">
        <Link className="text-link" to={`/vehicles?organization_id=${drawerFleet.id}`}>{t('fleet.view_assets')}</Link>
      </div>
    </ResourceDrawer>
  ) : undefined

  const dockPanel = dockPosition !== 'hidden' && visibleOrganizations.length ? (
    <DockableOrganizationTreePanel
      position={dockPosition}
      organizations={visibleOrganizations}
      activeScope={activeScope}
      selectedId={stringParam('organization_id')}
      onSelect={organizationId => updateFilter('organization_id', organizationId)}
      onClear={() => updateFilter('organization_id', '')}
    />
  ) : null

  const workspace = (
    <ResourceWorkspace
        title={t('fleet.title')}
        countLabel={`${t('common.total')} ${pagination.total}`}
        filters={filters}
        state={state}
        table={(
          <ResourceTable
            rows={fleets}
            rowKey={fleet => fleet.id}
            columns={columns}
            empty={<ResourceEmptyState label={t('fleet.no_data')} />}
          />
        )}
        pagination={(
          <ResourcePagination
            pagination={pagination}
            pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS}
            onPageChange={page => updateQuery({ ...query, page })}
            onPageSizeChange={pageSize => updateQuery(resetResourcePage({ ...query, page_size: pageSize }))}
          />
        )}
        drawer={drawer}
      />
  )

  return (
    <div className="page">
      <ResourceWorkspaceDockLayout dockPosition={dockPosition} dockPanel={dockPanel}>
        {workspace}
      </ResourceWorkspaceDockLayout>
    </div>
  )
}
