import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import {
  blockUnknownDevice,
  claimUnknownDeviceAsExistingDevice,
  claimUnknownDeviceAsNewDevice,
  getUnknownDevice,
  getUnknownDevicesPage,
  ignoreUnknownDevice,
} from '../api/client'
import {
  ResourceEmptyState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  type ResourceColumn,
} from '../components/resource'
import { PermissionDeniedState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { Pagination, UnknownDevice, UnknownDeviceDetail } from '../types'

type ClaimMode = 'new_device' | 'existing_device'

type ClaimDraft = {
  unknown: UnknownDeviceDetail
  mode: ClaimMode
  deviceName: string
  existingDeviceId: string
  assetId: string
}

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

function seenCount(device: UnknownDevice) {
  return device.seen_count ?? device.observation_count ?? 0
}

export default function UnknownDevices() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasTenantScope } = useOrganizationScope()
  const [devices, setDevices] = useState<UnknownDevice[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [status, setStatus] = useState('')
  const [protocol, setProtocol] = useState('')
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [claimDraft, setClaimDraft] = useState<ClaimDraft | null>(null)

  const load = () => {
    if (!hasTenantScope) {
      setDevices([])
      setPagination(emptyPagination)
      setLoading(false)
      return
    }
    setLoading(true)
    getUnknownDevicesPage({
      page,
      page_size: pageSize,
      status: status || undefined,
      protocol: protocol || undefined,
      keyword: keyword || undefined,
      sort: 'last_seen_at:desc',
    })
      .then(res => {
        setDevices(res.items)
        setPagination(res.pagination)
      })
      .catch(() => {
        setDevices([])
        setPagination(emptyPagination)
      })
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, hasTenantScope, page, status, protocol, keyword])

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
    try {
      detail = await getUnknownDevice(device.id)
    } catch {
      detail = device
    }
    setClaimDraft({
      unknown: detail,
      mode: 'new_device',
      deviceName: '',
      existingDeviceId: '',
      assetId: '',
    })
  }

  const handleClaim = async () => {
    if (!claimDraft) return
    if (claimDraft.mode === 'new_device') {
      const deviceName = claimDraft.deviceName.trim()
      if (!deviceName) return
      updateRow(await claimUnknownDeviceAsNewDevice(claimDraft.unknown.id, {
        device: {
          name: deviceName,
        },
        identity: {
          status: 'verified',
        },
        ...(claimDraft.assetId.trim()
          ? { asset_binding: { asset_id: claimDraft.assetId.trim() } }
          : {}),
      }))
    } else {
      const deviceId = claimDraft.existingDeviceId.trim()
      if (!deviceId) return
      updateRow(await claimUnknownDeviceAsExistingDevice(claimDraft.unknown.id, {
        device_id: deviceId,
        identity: {
          status: 'verified',
        },
      }))
    }
    setClaimDraft(null)
  }

  const resetFilters = () => {
    setStatus('')
    setProtocol('')
    setKeyword('')
    setPage(1)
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
          <button className="btn-secondary" onClick={() => openClaim(device)}>{t('unknown_device.claim')}</button>
          <button className="btn-secondary" onClick={() => handleIgnore(device.id)}>{t('unknown_device.ignore')}</button>
          <button className="btn-danger" onClick={() => handleBlock(device.id)}>{t('unknown_device.block')}</button>
        </div>
      ),
    },
  ], [t])

  const filters = (
    <>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={keyword}
          onChange={event => { setKeyword(event.target.value); setPage(1) }}
          placeholder={t('unknown_device.raw_value')}
        />
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select
          aria-label={t('unknown_device.status_filter')}
          value={status}
          onChange={event => { setStatus(event.target.value); setPage(1) }}
        >
          <option value="">{t('common.filter')}</option>
          <option value="new">{t('unknown_device.status_new')}</option>
          <option value="ignored">{t('unknown_device.status_ignored')}</option>
          <option value="blocked">{t('unknown_device.status_blocked')}</option>
          <option value="claimed">{t('unknown_device.status_claimed')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label={t('unknown_device.protocol')} value={protocol} onChange={event => { setProtocol(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="jtt808">unknown_device.protocol_jtt808</option>
          <option value="openfms-demo">unknown_device.protocol_openfms_demo</option>
        </select>
      </label>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </>
  )

  return (
    <div className="page">
      {claimDraft && (
        <div className="modal-overlay" onClick={() => setClaimDraft(null)}>
          <div className="modal" onClick={event => event.stopPropagation()}>
            <h3>{t('unknown_device.claim')}</h3>
            <p className="modal-context">{claimDraft.unknown.protocol} / {claimDraft.unknown.normalized_value || claimDraft.unknown.raw_value}</p>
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
                  <span>{t('unknown_device.device_name')}</span>
                  <input
                    aria-label={t('unknown_device.device_name')}
                    value={claimDraft.deviceName}
                    onChange={event => setClaimDraft(prev => prev ? { ...prev, deviceName: event.target.value } : prev)}
                  />
                </label>
                <label className="modal-field">
                  <span>{t('unknown_device.optional_asset_id')}</span>
                  <input
                    aria-label={t('unknown_device.optional_asset_id')}
                    value={claimDraft.assetId}
                    onChange={event => setClaimDraft(prev => prev ? { ...prev, assetId: event.target.value } : prev)}
                  />
                </label>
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
            <div className="modal-actions">
              <button onClick={() => setClaimDraft(null)}>{t('common.cancel')}</button>
              <button className="btn-primary" onClick={handleClaim}>{t('common.save')}</button>
            </div>
          </div>
        </div>
      )}

      {scopeLoading || loading ? (
        <>
          <div className="page-header">
            <h2>{t('unknown_device.title')}</h2>
            <label className="field-inline">
              <span>{t('common.filter')}</span>
              <select
                aria-label={t('unknown_device.status_filter')}
                value={status}
                onChange={event => { setStatus(event.target.value); setPage(1) }}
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
        <ResourceWorkspace
          title={t('unknown_device.title')}
          countLabel={`${t('common.total')} ${pagination.total}`}
          filters={filters}
          table={
            <ResourceTable
              rows={devices}
              rowKey={device => device.id}
              columns={columns}
              empty={<ResourceEmptyState label={t('unknown_device.no_data')} />}
            />
          }
          pagination={<ResourcePagination pagination={pagination} onPageChange={setPage} />}
        />
      )}
    </div>
  )
}
