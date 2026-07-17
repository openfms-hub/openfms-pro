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
  ResourceWorkspaceDockLayout,
  useResourceFilterDraft,
  type ResourceColumn,
} from '../components/resource'
import { DockableOrganizationTreePanel } from '../components/organization'
import { FieldHint } from '../components/FieldHint'
import { NoScopeState } from '../components/ScopeState'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import type { Fleet, Pagination, ResourceListParams, VehicleAsset } from '../types'

const defaultPageSize = 20
const defaultSort = 'last_seen_at:desc'
const VEHICLE_BRAND_OPTIONS = ['东风', '福田', '江铃', '依维柯', 'Toyota', 'Mercedes-Benz', 'Volvo']
const VEHICLE_MODEL_OPTIONS = ['厢式货车', '冷链车', '牵引车', '4G MDVR 运营车', 'Dashcam 网约车', 'Camry', 'Hiace', 'Actros']
const VEHICLE_COLOR_OPTIONS = ['白色', '银色', '蓝色', '黄色', '黑色', '红色']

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

function requiredLabel(label: string) {
  return <>{label}<span className="required-mark">*</span></>
}

function withCurrentOption(options: string[], current?: string | null) {
  return current && !options.includes(current) ? [current, ...options] : options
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
  const [formError, setFormError] = useState('')
  const [saving, setSaving] = useState(false)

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
    setSaving(true)
    setFormError('')
    const plateNo = (editing.plate_no || editing.plate || '').trim()
    const assetCode = editing.code?.trim() || ''
    const organizationID = editing.org_id || editing.fleet_id || ''
    if (!plateNo || (!editing.id && !assetCode) || !organizationID) {
      setFormError(t('vehicle.required_fields'))
      setSaving(false)
      return
    }
    const payload = {
      plate_no: plateNo,
      plate: plateNo,
      code: editing.id ? undefined : assetCode,
      name: editing.name?.trim() || plateNo,
      org_id: organizationID,
      fleet_id: organizationID,
      vin: editing.vin?.trim() || undefined,
      brand: editing.brand?.trim() || undefined,
      model: editing.model?.trim() || undefined,
      color: editing.color?.trim() || undefined,
      status: editing.status || 'active',
      lifecycle_status: editing.lifecycle_status || 'operating',
    }
    try {
      if (editing.id) {
        await updateVehicle(editing.id, payload)
      } else {
        await createVehicle(payload)
      }
      setShowForm(false)
      setEditing(null)
      load()
    } catch {
      setFormError(t('vehicle.operation_failed'))
    } finally {
      setSaving(false)
    }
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
          <button className="btn-secondary" type="button" onClick={() => { setFormError(''); setEditing(asset); setShowForm(true) }}>{t('vehicle.edit')}</button>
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
      <label className="field-inline">
        <span>{t('vehicle.status')}</span>
        <select
          aria-label={t('vehicle.status')}
          value={stringParam('status') || ''}
          onChange={event => updateFilter('status', event.target.value)}
        >
          <option value="">{t('common.all')}</option>
          <option value="active">active</option>
          <option value="inactive">inactive</option>
          <option value="archived">archived</option>
        </select>
      </label>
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
      actions={<button className="btn-primary" type="button" onClick={() => { setFormError(''); setEditing({ status: 'active', lifecycle_status: 'operating' }); setShowForm(true) }}>{t('vehicle.create')}</button>}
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
          <form className="modal modal-large modal-scrollable" onClick={event => event.stopPropagation()} onSubmit={event => { event.preventDefault(); void handleSave() }}>
            <h3>{editing?.id ? t('vehicle.edit') : t('vehicle.create')}</h3>
            <div className="driver-form-grid">
              <label className="modal-field">
                <span>{requiredLabel(t('vehicle.plate'))}<FieldHint text={t('vehicle.plate_help')} /></span>
                <input aria-label={t('vehicle.plate')} required value={editing?.plate_no || editing?.plate || ''} onChange={event => setEditing(previous => ({ ...previous, plate_no: event.target.value, plate: event.target.value }))} />
              </label>
              <label className="modal-field">
                <span>{t('vehicle.name')}<FieldHint text={t('vehicle.name_help')} /></span>
                <input aria-label={t('vehicle.name')} value={editing?.name || ''} onChange={event => setEditing(previous => ({ ...previous, name: event.target.value }))} />
              </label>
              <label className="modal-field">
                <span>{editing?.id ? t('vehicle.code') : requiredLabel(t('vehicle.code'))}<FieldHint text={t('vehicle.code_help')} /></span>
                <input aria-label={t('vehicle.code')} required={!editing?.id} disabled={!!editing?.id} value={editing?.code || ''} onChange={event => setEditing(previous => ({ ...previous, code: event.target.value }))} />
              </label>
              <label className="modal-field">
                <span>{requiredLabel(t('vehicle.fleet'))}<FieldHint text={t('vehicle.fleet_help')} /></span>
                <select aria-label={t('vehicle.fleet')} required value={editing?.org_id || editing?.fleet_id || ''} onChange={event => setEditing(previous => ({ ...previous, org_id: event.target.value || null, fleet_id: event.target.value || null }))}>
                  <option value="">{t('common.select')}</option>
                  {visibleOrganizations.map(organization => <option key={organization.id} value={organization.id}>{organization.name}</option>)}
                </select>
              </label>
              <label className="modal-field">
                <span>{t('vehicle.vin')}<FieldHint text={t('vehicle.vin_help')} /></span>
                <input aria-label={t('vehicle.vin')} value={editing?.vin || ''} onChange={event => setEditing(previous => ({ ...previous, vin: event.target.value }))} />
              </label>
              <label className="modal-field">
                <span>{t('vehicle.brand')}<FieldHint text={t('vehicle.brand_help')} /></span>
                <select aria-label={t('vehicle.brand')} value={editing?.brand || ''} onChange={event => setEditing(previous => ({ ...previous, brand: event.target.value }))}>
                  <option value="">{t('common.select')}</option>
                  {withCurrentOption(VEHICLE_BRAND_OPTIONS, editing?.brand).map(option => <option key={option} value={option}>{option}</option>)}
                </select>
              </label>
              <label className="modal-field">
                <span>{t('vehicle.model')}<FieldHint text={t('vehicle.model_help')} /></span>
                <select aria-label={t('vehicle.model')} value={editing?.model || ''} onChange={event => setEditing(previous => ({ ...previous, model: event.target.value }))}>
                  <option value="">{t('common.select')}</option>
                  {withCurrentOption(VEHICLE_MODEL_OPTIONS, editing?.model).map(option => <option key={option} value={option}>{option}</option>)}
                </select>
              </label>
              <label className="modal-field">
                <span>{t('vehicle.color')}<FieldHint text={t('vehicle.color_help')} /></span>
                <select aria-label={t('vehicle.color')} value={editing?.color || ''} onChange={event => setEditing(previous => ({ ...previous, color: event.target.value }))}>
                  <option value="">{t('common.select')}</option>
                  {withCurrentOption(VEHICLE_COLOR_OPTIONS, editing?.color).map(option => <option key={option} value={option}>{option}</option>)}
                </select>
              </label>
              <label className="modal-field">
                <span>{t('vehicle.status')}</span>
                <select aria-label={t('vehicle.status')} value={editing?.status || 'active'} onChange={event => setEditing(previous => ({ ...previous, status: event.target.value }))}>
                  <option value="active">active</option>
                  <option value="inactive">inactive</option>
                  <option value="archived">archived</option>
                </select>
              </label>
              <label className="modal-field">
                <span>{t('vehicle.lifecycle')}</span>
                <select aria-label={t('vehicle.lifecycle')} value={editing?.lifecycle_status || 'operating'} onChange={event => setEditing(previous => ({ ...previous, lifecycle_status: event.target.value }))}>
                  <option value="pending">pending</option>
                  <option value="operating">operating</option>
                  <option value="maintenance">maintenance</option>
                  <option value="retired">retired</option>
                </select>
              </label>
            </div>
            {formError ? <p className="error-banner">{formError}</p> : null}
            <div className="modal-actions">
              <button type="button" onClick={() => setShowForm(false)}>{t('common.cancel')}</button>
              <button type="submit" className="btn-primary" disabled={saving}>{t('common.save')}</button>
            </div>
          </form>
        </div>
      )}

      {scopeLoading || loading ? <p>{t('common.loading')}</p> : !hasBusinessScope ? <NoScopeState /> : pageOrganizationScope.outOfScope ? (
        <ResourceErrorState label={t('scope.out_of_scope')} />
      ) : (
        <ResourceWorkspaceDockLayout dockPosition={dockPosition} dockPanel={dockPanel}>
          {workspace}
        </ResourceWorkspaceDockLayout>
      )}
    </div>
  )
}
