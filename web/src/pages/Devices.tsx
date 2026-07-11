import { useState, useEffect, useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { getDevicesPage, deleteDevice } from '../api/client'
import {
  ResourceEmptyState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  type ResourceColumn,
} from '../components/resource'
import { NoScopeState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { Device, Pagination } from '../types'

const pageSize = 20

const emptyPagination: Pagination = {
  page: 1,
  page_size: pageSize,
  total: 0,
  total_pages: 0,
}

export default function Devices() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const [devices, setDevices] = useState<Device[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [keyword, setKeyword] = useState('')
  const [status, setStatus] = useState('')
  const [deviceType, setDeviceType] = useState('')
  const [protocol, setProtocol] = useState('')
  const [bindingState, setBindingState] = useState('')
  const [page, setPage] = useState(1)

  useEffect(() => {
    if (scopeLoading) return
    if (!hasBusinessScope) {
      setDevices([])
      setPagination(emptyPagination)
      setLoading(false)
      return
    }
    setLoading(true)
    getDevicesPage({
      page,
      page_size: pageSize,
      keyword: keyword || undefined,
      status: status || undefined,
      device_type: deviceType || undefined,
      protocol: protocol || undefined,
      binding_state: bindingState || undefined,
      sort: 'last_seen_at:desc',
    }).then(res => {
      setDevices(res.items)
      setPagination(res.pagination)
    }).catch(() => {
      setDevices([])
      setPagination(emptyPagination)
    }).finally(() => setLoading(false))
  }, [scopeLoading, hasBusinessScope, page, keyword, status, deviceType, protocol, bindingState])

  const handleDelete = async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteDevice(id)
    setDevices(prev => prev.filter(d => d.id !== id))
  }

  const resetFilters = () => {
    setKeyword('')
    setStatus('')
    setDeviceType('')
    setProtocol('')
    setBindingState('')
    setPage(1)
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
    <>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          className="search-input"
          placeholder={t('device.search')}
          value={keyword}
          onChange={event => { setKeyword(event.target.value); setPage(1) }}
        />
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label={t('device.status')} value={status} onChange={event => { setStatus(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="active">device.status_active</option>
          <option value="inactive">device.status_inactive</option>
          <option value="offline">device.status_offline</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label={t('device.type')} value={deviceType} onChange={event => { setDeviceType(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="gps_tracker">device.type_gps_tracker</option>
          <option value="mdvr">device.type_mdvr</option>
          <option value="dashcam">device.type_dashcam</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label={t('device.protocol')} value={protocol} onChange={event => { setProtocol(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="jtt808">device.protocol_jtt808</option>
          <option value="openfms-demo">device.protocol_openfms_demo</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label={t('device.asset')} value={bindingState} onChange={event => { setBindingState(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="bound">device.binding_bound</option>
          <option value="unbound">device.binding_unbound</option>
        </select>
      </label>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
    </>
  )

  const showInitialLoading = scopeLoading || (loading && devices.length === 0 && !keyword)

  return (
    <div className="page">
      {showInitialLoading ? (
        <>
          <div className="page-header">
            <h2>{t('device.title')}</h2>
            <input
              className="search-input"
              placeholder={t('device.search')}
              value={keyword}
              onChange={event => { setKeyword(event.target.value); setPage(1) }}
            />
          </div>
          <p>{t('common.loading')}</p>
        </>
      ) : !hasBusinessScope ? <NoScopeState /> : (
        <ResourceWorkspace
          title={t('device.title')}
          countLabel={`${t('common.total')} ${pagination.total}`}
          filters={filters}
          table={
            <ResourceTable
              rows={devices}
              rowKey={device => device.id}
              columns={columns}
              empty={<ResourceEmptyState label={t('device.no_data')} />}
            />
          }
          pagination={<ResourcePagination pagination={pagination} onPageChange={setPage} />}
        />
      )}
    </div>
  )
}
