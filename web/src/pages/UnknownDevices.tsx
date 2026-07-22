import { useCallback, useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router-dom'
import {
  blockUnknownDevice,
  claimUnknownDeviceAsExistingDevice,
  claimUnknownDeviceAsNewDevice,
  getAssetsPage,
  getDeviceModels,
  getUnknownDevice,
  getUnknownDevicesPage,
  ignoreUnknownDevice,
} from '../api/client'
import {
  buildResourceSearchParams,
  parseResourceQuery,
  resetResourcePage,
  RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceBulkBar,
  ResourceEmptyState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  useResourceFilterDraft,
  type ResourceColumn,
} from '../components/resource'
import { FieldHint } from '../components/FieldHint'
import { PermissionDeniedState } from '../components/ScopeState'
import { useAuth } from '../hooks/useAuth'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { DeviceModel, Pagination, ResourceListParams, UnknownDevice, UnknownDeviceDetail, VehicleAsset } from '../types'
import { defaultProtocolForModel, fallbackDeviceModels, findModelByCode, modelLabel } from '../utils/deviceModels'

type ClaimMode = 'new_device' | 'existing_device'

type ClaimDraft = {
  unknown: UnknownDeviceDetail
  mode: ClaimMode
  deviceName: string
  modelCode: string
  serialNo: string
  protocolHint: string
  status: string
  lifecycleStatus: string
  existingDeviceId: string
  assetId: string
  assetBindingRole: string
}

const assetBindingRoleOptions = ['auxiliary_tracker', 'video_device', 'fuel_sensor', 'temperature_sensor', 'driver_terminal', 'primary_tracker']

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

function seenCount(device: UnknownDevice) {
  return device.seen_count ?? device.observation_count ?? 0
}

function defaultModelForProtocol(models: DeviceModel[], protocol?: string | null) {
  return models.find(model => model.supported_protocols?.includes(protocol || ''))?.model_code || models[0]?.model_code || 'demo-jtt808-tracker'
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

function appendQuery(path: string, params: Record<string, string | undefined>) {
  const [base, existing] = path.split('?')
  const search = new URLSearchParams(existing || '')
  Object.entries(params).forEach(([key, value]) => {
    if (value) search.set(key, value)
  })
  const query = search.toString()
  return query ? `${base}?${query}` : base
}

export default function UnknownDevices() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const { loading: scopeLoading, hasTenantScope } = useOrganizationScope()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(
    () => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }),
    [searchParams],
  )
  const [devices, setDevices] = useState<UnknownDevice[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [selectedKeys, setSelectedKeys] = useState<string[]>([])
  const [loading, setLoading] = useState(true)
  const [claimDraft, setClaimDraft] = useState<ClaimDraft | null>(null)
  const [claimAssets, setClaimAssets] = useState<VehicleAsset[]>([])
  const [deviceModels, setDeviceModels] = useState<DeviceModel[]>(fallbackDeviceModels)
  const [modelLoadFailed, setModelLoadFailed] = useState(false)
  const [claimError, setClaimError] = useState('')
  const [lastClaimedDeviceId, setLastClaimedDeviceId] = useState<string | null>(null)
  const [lastClaimedIdentity, setLastClaimedIdentity] = useState('')
  const [autoClaimOpened, setAutoClaimOpened] = useState('')

  const stringParam = (key: string) => {
    const value = query[key]
    return typeof value === 'string' && value !== '' ? value : undefined
  }

  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const canWriteUnknown = Boolean(user?.permissions.includes('unknown_device:write'))
  const returnTo = stringParam('return_to')
  const returnKeyword = stringParam('return_keyword')
  const returnHref = returnTo ? appendQuery(returnTo, { keyword: lastClaimedIdentity || returnKeyword || stringParam('keyword') }) : ''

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

  const load = useCallback(() => {
    if (!hasTenantScope) {
      setDevices([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    getUnknownDevicesPage({
      page: currentPage,
      page_size: currentPageSize,
      status: stringParam('status'),
      protocol: stringParam('protocol'),
      keyword: stringParam('keyword'),
      sort: stringParam('sort') || defaultSort,
    })
      .then(res => {
        setDevices(res.items)
        setPagination(res.pagination)
      })
      .catch(() => {
        setDevices([])
        setPagination({ ...emptyPagination, page_size: currentPageSize })
      })
      .finally(() => setLoading(false))
  }, [hasTenantScope, currentPage, currentPageSize, query])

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
    if (!scopeLoading) load()
  }, [scopeLoading, load])

  useEffect(() => {
    setSelectedKeys(keys => keys.filter(key => devices.some(device => device.id === key)))
  }, [devices])

  useEffect(() => {
    const claimID = stringParam('claim_id')
    if (!claimID || autoClaimOpened === claimID || !devices.length || !canWriteUnknown) return
    const target = devices.find(device => device.id === claimID)
    if (!target) return
    setAutoClaimOpened(claimID)
    void openClaim(target)
  }, [devices, autoClaimOpened, canWriteUnknown, query])

  const updateRow = (updated?: UnknownDevice) => {
    if (!updated?.id) {
      load()
      return
    }
    setDevices(prev => prev.map(item => item.id === updated.id ? updated : item))
  }

  const handleIgnore = async (id: string) => {
    updateRow(await ignoreUnknownDevice(id))
  }

  const handleBlock = async (id: string) => {
    updateRow(await blockUnknownDevice(id))
  }

  const openClaim = async (device: UnknownDevice) => {
    let detail: UnknownDeviceDetail = device
    let assets: VehicleAsset[] = []
    setClaimError('')
    try {
      detail = await getUnknownDevice(device.id)
    } catch {
      detail = device
    }
    try {
      const assetPage = await getAssetsPage({ page: 1, page_size: 100, sort: 'created_at:desc' })
      assets = assetPage.items
    } catch {
      assets = []
    }
    const modelCode = defaultModelForProtocol(deviceModels, detail.protocol)
    const model = findModelByCode(deviceModels, modelCode)
    setClaimAssets(assets)
    setClaimDraft({
      unknown: detail,
      mode: 'new_device',
      deviceName: '',
      modelCode,
      serialNo: '',
      protocolHint: defaultProtocolForModel(model, detail.protocol || 'jtt808'),
      status: 'active',
      lifecycleStatus: 'installed',
      existingDeviceId: '',
      assetId: '',
      assetBindingRole: 'auxiliary_tracker',
    })
  }

  const handleClaim = async () => {
    if (!claimDraft) return
    setClaimError('')
    try {
      if (claimDraft.mode === 'new_device') {
        const deviceName = claimDraft.deviceName.trim()
        if (!deviceName) {
          setClaimError(t('unknown_device.claim_required'))
          return
        }
        const updated = await claimUnknownDeviceAsNewDevice(claimDraft.unknown.id, {
          device: {
            name: deviceName,
            model_code: claimDraft.modelCode.trim() || undefined,
            serial_no: claimDraft.serialNo.trim() || undefined,
            protocol_hint: claimDraft.protocolHint.trim() || undefined,
            status: claimDraft.status || 'active',
            lifecycle_status: claimDraft.lifecycleStatus || 'installed',
          },
          identity: {
            status: 'verified',
          },
          ...(claimDraft.assetId.trim()
            ? { asset_binding: { asset_id: claimDraft.assetId.trim(), binding_role: claimDraft.assetBindingRole || 'auxiliary_tracker' } }
            : {}),
        })
        updateRow(updated)
        setLastClaimedDeviceId(updated.claimed_device_id || null)
        setLastClaimedIdentity(claimDraft.unknown.normalized_value || claimDraft.unknown.raw_value)
      } else {
        const deviceId = claimDraft.existingDeviceId.trim()
        if (!deviceId) {
          setClaimError(t('unknown_device.claim_required'))
          return
        }
        const updated = await claimUnknownDeviceAsExistingDevice(claimDraft.unknown.id, {
          device_id: deviceId,
          identity: {
            status: 'verified',
          },
        })
        updateRow(updated)
        setLastClaimedDeviceId(updated.claimed_device_id || deviceId)
        setLastClaimedIdentity(claimDraft.unknown.normalized_value || claimDraft.unknown.raw_value)
      }
      setClaimDraft(null)
    } catch (error) {
      const code = apiErrorCode(error)
      setClaimError(code ? t(`device.errors.${code}`, { defaultValue: apiErrorMessage(error) || t('unknown_device.claim_failed') }) : apiErrorMessage(error) || t('unknown_device.claim_failed'))
    }
  }

  const resetFilters = () => {
    updateQuery(resetResourcePage({
      page_size: currentPageSize,
      sort: stringParam('sort') || defaultSort,
    }))
  }

  const columns = useMemo<ResourceColumn<UnknownDevice>[]>(() => [
    { key: 'protocol', header: t('unknown_device.protocol'), render: device => device.protocol },
    { key: 'identity_type', header: t('unknown_device.identity_type'), render: device => device.identity_type },
    { key: 'raw_value', header: t('unknown_device.raw_value'), render: device => <strong>{device.raw_value}</strong> },
    { key: 'normalized_value', header: t('unknown_device.normalized_value'), render: device => device.normalized_value || '-' },
    {
      key: 'status',
      header: t('unknown_device.status'),
      render: device => <span className={`badge badge-${device.status}`}>{device.status}</span>,
    },
    { key: 'first_seen', header: t('unknown_device.first_seen'), render: device => formatDate(device.first_seen_at) },
    { key: 'last_seen', header: t('unknown_device.last_seen'), render: device => formatDate(device.last_seen_at) },
    { key: 'count', header: t('unknown_device.count'), render: device => seenCount(device) },
    {
      key: 'actions',
      header: t('common.action'),
      render: device => (
        <div className="table-actions">
          {canWriteUnknown ? <button className="btn-secondary" onClick={() => openClaim(device)}>{t('unknown_device.claim')}</button> : null}
          {canWriteUnknown ? <button className="btn-secondary" onClick={() => handleIgnore(device.id)}>{t('unknown_device.ignore')}</button> : null}
          {canWriteUnknown ? <button className="btn-danger" onClick={() => handleBlock(device.id)}>{t('unknown_device.block')}</button> : null}
        </div>
      ),
    },
  ], [t, canWriteUnknown])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={draftValue('keyword')}
          onChange={event => setDraftValue('keyword', event.target.value)}
          placeholder={t('unknown_device.raw_value')}
        />
      </label>
      <label className="field-inline">
        <span>{t('unknown_device.status_filter')}</span>
        <select
          aria-label={t('unknown_device.status_filter')}
          value={stringParam('status') || ''}
          onChange={event => updateFilter('status', event.target.value)}
        >
          <option value="">{t('common.filter')}</option>
          <option value="new">{t('unknown_device.status_new')}</option>
          <option value="ignored">{t('unknown_device.status_ignored')}</option>
          <option value="blocked">{t('unknown_device.status_blocked')}</option>
          <option value="claimed">{t('unknown_device.status_claimed')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('unknown_device.protocol')}</span>
        <select aria-label={t('unknown_device.protocol')} value={stringParam('protocol') || ''} onChange={event => updateFilter('protocol', event.target.value)}>
          <option value="">{t('common.filter')}</option>
          <option value="jtt808">{t('unknown_device.protocol_jtt808')}</option>
          <option value="teltonika_fmb">{t('unknown_device.protocol_teltonika_fmb')}</option>
        </select>
      </label>
      <button className="btn-primary" type="submit">{t('common.filter')}</button>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </form>
  )

  return (
    <div className="page">
      {claimDraft && (
        <div className="modal-overlay" onClick={() => setClaimDraft(null)}>
          <div className="modal modal-large modal-scrollable" onClick={event => event.stopPropagation()}>
            <h3>{t('unknown_device.claim')}</h3>
            {modelLoadFailed ? <p className="section-helper">{t('device.model_fallback_notice')}</p> : null}
            <p className="modal-context">{claimDraft.unknown.protocol} / {claimDraft.unknown.normalized_value || claimDraft.unknown.raw_value}</p>
            <p className="section-helper">{t('unknown_device.identity_readonly_help')}</p>
            <div className="detail-grid">
              <div><span>{t('unknown_device.raw_value')}</span><strong>{claimDraft.unknown.raw_value}</strong></div>
              <div><span>{t('unknown_device.normalized_value')}</span><strong>{claimDraft.unknown.normalized_value || '-'}</strong></div>
              <div><span>{t('unknown_device.identity_type')}</span><strong>{claimDraft.unknown.identity_type}</strong></div>
              <div><span>{t('unknown_device.count')}</span><strong>{seenCount(claimDraft.unknown)}</strong></div>
            </div>
            <div className="modal-choice-group" role="group" aria-label={t('unknown_device.claim_mode')}>
              <label className="modal-radio">
                <input
                  type="radio"
                  name="claim-mode"
                  checked={claimDraft.mode === 'new_device'}
                  onChange={() => setClaimDraft(prev => prev ? { ...prev, mode: 'new_device' } : prev)}
                />
                <span>{t('unknown_device.claim_as_new_device')}</span>
              </label>
              <label className="modal-radio">
                <input
                  type="radio"
                  name="claim-mode"
                  checked={claimDraft.mode === 'existing_device'}
                  onChange={() => setClaimDraft(prev => prev ? { ...prev, mode: 'existing_device' } : prev)}
                />
                <span>{t('unknown_device.claim_existing_device')}</span>
              </label>
            </div>
            {claimDraft.mode === 'new_device' ? (
              <>
                <label className="modal-field">
                  <span>{requiredLabel(t('unknown_device.device_name'))}</span>
                  <input
                    aria-label={t('unknown_device.device_name')}
                    required
                    value={claimDraft.deviceName}
                    onChange={event => setClaimDraft(prev => prev ? { ...prev, deviceName: event.target.value } : prev)}
                  />
                </label>
                <label className="modal-field">
                  <span>{requiredLabel(t('device.model'))}<FieldHint text={t('device.model_help')} /></span>
                  <select
                    aria-label={t('device.model')}
                    required
                    value={claimDraft.modelCode}
                    onChange={event => {
                      const model = findModelByCode(deviceModels, event.target.value)
                      setClaimDraft(prev => prev ? { ...prev, modelCode: event.target.value, protocolHint: defaultProtocolForModel(model, prev.protocolHint || 'jtt808') } : prev)
                    }}
                  >
                    {deviceModels.map(model => <option key={model.id} value={model.model_code}>{modelLabel(model)}</option>)}
                  </select>
                </label>
                <label className="modal-field">
                  <span>{t('device.type')}<FieldHint text={t('device.type_help')} /></span>
                  <input aria-label={t('device.type')} disabled value={findModelByCode(deviceModels, claimDraft.modelCode)?.device_type || '-'} />
                </label>
                <label className="modal-field">
                  <span>{t('device_detail.serial_no')}<FieldHint text={t('device.serial_no_help')} /></span>
                  <input
                    aria-label={t('device_detail.serial_no')}
                    value={claimDraft.serialNo}
                    onChange={event => setClaimDraft(prev => prev ? { ...prev, serialNo: event.target.value } : prev)}
                  />
                </label>
                <label className="modal-field">
                  <span>{t('device.protocol')}<FieldHint text={t('unknown_device.protocol_help')} /></span>
                  <select
                    aria-label={t('device.protocol')}
                    value={claimDraft.protocolHint}
                    onChange={event => setClaimDraft(prev => prev ? { ...prev, protocolHint: event.target.value } : prev)}
                  >
                    {(findModelByCode(deviceModels, claimDraft.modelCode)?.supported_protocols || ['jtt808']).map(protocol => (
                      <option key={protocol} value={protocol}>{protocol === 'jtt808' ? t('device.protocol_jtt808') : protocol === 'teltonika_fmb' ? t('device.protocol_teltonika_fmb') : protocol}</option>
                    ))}
                  </select>
                </label>
                <label className="modal-field">
                  <span>{t('device.status')}</span>
                  <select value={claimDraft.status} onChange={event => setClaimDraft(prev => prev ? { ...prev, status: event.target.value } : prev)}>
                    <option value="active">{t('device.status_active')}</option>
                    <option value="inactive">{t('device.status_inactive')}</option>
                    <option value="suspended">suspended</option>
                    <option value="retired">retired</option>
                  </select>
                </label>
                <label className="modal-field">
                  <span>{t('device_detail.lifecycle')}</span>
                  <select value={claimDraft.lifecycleStatus} onChange={event => setClaimDraft(prev => prev ? { ...prev, lifecycleStatus: event.target.value } : prev)}>
                    <option value="inventory">inventory</option>
                    <option value="installed">installed</option>
                    <option value="repair">repair</option>
                    <option value="lost">lost</option>
                    <option value="retired">retired</option>
                  </select>
                </label>
                <label className="modal-field">
                  <span>{t('unknown_device.optional_asset')}<FieldHint text={t('unknown_device.optional_asset_help')} /></span>
                  <select
                    aria-label={t('unknown_device.optional_asset')}
                    value={claimDraft.assetId}
                    onChange={event => setClaimDraft(prev => prev ? { ...prev, assetId: event.target.value } : prev)}
                  >
                    <option value="">{t('common.select')}</option>
                    {claimAssets.map(asset => <option key={asset.id} value={asset.id}>{asset.plate_no || asset.name || asset.code}</option>)}
                  </select>
                </label>
                {claimDraft.assetId ? (
                  <label className="modal-field">
                    <span>{t('asset_detail.binding_role')}</span>
                    <select
                      aria-label={t('asset_detail.binding_role')}
                      value={claimDraft.assetBindingRole}
                      onChange={event => setClaimDraft(prev => prev ? { ...prev, assetBindingRole: event.target.value } : prev)}
                    >
                      {assetBindingRoleOptions.map(role => <option key={role} value={role}>{t(`asset_detail.binding_roles.${role}`)}</option>)}
                    </select>
                  </label>
                ) : null}
              </>
            ) : (
              <label className="modal-field">
                <span>{t('unknown_device.existing_device_id')}</span>
                <input
                  aria-label={t('unknown_device.existing_device_id')}
                  value={claimDraft.existingDeviceId}
                  onChange={event => setClaimDraft(prev => prev ? { ...prev, existingDeviceId: event.target.value } : prev)}
                />
              </label>
            )}
            {claimDraft.unknown.observations?.length ? (
              <div className="modal-section">
                <h4>{t('unknown_device.recent_observations')}</h4>
                <ul className="compact-list">
                  {claimDraft.unknown.observations.slice(0, 3).map(observation => (
                    <li key={observation.id}>
                      {formatDate(observation.received_at)} · {observation.gateway_id || observation.remote_addr || '-'}
                    </li>
                  ))}
                </ul>
              </div>
            ) : null}
            {claimError ? <p className="error-banner">{claimError}</p> : null}
            <div className="modal-actions">
              <button onClick={() => setClaimDraft(null)}>{t('common.cancel')}</button>
              <button type="button" className="btn-primary" onClick={handleClaim}>{t('common.save')}</button>
            </div>
          </div>
        </div>
      )}

      {scopeLoading || loading ? (
        <>
          <div className="page-header">
            <h2>{t('unknown_device.title')}</h2>
            <label className="field-inline">
              <span>{t('unknown_device.status_filter')}</span>
              <select
                aria-label={t('unknown_device.status_filter')}
                value={stringParam('status') || ''}
                onChange={event => updateFilter('status', event.target.value)}
              >
                <option value="">{t('common.filter')}</option>
                <option value="new">{t('unknown_device.status_new')}</option>
                <option value="ignored">{t('unknown_device.status_ignored')}</option>
                <option value="blocked">{t('unknown_device.status_blocked')}</option>
                <option value="claimed">{t('unknown_device.status_claimed')}</option>
              </select>
            </label>
          </div>
          <p>{t('common.loading')}</p>
        </>
      ) : !hasTenantScope ? <PermissionDeniedState /> : (
        <>
          {lastClaimedDeviceId ? (
            <p className="success-banner">
              {t('unknown_device.claim_success')} <Link className="text-link" to={`/devices/${lastClaimedDeviceId}`}>{t('device.detail')}</Link>
              {returnHref ? <> · <Link className="text-link" to={returnHref}>{t('unknown_device.return_to_diagnostics')}</Link></> : null}
            </p>
          ) : null}
          <ResourceWorkspace
            title={t('unknown_device.title')}
            countLabel={`${t('common.total')} ${pagination.total}`}
            filters={filters}
            bulkBar={<ResourceBulkBar selectedCount={selectedKeys.length} onClear={() => setSelectedKeys([])} />}
            table={
              <ResourceTable
                rows={devices}
                rowKey={device => device.id}
                columns={columns}
                selectedKeys={selectedKeys}
                onSelectionChange={setSelectedKeys}
                empty={<ResourceEmptyState label={t('unknown_device.no_data')} />}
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
        </>
      )}
    </div>
  )
}
