import { useCallback, useState, useEffect, useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router-dom'
import { getDevicesPage, deleteDevice } from '../api/client'
import {
  buildResourceSearchParams,
  parseResourceQuery,
  resetResourcePage,
  RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceBulkBar,
  ResourceEmptyState,
  ResourcePagination,
  ResourceErrorState,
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
import type { Device, Pagination, ResourceListParams } from '../types'

const defaultPageSize = 20
const defaultSort = 'last_seen_at:desc'

const emptyPagination: Pagination = {
  page: 1,
  page_size: defaultPageSize,
  total: 0,
  total_pages: 0,
}

export default function Devices() {
  const { t } = useTranslation()
  const { scope, activeScope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const { dockPosition } = useOrganizationTreeDockPreference()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(
    () => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }),
    [searchParams],
  )
  const [devices, setDevices] = useState<Device[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [selectedKeys, setSelectedKeys] = useState<string[]>([])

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

  const updateQuery = useCallback((nextQuery: ResourceListParams) => {
    setSearchParams(buildResourceSearchParams(nextQuery))
  }, [setSearchParams])
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword'])
  const submitFilters = () => updateQuery(applyDraft(query))

  const updateFilter = (key: string, value: string) => {
    updateQuery(resetResourcePage({
      ...query,
      [key]: value || undefined,
    }))
  }

  useEffect(() => {
    if (scopeLoading) return
    if (!hasBusinessScope) {
      setDevices([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    if (pageOrganizationScope.outOfScope) {
      setDevices([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    getDevicesPage({
      page: currentPage,
      page_size: currentPageSize,
      keyword: stringParam('keyword'),
      status: stringParam('status'),
      device_type: stringParam('device_type'),
      protocol: stringParam('protocol'),
      binding_state: stringParam('binding_state'),
      organization_id: pageOrganizationScope.organizationId,
      sort: stringParam('sort') || defaultSort,
    }).then(res => {
      setDevices(res.items)
      setPagination(res.pagination)
    }).catch(() => {
      setDevices([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
    }).finally(() => setLoading(false))
  }, [scopeLoading, hasBusinessScope, pageOrganizationScope, currentPage, currentPageSize, query])

  useEffect(() => {
    setSelectedKeys(keys => keys.filter(key => devices.some(device => device.id === key)))
  }, [devices])

  const handleDelete = async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteDevice(id)
    setDevices(prev => prev.filter(d => d.id !== id))
  }

  const resetFilters = () => {
    updateQuery(resetResourcePage({
      page_size: currentPageSize,
      sort: stringParam('sort') || defaultSort,
    }))
  }

  const columns = useMemo<ResourceColumn<Device>[]>(() => [
    {
      key: 'name',
      header: t('device.name'),
      render: device => (
        <Link className="text-link" to={`/devices/${device.id}`}>
          {device.name || device.device_id}
        </Link>
      ),
    },
    { key: 'model', header: t('device.model'), render: device => device.model_code || '-' },
    { key: 'type', header: t('device.type'), render: device => device.device_type || '-' },
    { key: 'protocol', header: t('device.protocol'), render: device => device.protocol_hint || device.protocol || '-' },
    {
      key: 'status',
      header: t('device.status'),
      render: device => <span className={`badge badge-${device.status}`}>{device.status}</span>,
    },
    { key: 'asset', header: t('device.asset'), render: device => device.bound_asset?.name || device.bound_asset?.code || '-' },
    {
      key: 'actions',
      header: t('common.action'),
      render: device => <button className="btn-danger" onClick={() => handleDelete(device.id)}>{t('device.delete')}</button>,
    },
  ], [t])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          className="search-input"
          placeholder={t('device.search')}
          value={draftValue('keyword')}
          onChange={event => setDraftValue('keyword', event.target.value)}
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
        <span>{t('device.status')}</span>
        <select aria-label={t('device.status')} value={stringParam('status') || ''} onChange={event => updateFilter('status', event.target.value)}>
          <option value="">{t('common.filter')}</option>
          <option value="active">{t('device.status_active')}</option>
          <option value="inactive">{t('device.status_inactive')}</option>
          <option value="offline">{t('device.status_offline')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('device.type')}</span>
        <select aria-label={t('device.type')} value={stringParam('device_type') || ''} onChange={event => updateFilter('device_type', event.target.value)}>
          <option value="">{t('common.filter')}</option>
          <option value="gps_tracker">{t('device.type_gps_tracker')}</option>
          <option value="mdvr">{t('device.type_mdvr')}</option>
          <option value="dashcam">{t('device.type_dashcam')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('device.protocol')}</span>
        <select aria-label={t('device.protocol')} value={stringParam('protocol') || ''} onChange={event => updateFilter('protocol', event.target.value)}>
          <option value="">{t('common.filter')}</option>
          <option value="jtt808">{t('device.protocol_jtt808')}</option>
          <option value="teltonika_fmb">{t('device.protocol_teltonika_fmb')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('device.asset')}</span>
        <select aria-label={t('device.asset')} value={stringParam('binding_state') || ''} onChange={event => updateFilter('binding_state', event.target.value)}>
          <option value="">{t('common.filter')}</option>
          <option value="bound">{t('device.binding_bound')}</option>
          <option value="unbound">{t('device.binding_unbound')}</option>
        </select>
      </label>
      <button className="btn-primary" type="submit">{t('common.filter')}</button>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
    </form>
  )

  const showInitialLoading = scopeLoading || (loading && devices.length === 0 && !stringParam('keyword'))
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
      title={t('device.title')}
      countLabel={`${t('common.total')} ${pagination.total}`}
      filters={filters}
      bulkBar={<ResourceBulkBar selectedCount={selectedKeys.length} onClear={() => setSelectedKeys([])} />}
      state={pageOrganizationScope.outOfScope ? <ResourceErrorState label={t('scope.out_of_scope')} /> : undefined}
      table={
        <ResourceTable
          rows={devices}
          rowKey={device => device.id}
          columns={columns}
          selectedKeys={selectedKeys}
          onSelectionChange={setSelectedKeys}
          empty={<ResourceEmptyState label={t('device.no_data')} />}
        />
      }
      pagination={(
        <ResourcePagination
          pagination={pagination}
          onPageChange={nextPage => updateQuery({ ...query, page: nextPage })}
          pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS}
          onPageSizeChange={nextPageSize => updateQuery(resetResourcePage({ ...query, page_size: nextPageSize }))}
        />
      )}
    />
  )

  return (
    <div className="page">
      {showInitialLoading ? (
        <>
          <div className="page-header">
            <h2>{t('device.title')}</h2>
            <input
              className="search-input"
              placeholder={t('device.search')}
              value={draftValue('keyword')}
              onChange={event => setDraftValue('keyword', event.target.value)}
            />
          </div>
          <p>{t('common.loading')}</p>
        </>
      ) : !hasBusinessScope ? <NoScopeState /> : (
        <ResourceWorkspaceDockLayout dockPosition={dockPosition} dockPanel={dockPanel}>
          {workspace}
        </ResourceWorkspaceDockLayout>
      )}
    </div>
  )
}
