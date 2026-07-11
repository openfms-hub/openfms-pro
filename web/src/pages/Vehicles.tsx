import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { createVehicle, deleteVehicle, getAssetsPage, getFleets, updateVehicle } from '../api/client'
import {
  ResourceDrawer,
  ResourceEmptyState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  type ResourceColumn,
} from '../components/resource'
import { NoScopeState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { Fleet, Pagination, VehicleAsset } from '../types'

const pageSize = 20

const emptyPagination: Pagination = {
  page: 1,
  page_size: pageSize,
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
  const { scope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const [vehicles, setVehicles] = useState<VehicleAsset[]>([])
  const [fleets, setFleets] = useState<Fleet[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [organizationID, setOrganizationID] = useState('')
  const [onlineStatus, setOnlineStatus] = useState('')
  const [motionStatus, setMotionStatus] = useState('')
  const [hasOpenAlerts, setHasOpenAlerts] = useState('')
  const [selectedKeys, setSelectedKeys] = useState<string[]>([])
  const [drawerAsset, setDrawerAsset] = useState<VehicleAsset | null>(null)
  const [editing, setEditing] = useState<Partial<VehicleAsset> | null>(null)
  const [showForm, setShowForm] = useState(false)

  const load = async () => {
    if (!hasBusinessScope) {
      setVehicles([])
      setFleets([])
      setPagination(emptyPagination)
      setLoading(false)
      return
    }
    setLoading(true)
    try {
      const [assetPage, fleetRows] = await Promise.all([
        getAssetsPage({
          page,
          page_size: pageSize,
          keyword: keyword || undefined,
          organization_id: organizationID || undefined,
          online_status: onlineStatus || undefined,
          motion_status: motionStatus || undefined,
          has_open_alerts: hasOpenAlerts || undefined,
          sort: 'last_seen_at:desc',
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
  }

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, hasBusinessScope, page, keyword, organizationID, onlineStatus, motionStatus, hasOpenAlerts])

  useEffect(() => {
    setSelectedKeys(keys => keys.filter(key => vehicles.some(asset => asset.id === key)))
    setDrawerAsset(asset => asset && vehicles.some(item => item.id === asset.id) ? asset : null)
  }, [vehicles])

  const resetFilters = () => {
    setKeyword('')
    setOrganizationID('')
    setOnlineStatus('')
    setMotionStatus('')
    setHasOpenAlerts('')
    setPage(1)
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

  const handleDelete = async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteVehicle(id)
    load()
  }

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
  ], [fleets, t])

  const filters = (
    <>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={keyword}
          onChange={event => { setKeyword(event.target.value); setPage(1) }}
          placeholder={t('vehicle.name')}
        />
      </label>
      {scope?.organizations.length ? (
        <label className="field-inline">
          <span>{t('scope.organization_filter')}</span>
          <select
            aria-label={t('scope.organization_filter')}
            value={organizationID}
            onChange={event => { setOrganizationID(event.target.value); setPage(1) }}
          >
            <option value="">{t('scope.all_organizations')}</option>
            {scope.organizations.map(org => (
              <option key={org.id} value={org.id}>{org.name}</option>
            ))}
          </select>
        </label>
      ) : null}
      <label className="field-inline">
        <span>{t('asset_workspace.online_status')}</span>
        <select
          aria-label={t('asset_workspace.online_status')}
          value={onlineStatus}
          onChange={event => { setOnlineStatus(event.target.value); setPage(1) }}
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
          value={motionStatus}
          onChange={event => { setMotionStatus(event.target.value); setPage(1) }}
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
          value={hasOpenAlerts}
          onChange={event => { setHasOpenAlerts(event.target.value); setPage(1) }}
        >
          <option value="">{t('asset_workspace.all_alert_states')}</option>
          <option value="true">{t('asset_workspace.alerting_only')}</option>
          <option value="false">{t('asset_workspace.no_open_alerts')}</option>
        </select>
      </label>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </>
  )

  const drawer = drawerAsset ? (
    <ResourceDrawer title={t('asset_workspace.drawer_title')}>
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

      {scopeLoading || loading ? <p>{t('common.loading')}</p> : !hasBusinessScope ? <NoScopeState /> : (
        <ResourceWorkspace
          title={t('vehicle.title')}
          countLabel={`${t('common.total')} ${pagination.total}`}
          actions={<button className="btn-primary" type="button" onClick={() => { setEditing({}); setShowForm(true) }}>{t('vehicle.create')}</button>}
          filters={filters}
          bulkBar={selectedKeys.length > 0 ? (
            <div className="resource-bulk-bar">
              <span>{t('resource.selected_count')} {selectedKeys.length}</span>
            </div>
          ) : undefined}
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
          pagination={<ResourcePagination pagination={pagination} onPageChange={setPage} />}
          drawer={drawer}
        />
      )}
    </div>
  )
}
