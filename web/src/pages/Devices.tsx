import { useCallback, useState, useEffect, useMemo, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router-dom'
import { getAssetsPage, getDeviceModels, getDevicesPage, createDevice, deleteDevice } from '../api/client'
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
import { DockableOrganizationTreePanel } from '../components/organization'
import { FieldHint } from '../components/FieldHint'
import { NoScopeState } from '../components/ScopeState'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import type { Device, DeviceCreateInput, DeviceModel, Pagination, ResourceListParams, VehicleAsset } from '../types'
import { defaultIdentityTypeForProtocol, defaultProtocolForModel, fallbackDeviceModels, findModelByCode, modelLabel } from '../utils/deviceModels'

const defaultPageSize = 20
const defaultSort = 'last_seen_at:desc'

const emptyPagination: Pagination = {
  page: 1,
  page_size: defaultPageSize,
  total: 0,
  total_pages: 0,
}

const emptyCreateDevice: DeviceCreateInput = {
  name: '',
  serial_no: '',
  model_code: 'demo-jtt808-tracker',
  protocol_hint: 'jtt808',
  status: 'active',
  lifecycle_status: 'installed',
  primary_identity_type: 'terminal_id',
  primary_identity_value: '',
  bound_asset_id: '',
}

function requiredLabel(label: string) {
  return <>{label}<span className="required-mark">*</span></>
}

function apiErrorCode(error: unknown): string | undefined {
  const response = (error as { response?: { data?: { error?: { code?: string } } } })?.response
  return response?.data?.error?.code
}

function apiErrorMessage(error: unknown): string | undefined {
  const response = (error as { response?: { data?: { error?: { message?: string } } } })?.response
  return response?.data?.error?.message
}

function needsAttention(device: Device) {
  return device.status === 'offline' || device.status === 'inactive' || !device.bound_asset || !device.identities?.length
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
  const [assets, setAssets] = useState<VehicleAsset[]>([])
  const [deviceModels, setDeviceModels] = useState<DeviceModel[]>(fallbackDeviceModels)
  const [modelLoadFailed, setModelLoadFailed] = useState(false)
  const [createForm, setCreateForm] = useState<DeviceCreateInput | null>(null)
  const [saving, setSaving] = useState(false)
  const [formError, setFormError] = useState('')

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
      online_status: stringParam('online_status'),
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

  useEffect(() => {
    getDeviceModels({ status: 'active' })
      .then(models => {
        setDeviceModels(models.length ? models : fallbackDeviceModels)
        setModelLoadFailed(false)
      })
      .catch(() => {
        setDeviceModels(fallbackDeviceModels)
        setModelLoadFailed(true)
      })
  }, [])

  useEffect(() => {
    if (scopeLoading || !hasBusinessScope || pageOrganizationScope.outOfScope) return
    getAssetsPage({
      page: 1,
      page_size: 50,
      organization_id: pageOrganizationScope.organizationId,
      sort: 'created_at:desc',
    }).then(result => setAssets(result.items)).catch(() => setAssets([]))
  }, [scopeLoading, hasBusinessScope, pageOrganizationScope])

  const reloadDevices = async () => {
    const res = await getDevicesPage({
      page: currentPage,
      page_size: currentPageSize,
      keyword: stringParam('keyword'),
      status: stringParam('status'),
      online_status: stringParam('online_status'),
      device_type: stringParam('device_type'),
      protocol: stringParam('protocol'),
      binding_state: stringParam('binding_state'),
      organization_id: pageOrganizationScope.organizationId,
      sort: stringParam('sort') || defaultSort,
    })
    setDevices(res.items)
    setPagination(res.pagination)
  }

  const handleDelete = async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteDevice(id)
    setDevices(prev => prev.filter(d => d.id !== id))
  }

  const openCreateDevice = () => {
    const model = deviceModels[0] || fallbackDeviceModels[0]
    setFormError('')
    setCreateForm({
      ...emptyCreateDevice,
      model_code: model.model_code,
      protocol_hint: defaultProtocolForModel(model),
      primary_identity_type: defaultIdentityTypeForProtocol(defaultProtocolForModel(model)),
    })
  }

  const submitCreateDevice = async (event: FormEvent) => {
    event.preventDefault()
    if (!createForm) return
    setSaving(true)
    setFormError('')
    try {
      await createDevice({
        ...createForm,
        serial_no: createForm.serial_no?.trim() || undefined,
        model_code: createForm.model_code?.trim() || undefined,
        protocol_hint: createForm.protocol_hint?.trim() || undefined,
        primary_identity_type: createForm.primary_identity_type?.trim() || undefined,
        primary_identity_value: createForm.primary_identity_value?.trim() || undefined,
        bound_asset_id: createForm.bound_asset_id || undefined,
      })
      setCreateForm(null)
      await reloadDevices()
    } catch (error) {
      const code = apiErrorCode(error)
      setFormError(code ? t(`device.errors.${code}`, { defaultValue: apiErrorMessage(error) || t('device.operation_failed') }) : apiErrorMessage(error) || t('device.operation_failed'))
    } finally {
      setSaving(false)
    }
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

  const operationsSummary = useMemo(() => {
    const bound = devices.filter(device => !!device.bound_asset).length
    const unbound = devices.length - bound
    const attention = devices.filter(needsAttention).length
    const withoutIdentity = devices.filter(device => !device.identities?.length).length
    return { bound, unbound, attention, withoutIdentity }
  }, [devices])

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
        <span>{t('device.online_status')}</span>
        <select aria-label={t('device.online_status')} value={stringParam('online_status') || ''} onChange={event => updateFilter('online_status', event.target.value)}>
          <option value="">{t('common.filter')}</option>
          <option value="online">{t('device.online_online')}</option>
          <option value="offline">{t('device.online_offline')}</option>
          <option value="unknown">{t('device.online_unknown')}</option>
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
      actions={<button className="btn-primary" type="button" onClick={openCreateDevice}>{t('device.create')}</button>}
      filters={filters}
      bulkBar={<ResourceBulkBar selectedCount={selectedKeys.length} onClear={() => setSelectedKeys([])} />}
      state={pageOrganizationScope.outOfScope ? <ResourceErrorState label={t('scope.out_of_scope')} /> : undefined}
      table={
        <>
          <div className="operations-summary-grid" aria-label={t('device.operations_summary')}>
            <div><span>{t('device.summary_total')}</span><strong>{pagination.total}</strong></div>
            <div><span>{t('device.summary_bound')}</span><strong>{operationsSummary.bound}</strong></div>
            <div><span>{t('device.summary_unbound')}</span><strong>{operationsSummary.unbound}</strong></div>
            <div><span>{t('device.summary_attention')}</span><strong>{operationsSummary.attention}</strong></div>
            <div><span>{t('device.summary_no_identity')}</span><strong>{operationsSummary.withoutIdentity}</strong></div>
          </div>
          <ResourceTable
            rows={devices}
            rowKey={device => device.id}
            columns={columns}
            selectedKeys={selectedKeys}
            onSelectionChange={setSelectedKeys}
            empty={<ResourceEmptyState label={t('device.no_data')} />}
          />
        </>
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
      {createForm ? (
        <div className="modal-overlay" onClick={() => setCreateForm(null)}>
          <form className="modal modal-large modal-scrollable" onClick={event => event.stopPropagation()} onSubmit={submitCreateDevice}>
            <h3>{t('device.create')}</h3>
            {modelLoadFailed ? <p className="section-helper">{t('device.model_fallback_notice')}</p> : null}
            <div className="driver-form-grid">
              <label className="modal-field">
                <span>{requiredLabel(t('device.name'))}</span>
                <input required value={createForm.name} onChange={event => setCreateForm({ ...createForm, name: event.target.value })} />
              </label>
              <label className="modal-field">
                <span>{t('device_detail.serial_no')}<FieldHint text={t('device.serial_no_help')} /></span>
                <input placeholder="SN-20260716001" value={createForm.serial_no || ''} onChange={event => setCreateForm({ ...createForm, serial_no: event.target.value })} />
              </label>
              <label className="modal-field">
                <span>{requiredLabel(t('device.model'))}<FieldHint text={t('device.model_help')} /></span>
                <select required value={createForm.model_code || ''} onChange={event => {
                  const model = findModelByCode(deviceModels, event.target.value)
                  const protocol = defaultProtocolForModel(model, createForm.protocol_hint || 'jtt808')
                  setCreateForm({ ...createForm, model_code: event.target.value, protocol_hint: protocol, primary_identity_type: defaultIdentityTypeForProtocol(protocol) })
                }}>
                  {deviceModels.map(model => <option key={model.id} value={model.model_code}>{modelLabel(model)}</option>)}
                </select>
              </label>
              <label className="modal-field">
                <span>{t('device.type')}<FieldHint text={t('device.type_help')} /></span>
                <input disabled value={findModelByCode(deviceModels, createForm.model_code)?.device_type || '-'} />
              </label>
              <label className="modal-field">
                <span>{requiredLabel(t('device.protocol'))}</span>
                <select value={createForm.protocol_hint || 'jtt808'} onChange={event => setCreateForm({ ...createForm, protocol_hint: event.target.value, primary_identity_type: defaultIdentityTypeForProtocol(event.target.value) })}>
                  {(findModelByCode(deviceModels, createForm.model_code)?.supported_protocols || ['jtt808']).map(protocol => (
                    <option key={protocol} value={protocol}>{protocol === 'jtt808' ? t('device.protocol_jtt808') : protocol === 'teltonika_fmb' ? t('device.protocol_teltonika_fmb') : protocol}</option>
                  ))}
                </select>
              </label>
              <label className="modal-field">
                <span>{requiredLabel(t('device_detail.identity_type'))}</span>
                <select value={createForm.primary_identity_type || 'terminal_id'} onChange={event => setCreateForm({ ...createForm, primary_identity_type: event.target.value })}>
                  <option value="terminal_id">terminal_id</option>
                  <option value="imei">imei</option>
                  <option value="phone">phone</option>
                  <option value="msisdn">msisdn</option>
                  <option value="client_id">client_id</option>
                  <option value="vendor_device_id">vendor_device_id</option>
                </select>
              </label>
              <label className="modal-field">
                <span>{requiredLabel(t('device_detail.identity_raw'))}<FieldHint text={t('device.raw_value_help')} /></span>
                <input required placeholder="013800001001 / 867123456789012" value={createForm.primary_identity_value || ''} onChange={event => setCreateForm({ ...createForm, primary_identity_value: event.target.value })} />
              </label>
              <label className="modal-field">
                <span>{t('device.status')}</span>
                <select value={createForm.status || 'active'} onChange={event => setCreateForm({ ...createForm, status: event.target.value })}>
                  <option value="active">{t('device.status_active')}</option>
                  <option value="inactive">{t('device.status_inactive')}</option>
                  <option value="suspended">suspended</option>
                  <option value="retired">retired</option>
                </select>
              </label>
              <label className="modal-field">
                <span>{t('device_detail.lifecycle')}</span>
                <select value={createForm.lifecycle_status || 'installed'} onChange={event => setCreateForm({ ...createForm, lifecycle_status: event.target.value })}>
                  <option value="inventory">inventory</option>
                  <option value="installed">installed</option>
                  <option value="repair">repair</option>
                  <option value="lost">lost</option>
                  <option value="retired">retired</option>
                </select>
              </label>
              <label className="modal-field">
                <span>{t('device_detail.bound_asset')}</span>
                <select value={createForm.bound_asset_id || ''} onChange={event => setCreateForm({ ...createForm, bound_asset_id: event.target.value })}>
                  <option value="">{t('common.select')}</option>
                  {assets.map(asset => (
                    <option key={asset.id} value={asset.id}>{asset.plate_no || asset.name || asset.code}</option>
                  ))}
                </select>
              </label>
            </div>
            {formError ? <p className="error-banner">{formError}</p> : null}
            <div className="modal-actions">
              <button type="button" onClick={() => setCreateForm(null)}>{t('common.cancel')}</button>
              <button className="btn-primary" type="submit" disabled={saving}>{t('common.save')}</button>
            </div>
          </form>
        </div>
      ) : null}
    </div>
  )
}
