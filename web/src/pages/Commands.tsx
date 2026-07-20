import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { cancelCommand, getCommand, getCommandsPage, retryCommand } from '../api/client'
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
  useResourceFilterDraft,
  type ResourceColumn,
} from '../components/resource'
import type { AssetCommandRecord, Pagination, ResourceListParams } from '../types'

const defaultPageSize = 20
const defaultSort = 'created_at:desc'
const emptyPagination: Pagination = { page: 1, page_size: defaultPageSize, total: 0, total_pages: 0 }
const commandTypeOptions = ['request_location_once', 'set_position_report_interval', 'start_live_video', 'stop_live_video']
const commandStatusOptions = ['queued', 'dispatching', 'retrying', 'sent', 'acknowledged', 'succeeded', 'failed', 'timeout', 'cancelled']
const cancellableStatuses = new Set(['queued', 'dispatching', 'sent', 'acknowledged'])
const retryableStatuses = new Set(['failed', 'timeout'])

function formatDateTime(value?: string | null) {
  return value ? new Date(value).toLocaleString() : '-'
}

function jsonText(value: unknown) {
  if (value === undefined || value === null) return '-'
  return JSON.stringify(value, null, 2)
}

function commandParamsSummary(command: AssetCommandRecord) {
  if (command.command_type === 'set_position_report_interval') {
    const interval = command.params?.interval_seconds
    return typeof interval === 'number' ? `interval_seconds=${interval}s` : '-'
  }
  if (command.command_type === 'start_live_video') {
    return `${command.params?.channel_no || 'CH1'} / channel_id=${command.params?.channel_id || 1}`
  }
  if (command.command_type === 'stop_live_video') {
    return `${command.params?.channel_no || 'CH1'} / channel_id=${command.params?.channel_id || 1}`
  }
  if (!command.params || !Object.keys(command.params).length) return '-'
  return JSON.stringify(command.params)
}

function compactID(value?: string | null) {
  if (!value) return '-'
  return value.length > 18 ? `${value.slice(0, 8)}...${value.slice(-6)}` : value
}

function displayMetadataValue(value: unknown) {
  if (value === undefined || value === null || value === '') return '-'
  if (typeof value === 'boolean') return value ? 'true' : 'false'
  return String(value)
}

function isoFromDateTimeLocal(value: string) {
  return value ? new Date(value).toISOString() : undefined
}

export default function Commands() {
  const { t } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(() => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }), [searchParams])
  const [items, setItems] = useState<AssetCommandRecord[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [failed, setFailed] = useState(false)
  const [selected, setSelected] = useState<AssetCommandRecord | null>(null)
  const [detail, setDetail] = useState<AssetCommandRecord | null>(null)
  const [operationError, setOperationError] = useState('')
  const [operationBusy, setOperationBusy] = useState('')

  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const value = (key: string) => typeof query[key] === 'string' ? query[key] as string : ''
  const updateQuery = useCallback((next: ResourceListParams) => setSearchParams(buildResourceSearchParams(next)), [setSearchParams])
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword', 'command_type', 'status', 'asset_id', 'device_id', 'from', 'to'])
  const submitFilters = () => updateQuery(applyDraft(query))
  const resetFilters = () => updateQuery({ page_size: currentPageSize, sort: defaultSort })

  const load = useCallback(async () => {
    setLoading(true)
    setFailed(false)
    try {
      const response = await getCommandsPage({
        page: currentPage,
        page_size: currentPageSize,
        keyword: value('keyword'),
        command_type: value('command_type'),
        status: value('status'),
        asset_id: value('asset_id'),
        device_id: value('device_id'),
        from: isoFromDateTimeLocal(value('from')),
        to: isoFromDateTimeLocal(value('to')),
        sort: value('sort') || defaultSort,
      })
      setItems(response.items)
      setPagination(response.pagination)
    } catch {
      setItems([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setFailed(true)
    } finally {
      setLoading(false)
    }
  }, [currentPage, currentPageSize, query])

  useEffect(() => { void load() }, [load])
  useEffect(() => {
    if (!selected) {
      setDetail(null)
      setOperationError('')
      setOperationBusy('')
      return
    }
    let live = true
    getCommand(selected.id).then(next => { if (live) setDetail(next) }).catch(() => { if (live) setDetail(selected) })
    return () => { live = false }
  }, [selected])

  const refreshSelected = useCallback(async (command: AssetCommandRecord) => {
    setDetail(command)
    setSelected(command)
    await load()
    try {
      const next = await getCommand(command.id)
      setDetail(next)
      setSelected(next)
    } catch {
      setDetail(command)
      setSelected(command)
    }
  }, [load])

  const handleCancel = async (command: AssetCommandRecord) => {
    setOperationError('')
    setOperationBusy('cancel')
    try {
      const next = await cancelCommand(command.id, 'cancelled from command center')
      await refreshSelected(next)
    } catch {
      setOperationError(t('command.operation_failed'))
    } finally {
      setOperationBusy('')
    }
  }

  const handleRetry = async (command: AssetCommandRecord) => {
    setOperationError('')
    setOperationBusy('retry')
    try {
      const next = await retryCommand(command.id)
      await refreshSelected(next)
    } catch {
      setOperationError(t('command.operation_failed'))
    } finally {
      setOperationBusy('')
    }
  }

  const columns = useMemo<ResourceColumn<AssetCommandRecord>[]>(() => [
    { key: 'command_type', header: t('command.command_type'), render: row => t(`command.types.${row.command_type}`) },
    { key: 'status', header: t('command.status'), render: row => <span className={`badge badge-${row.status}`}>{row.status}</span> },
    { key: 'asset', header: t('command.asset'), render: row => <Link className="text-link" to={`/assets/${row.asset_id}`}>{row.asset_name || row.asset_code || compactID(row.asset_id)}</Link> },
    { key: 'device', header: t('command.device'), render: row => row.device_name || compactID(row.device_id) },
    { key: 'protocol_identity', header: t('command.protocol_identity'), render: row => row.protocol_device_id || '-' },
    { key: 'protocol_command', header: t('command.protocol_command'), render: row => row.protocol_command || '-' },
    { key: 'params', header: t('command.params'), render: row => commandParamsSummary(row) },
    { key: 'created_at', header: t('command.created_at'), render: row => formatDateTime(row.created_at) },
    { key: 'actions', header: t('common.action'), render: row => <button className="btn-secondary" type="button" onClick={() => setSelected(row)}>{t('common.view')}</button> },
  ], [t])

  const filters = <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
    <label className="field-inline"><span>{t('common.search')}</span><input aria-label={t('common.search')} value={draftValue('keyword')} onChange={event => setDraftValue('keyword', event.target.value)} /></label>
    <label className="field-inline"><span>{t('command.command_type')}</span><select aria-label={t('command.command_type')} value={draftValue('command_type')} onChange={event => setDraftValue('command_type', event.target.value)}><option value="">{t('common.all')}</option>{commandTypeOptions.map(type => <option key={type} value={type}>{t(`command.types.${type}`)}</option>)}</select></label>
    <label className="field-inline"><span>{t('command.status')}</span><select aria-label={t('command.status')} value={draftValue('status')} onChange={event => setDraftValue('status', event.target.value)}><option value="">{t('common.all')}</option>{commandStatusOptions.map(status => <option key={status} value={status}>{status}</option>)}</select></label>
    <label className="field-inline"><span>{t('command.asset_id')}</span><input aria-label={t('command.asset_id')} value={draftValue('asset_id')} onChange={event => setDraftValue('asset_id', event.target.value)} /></label>
    <label className="field-inline"><span>{t('command.device_id')}</span><input aria-label={t('command.device_id')} value={draftValue('device_id')} onChange={event => setDraftValue('device_id', event.target.value)} /></label>
    <label className="field-inline"><span>{t('command.from')}</span><input aria-label={t('command.from')} type="datetime-local" value={draftValue('from')} onChange={event => setDraftValue('from', event.target.value)} /></label>
    <label className="field-inline"><span>{t('command.to')}</span><input aria-label={t('command.to')} type="datetime-local" value={draftValue('to')} onChange={event => setDraftValue('to', event.target.value)} /></label>
    <button className="btn-primary" type="submit">{t('common.filter')}</button>
    <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
    <button className="btn-secondary" type="button" onClick={() => void load()}>{t('resource.refresh')}</button>
  </form>

  const shown = detail || selected
  const drawer = shown ? <ResourceDrawer title={t('command.detail_title', { id: compactID(shown.id) })} onClose={() => setSelected(null)}>
    <div className="detail-grid">
      <div><span>{t('command.command_type')}</span><strong>{t(`command.types.${shown.command_type}`)}</strong></div>
      <div><span>{t('command.status')}</span><strong>{shown.status}</strong></div>
      <div><span>{t('command.asset')}</span><strong>{shown.asset_name || shown.asset_code || compactID(shown.asset_id)}</strong></div>
      <div><span>{t('command.device')}</span><strong>{shown.device_name || compactID(shown.device_id)}</strong></div>
      <div><span>{t('command.platform_device_id')}</span><strong>{compactID(shown.device_id)}</strong></div>
      <div><span>{t('command.protocol_identity')}</span><strong>{shown.protocol_device_id || '-'}</strong></div>
      <div><span>{t('command.protocol')}</span><strong>{shown.protocol || '-'}</strong></div>
      <div><span>{t('command.protocol_command')}</span><strong>{shown.protocol_command || '-'}</strong></div>
      <div><span>{t('command.correlation_id')}</span><strong>{shown.correlation_id || '-'}</strong></div>
      <div><span>{t('command.created_at')}</span><strong>{formatDateTime(shown.created_at)}</strong></div>
      <div><span>{t('command.completed_at')}</span><strong>{formatDateTime(shown.completed_at)}</strong></div>
      <div><span>{t('command.failure_reason')}</span><strong>{shown.failure_reason || '-'}</strong></div>
    </div>
    <p className="section-helper">{t('command.status_semantics')}</p>
    <div className="drawer-actions">
      {retryableStatuses.has(shown.status) ? <button className="btn-primary" type="button" disabled={operationBusy !== ''} onClick={() => void handleRetry(shown)}>{operationBusy === 'retry' ? t('common.loading') : t('command.retry')}</button> : null}
      {cancellableStatuses.has(shown.status) ? <button className="btn-secondary" type="button" disabled={operationBusy !== ''} onClick={() => void handleCancel(shown)}>{operationBusy === 'cancel' ? t('common.loading') : t('command.cancel')}</button> : null}
      <Link className="btn-secondary" to={`/audit-logs?resource_type=asset_command&resource_id=${shown.id}`}>{t('command.view_audit_logs')}</Link>
      <Link className="btn-secondary" to={`/assets/${shown.asset_id}`}>{t('command.view_asset')}</Link>
    </div>
    {operationError ? <p className="form-error">{operationError}</p> : null}
    <section className="audit-json-section"><h4>{t('command.params')}</h4><pre>{jsonText(shown.params)}</pre></section>
    <section className="audit-json-section"><h4>{t('command.result')}</h4><pre>{jsonText(shown.result)}</pre></section>
    {shown.live_stream ? <section className="audit-json-section">
      <h4>{t('command.live_stream')}</h4>
      <div className="detail-grid">
        <div><span>{t('command.stream_status')}</span><strong>{shown.live_stream.status}</strong></div>
        <div><span>{t('command.stream_channel')}</span><strong>{shown.live_stream.channel_no || '-'}</strong></div>
        <div><span>{t('command.stream_channel_name')}</span><strong>{displayMetadataValue(shown.live_stream.metadata?.channel_name)}</strong></div>
        <div><span>{t('command.stream_channel_type')}</span><strong>{displayMetadataValue(shown.live_stream.metadata?.channel_type)}</strong></div>
        <div><span>{t('command.stream_channel_bound')}</span><strong>{displayMetadataValue(shown.live_stream.metadata?.channel_bound)}</strong></div>
        <div><span>{t('command.stream_interop_level')}</span><strong>{displayMetadataValue(shown.live_stream.metadata?.interop_level)}</strong></div>
        <div><span>{t('command.stream_url')}</span><strong>{shown.live_stream.stream_url || t('command.stream_placeholder')}</strong></div>
        <div><span>{t('command.expires_at')}</span><strong>{formatDateTime(shown.live_stream.expires_at)}</strong></div>
        <div><span>{t('command.failure_reason')}</span><strong>{shown.live_stream.failure_reason || '-'}</strong></div>
      </div>
      <pre>{jsonText(shown.live_stream)}</pre>
    </section> : null}
    <section className="audit-json-section">
      <h4>{t('command.attempts')}</h4>
      {shown.attempts?.length ? <pre>{jsonText(shown.attempts)}</pre> : <p className="empty-block">{t('command.no_attempts')}</p>}
    </section>
    <section className="audit-json-section">
      <h4>{t('command.responses')}</h4>
      {shown.responses?.length ? <pre>{jsonText(shown.responses)}</pre> : <p className="empty-block">{t('command.no_responses')}</p>}
    </section>
  </ResourceDrawer> : undefined

  if (loading) return <div className="page"><p>{t('common.loading')}</p></div>

  return <div className="page">
    <ResourceWorkspace
      title={t('command.title')}
      countLabel={`${t('common.total')} ${pagination.total}`}
      filters={filters}
      state={failed ? <ResourceErrorState label={t('command.load_failed')} /> : undefined}
      table={<ResourceTable rows={items} rowKey={row => row.id} columns={columns} empty={<ResourceEmptyState label={t('command.no_data')} />} />}
      pagination={<ResourcePagination pagination={pagination} pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS} onPageChange={page => updateQuery({ ...query, page })} onPageSizeChange={pageSize => updateQuery(resetResourcePage({ ...query, page_size: pageSize }))} />}
      drawer={drawer}
    />
  </div>
}
