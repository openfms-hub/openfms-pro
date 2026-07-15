import { useCallback, useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router-dom'
import { createVehicle, deleteVehicle, getAssetsPage, getFleets, updateVehicle } from '../api/client'
import {
  buildResourceSearchParams,
  parseResourceQuery,
  resetResourcePage,
  RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceBulkBar,
  ResourceDrawer,
  ResourceEmptyState,
  ResourceErrorState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  useResourceFilterDraft,
  type ResourceColumn,
} from '../components/resource'
import { DockableOrganizationTreePanel, PageOrganizationTreeFilter } from '../components/organization'
import { NoScopeState } from '../components/ScopeState'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import type { Fleet, Pagination, ResourceListParams, VehicleAsset } from '../types'

const defaultPageSize = 20
const defaultSort = 'last_seen_at:desc'

const emptyPagination: Pagination = {
  page: 1,
  page_size: defaultPageSize,
  total: 0,
  total_pages: 0,
}

function formatDate(value?: string | null) {
  if (!value) return '-'
  return new Date(value).toLocaleString()
}

function valueOrDash(value?: string | number | null) {
  return value === undefined || value === null || value === '' ? '-' : value
}

export default function Vehicles() {
  const { t } = useTranslation()
  const { scope, activeScope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const { dockPosition } = useOrganizationTreeDockPreference()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(
    () => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }),
    [searchParams],
  )
  const [vehicles, setVehicles] = useState<VehicleAsset[]>([])
  const [fleets, setFleets] = useState<Fleet[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [selectedKeys, setSelectedKeys] = useState<string[]>([])
  const [drawerAsset, setDrawerAsset] = useState<VehicleAsset | null>(null)
  const [editing, setEditing] = useState<Partial<VehicleAsset> | null>(null)
  const [showForm, setShowForm] = useState(false)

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

  const load = useCallback(async () => {
    if (!hasBusinessScope) {
      setVehicles([])
      setFleets([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    if (pageOrganizationScope.outOfScope) {
      setVehicles([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    try {
      const [assetPage, fleetRows] = await Promise.all([
        getAssetsPage({
          page: currentPage,
          page_size: currentPageSize,
          keyword: stringParam('keyword'),
          status: stringParam('status'),
          organization_id: pageOrganizationScope.organizationId,
          online_status: stringParam('online_status'),
          motion_status: stringParam('motion_status'),
          has_open_alerts: stringParam('has_open_alerts'),
          sort: stringParam('sort') || defaultSort,
        }),
        getFleets(),
      ])
      setVehicles(assetPage.items)
      setPagination(assetPage.pagination)
      setFleets(Array.isArray(fleetRows) ? fleetRows : [])
    } catch {
      setVehicles([])
      setPagination(emptyPagination)
    }
    setLoading(false)
  }, [currentPage, currentPageSize, hasBusinessScope, pageOrganizationScope, query])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, load])

  useEffect(() => {
    setSelectedKeys(keys => keys.filter(key => vehicles.some(asset => asset.id === key)))
    setDrawerAsset(asset => asset && vehicles.some(item => item.id === asset.id) ? asset : null)
  }, [vehicles])

  const resetFilters = () => {
    updateQuery(resetResourcePage({
      page_size: currentPageSize,
      sort: stringParam('sort') || defaultSort,
    }))
  }

  const handleSave = async () => {
    if (!editing) return
    if (editing.id) {
      await updateVehicle(editing.id, editing)
    } else {
      await createVehicle(editing)
    }
    setShowForm(false)
    setEditing(null)
    load()
  }

  const handleDelete = useCallback(async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteVehicle(id)
    load()
  }, [load, t])

  const columns = useMemo<ResourceColumn<VehicleAsset>[]>(() => [
    {
      key: 'asset',
      header: t('vehicle.name'),
      render: asset => (
        <div className="resource-asset-cell">
          <strong>
            <Link className="text-link" to={`/assets/${asset.id}`}>
              {asset.plate_no || asset.name || asset.code || asset.id}
            </Link>
          </strong>
          <span className="muted-count">{asset.code || '-'}</span>
        </div>
      ),
    },
    { key: 'type', header: t('vehicle.lifecycle'), render: asset => asset.asset_type || 'vehicle' },
    {
      key: 'org',
      header: t('vehicle.fleet'),
      render: asset => asset.org_name || fleets.find(fleet => fleet.id === asset.org_id)?.name || '-',
    },
    {
      key: 'online',
      header: t('asset_workspace.online_status'),
      render: asset => <span className={`badge badge-${asset.online_status || 'unknown'}`}>{asset.online_status || 'unknown'}</span>,
    },
    { key: 'motion', header: t('asset_workspace.motion_status'), render: asset => asset.motion_status || 'unknown' },
    { key: 'last_seen', header: t('asset_workspace.last_seen'), render: asset => formatDate(asset.last_telemetry_at) },
    { key: 'devices', header: t('resource.bound_devices'), render: asset => asset.bound_device_count ?? 0 },
    { key: 'alerts', header: t('resource.open_alerts'), render: asset => asset.open_alert_count ?? 0 },
    {
      key: 'actions',
      header: t('common.action'),
      render: asset => (
        <div className="table-actions">
          <button className="btn-secondary" type="button" onClick={() => setDrawerAsset(asset)}>{t('asset_workspace.inspect')}</button>
          <Link className="text-link" to={`/assets/${asset.id}`}>{t('asset_detail.profile')}</Link>
          <Link className="text-link" to={`/tracks?asset_id=${asset.id}`}>{t('asset_detail.view_track')}</Link>
          <button className="btn-secondary" type="button" onClick={() => { setEditing(asset); setShowForm(true) }}>{t('vehicle.edit')}</button>
          <button className="btn-danger" type="button" onClick={() => handleDelete(asset.id)}>{t('vehicle.delete')}</button>
        </div>
      ),
    },
  ], [fleets, handleDelete, t])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={draftValue('keyword')}
          onChange={event => setDraftValue('keyword', event.target.value)}
          placeholder={t('vehicle.name')}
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
        <span>{t('asset_workspace.online_status')}</span>
        <select
          aria-label={t('asset_workspace.online_status')}
          value={stringParam('online_status') || ''}
          onChange={event => updateFilter('online_status', event.target.value)}
        >
          <option value="">{t('status.online_count')}</option>
          <option value="online">{t('status.online')}</option>
          <option value="offline">{t('status.offline')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('asset_workspace.motion_status')}</span>
        <select
          aria-label={t('asset_workspace.motion_status')}
          value={stringParam('motion_status') || ''}
          onChange={event => updateFilter('motion_status', event.target.value)}
        >
          <option value="">{t('common.filter')}</option>
          <option value="moving">moving</option>
          <option value="stopped">stopped</option>
          <option value="idle">idle</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('asset_workspace.has_open_alerts')}</span>
        <select
          aria-label={t('asset_workspace.has_open_alerts')}
          value={stringParam('has_open_alerts') || ''}
          onChange={event => updateFilter('has_open_alerts', event.target.value)}
        >
          <option value="">{t('asset_workspace.all_alert_states')}</option>
          <option value="true">{t('asset_workspace.alerting_only')}</option>
          <option value="false">{t('asset_workspace.no_open_alerts')}</option>
        </select>
      </label>
      <button className="btn-primary" type="submit">{t('common.filter')}</button>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </form>
  )

  const drawer = drawerAsset ? (
    <ResourceDrawer title={t('asset_workspace.drawer_title')} onClose={() => setDrawerAsset(null)}>
      <div className="detail-grid">
        <div><span>{t('vehicle.name')}</span><strong>{valueOrDash(drawerAsset.plate_no || drawerAsset.name || drawerAsset.code)}</strong></div>
        <div><span>{t('vehicle.fleet')}</span><strong>{valueOrDash(drawerAsset.org_name || fleets.find(fleet => fleet.id === drawerAsset.org_id)?.name)}</strong></div>
        <div><span>{t('asset_workspace.online_status')}</span><strong>{valueOrDash(drawerAsset.online_status)}</strong></div>
        <div><span>{t('asset_workspace.motion_status')}</span><strong>{valueOrDash(drawerAsset.motion_status)}</strong></div>
        <div><span>{t('asset_workspace.last_seen')}</span><strong>{formatDate(drawerAsset.last_telemetry_at)}</strong></div>
        <div><span>{t('resource.bound_devices')}</span><strong>{drawerAsset.bound_device_count ?? 0}</strong></div>
        <div><span>{t('resource.open_alerts')}</span><strong>{drawerAsset.open_alert_count ?? 0}</strong></div>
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
      title={t('vehicle.title')}
      countLabel={`${t('common.total')} ${pagination.total}`}
      actions={<button className="btn-primary" type="button" onClick={() => { setEditing({}); setShowForm(true) }}>{t('vehicle.create')}</button>}
      filters={filters}
      bulkBar={<ResourceBulkBar selectedCount={selectedKeys.length} onClear={() => setSelectedKeys([])} />}
      table={
        <ResourceTable
          rows={vehicles}
          rowKey={asset => asset.id}
          columns={columns}
          selectedKeys={selectedKeys}
          onSelectionChange={setSelectedKeys}
          empty={<ResourceEmptyState label={t('vehicle.no_data')} />}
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
      drawer={drawer}
    />
  )

  return (
    <div className="page">
      {showForm && (
        <div className="modal-overlay" onClick={() => setShowForm(false)}>
          <div className="modal" onClick={event => event.stopPropagation()}>
            <h3>{editing?.id ? t('vehicle.edit') : t('vehicle.create')}</h3>
            <input
              placeholder={t('vehicle.plate')}
              value={editing?.plate_no || editing?.plate || ''}
              onChange={event => setEditing(previous => ({ ...previous, plate_no: event.target.value, plate: event.target.value }))}
            />
            <input
              placeholder={t('vehicle.name')}
              value={editing?.name || ''}
              onChange={event => setEditing(previous => ({ ...previous, name: event.target.value }))}
            />
            <input
              placeholder={t('vehicle.model')}
              value={editing?.model || ''}
              onChange={event => setEditing(previous => ({ ...previous, model: event.target.value }))}
            />
            <select
              value={editing?.org_id || ''}
              onChange={event => setEditing(previous => ({ ...previous, org_id: event.target.value || null, fleet_id: event.target.value || null }))}
            >
              <option value="">{t('fleet.title')} - {t('common.select')}</option>
              {fleets.map(fleet => <option key={fleet.id} value={fleet.id}>{fleet.name}</option>)}
            </select>
            <div className="modal-actions">
              <button type="button" onClick={() => setShowForm(false)}>{t('common.cancel')}</button>
              <button type="button" className="btn-primary" onClick={handleSave}>{t('common.save')}</button>
            </div>
          </div>
        </div>
      )}

      {scopeLoading || loading ? <p>{t('common.loading')}</p> : !hasBusinessScope ? <NoScopeState /> : pageOrganizationScope.outOfScope ? (
        <ResourceErrorState label={t('scope.out_of_scope')} />
      ) : (
        dockPanel ? (
          <div className={`resource-workspace-dock-layout dock-${dockPosition}`}>
            {dockPosition === 'left' && dockPanel}
            <div className="resource-workspace-dock-main">{workspace}</div>
            {dockPosition === 'right' && dockPanel}
          </div>
        ) : workspace
      )}
    </div>
  )
}
