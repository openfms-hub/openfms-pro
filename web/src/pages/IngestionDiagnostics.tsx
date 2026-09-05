import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getIngestionDiagnosticsPage } from '../api/client'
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
import { useAuth } from '../hooks/useAuth'
import type { IngestionDiagnosticItem, Pagination, ResourceListParams } from '../types'

const defaultPageSize = 20
const defaultSort = 'last_seen_at:desc'
const emptyPagination: Pagination = { page: 1, page_size: defaultPageSize, total: 0, total_pages: 0 }
const protocolOptions = ['jtt808', 'jtt1078', 'teltonika_fmb']
const statusOptions = ['command_failed', 'unknown', 'alerting', 'stale', 'no_telemetry', 'connected', 'identified']
type IngestionReadinessStatus = 'ready' | 'unknown_device' | 'missing_asset_binding' | 'missing_telemetry' | 'link_incomplete' | 'has_error'

function formatDateTime(value?: string | null) {
  return value ? new Date(value).toLocaleString() : '-'
}

function compactID(value?: string | null) {
  if (!value) return '-'
  return value.length > 18 ? `${value.slice(0, 8)}...${value.slice(-6)}` : value
}

function jsonText(value: unknown) {
  if (!value) return '{}'
  return JSON.stringify(value, null, 2)
}

function diagnosticKeyword(item: IngestionDiagnosticItem) {
  return item.protocol_identity || item.device_name || item.device_id || item.unknown_device_id || ''
}

function encodedDiagnosticsReturn(item: IngestionDiagnosticItem) {
  const keyword = diagnosticKeyword(item)
  return `/ingestion-diagnostics${keyword ? `?keyword=${encodeURIComponent(keyword)}` : ''}`
}

function parseTime(value?: string | null) {
  if (!value) return 0
  const ts = new Date(value).getTime()
  return Number.isFinite(ts) ? ts : 0
}

function ingestionReadinessStatus(item: IngestionDiagnosticItem): IngestionReadinessStatus {
  if (item.kind === 'unknown_device') return 'unknown_device'
  if (!item.asset_id) return 'missing_asset_binding'
  if (!item.last_telemetry_written_at && !item.last_telemetry_at) return 'missing_telemetry'
  if (item.last_error_stage && parseTime(item.last_error_at) > parseTime(item.last_telemetry_written_at || item.last_telemetry_at)) return 'has_error'
  if (!item.last_protocol_message_at || !item.last_gateway_publish_at || !item.last_telemetry_written_at) return 'link_incomplete'
  return 'ready'
}

function readinessChecks(item: IngestionDiagnosticItem) {
  return [
    { key: 'formal_or_unknown', ok: item.kind === 'device' },
    { key: 'protocol_identity', ok: Boolean(item.protocol && item.protocol_identity && item.identity_type) },
    { key: 'asset_binding', ok: Boolean(item.asset_id) },
    { key: 'telemetry_written', ok: Boolean(item.last_telemetry_written_at || item.last_telemetry_at) },
    { key: 'link_stages', ok: Boolean(item.last_protocol_message_at && item.last_gateway_publish_at && item.last_telemetry_written_at) },
  ]
}

export default function IngestionDiagnostics() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(() => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }), [searchParams])
  const [items, setItems] = useState<IngestionDiagnosticItem[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [failed, setFailed] = useState(false)
  const [selected, setSelected] = useState<IngestionDiagnosticItem | null>(null)

  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const value = (key: string) => typeof query[key] === 'string' ? query[key] as string : ''
  const updateQuery = useCallback((next: ResourceListParams) => setSearchParams(buildResourceSearchParams(next)), [setSearchParams])
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword', 'protocol', 'status'])
  const submitFilters = () => updateQuery(applyDraft(query))
  const resetFilters = () => updateQuery({ page_size: currentPageSize, sort: defaultSort })
  const canClaimUnknown = Boolean(user?.permissions.includes('unknown_device:write'))

  const load = useCallback(async () => {
    setLoading(true)
    setFailed(false)
    try {
      const response = await getIngestionDiagnosticsPage({
        page: currentPage,
        page_size: currentPageSize,
        keyword: value('keyword'),
        protocol: value('protocol'),
        status: value('status'),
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

  const columns = useMemo<ResourceColumn<IngestionDiagnosticItem>[]>(() => [
    { key: 'kind', header: t('ingestion_diagnostics.kind'), render: row => t(`ingestion_diagnostics.kinds.${row.kind}`) },
    { key: 'device', header: t('ingestion_diagnostics.device'), render: row => row.kind === 'device' ? <Link className="text-link" to={`/devices/${row.device_id}`}>{row.device_name || compactID(row.device_id)}</Link> : compactID(row.unknown_device_id) },
    { key: 'model', header: t('ingestion_diagnostics.model'), render: row => row.model_code || '-' },
    { key: 'asset', header: t('ingestion_diagnostics.asset'), render: row => row.asset_id ? <Link className="text-link" to={`/assets/${row.asset_id}`}>{row.asset_name || row.asset_code || compactID(row.asset_id)}</Link> : '-' },
    { key: 'protocol', header: t('ingestion_diagnostics.protocol'), render: row => row.protocol || '-' },
    { key: 'identity', header: t('ingestion_diagnostics.identity'), render: row => row.protocol_identity || '-' },
    { key: 'readiness', header: t('ingestion_diagnostics.readiness'), render: row => {
      const readiness = ingestionReadinessStatus(row)
      return <span className={`badge badge-${readiness}`}>{t(`ingestion_diagnostics.readiness_statuses.${readiness}`)}</span>
    } },
    { key: 'diagnostic_status', header: t('ingestion_diagnostics.diagnostic_status'), render: row => <span className={`badge badge-${row.diagnostic_status}`}>{t(`ingestion_diagnostics.statuses.${row.diagnostic_status}`)}</span> },
    { key: 'connection_status', header: t('ingestion_diagnostics.connection_status'), render: row => row.connection_status || '-' },
    { key: 'last_seen_at', header: t('ingestion_diagnostics.last_seen_at'), render: row => formatDateTime(row.last_seen_at) },
    { key: 'last_command', header: t('ingestion_diagnostics.last_command'), render: row => row.last_command_type ? `${row.last_command_type} / ${row.last_command_status || '-'}` : '-' },
    { key: 'open_alerts', header: t('ingestion_diagnostics.open_alerts'), render: row => row.open_alert_count || 0 },
    { key: 'actions', header: t('common.action'), render: row => <button className="btn-secondary" type="button" onClick={() => setSelected(row)}>{t('common.view')}</button> },
  ], [t])

  const filters = <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
    <label className="field-inline"><span>{t('common.search')}</span><input aria-label={t('common.search')} value={draftValue('keyword')} onChange={event => setDraftValue('keyword', event.target.value)} /></label>
    <label className="field-inline"><span>{t('ingestion_diagnostics.protocol')}</span><select aria-label={t('ingestion_diagnostics.protocol')} value={draftValue('protocol')} onChange={event => setDraftValue('protocol', event.target.value)}><option value="">{t('common.all')}</option>{protocolOptions.map(protocol => <option key={protocol} value={protocol}>{protocol}</option>)}</select></label>
    <label className="field-inline"><span>{t('ingestion_diagnostics.diagnostic_status')}</span><select aria-label={t('ingestion_diagnostics.diagnostic_status')} value={draftValue('status')} onChange={event => setDraftValue('status', event.target.value)}><option value="">{t('common.all')}</option>{statusOptions.map(status => <option key={status} value={status}>{t(`ingestion_diagnostics.statuses.${status}`)}</option>)}</select></label>
    <button className="btn-primary" type="submit">{t('common.filter')}</button>
    <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
    <button className="btn-secondary" type="button" onClick={() => void load()}>{t('resource.refresh')}</button>
  </form>

  const selectedKeyword = selected ? diagnosticKeyword(selected) : ''
  const selectedReadiness = selected ? ingestionReadinessStatus(selected) : null
  const drawer = selected ? <ResourceDrawer title={selected.device_name || selected.protocol_identity || compactID(selected.device_id || selected.unknown_device_id)} onClose={() => setSelected(null)}>
    <div className="detail-grid">
      <div><span>{t('ingestion_diagnostics.kind')}</span><strong>{t(`ingestion_diagnostics.kinds.${selected.kind}`)}</strong></div>
      <div><span>{t('ingestion_diagnostics.model')}</span><strong>{selected.kind === 'device' ? selected.model_code || '-' : t('ingestion_diagnostics.unknown_model')}</strong></div>
      <div><span>{t('ingestion_diagnostics.device_type')}</span><strong>{selected.kind === 'device' ? selected.device_type || '-' : '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.diagnostic_status')}</span><strong>{selected.diagnostic_statuses?.map(status => t(`ingestion_diagnostics.statuses.${status}`)).join(', ') || '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.protocol')}</span><strong>{selected.protocol || '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.identity_type')}</span><strong>{selected.identity_type || '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.identity')}</span><strong>{selected.protocol_identity || '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.connection_status')}</span><strong>{selected.connection_status || '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.readiness')}</span><strong>{selectedReadiness ? t(`ingestion_diagnostics.readiness_statuses.${selectedReadiness}`) : '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_seen_at')}</span><strong>{formatDateTime(selected.last_seen_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_connected_at')}</span><strong>{formatDateTime(selected.last_connected_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_disconnected_at')}</span><strong>{formatDateTime(selected.last_disconnected_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_protocol_message_at')}</span><strong>{formatDateTime(selected.last_protocol_message_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_gateway_publish_at')}</span><strong>{formatDateTime(selected.last_gateway_publish_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_telemetry_written_at')}</span><strong>{formatDateTime(selected.last_telemetry_written_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_remote_addr')}</span><strong>{selected.last_remote_addr || '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_error')}</span><strong>{selected.last_error_stage ? `${selected.last_error_stage}: ${selected.last_error_summary || '-'}` : '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_error_at')}</span><strong>{formatDateTime(selected.last_error_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_telemetry_at')}</span><strong>{formatDateTime(selected.last_telemetry_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_received_at')}</span><strong>{formatDateTime(selected.last_received_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_command')}</span><strong>{selected.last_command_type ? `${selected.last_command_type} / ${selected.last_command_status || '-'}` : '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.last_alert')}</span><strong>{selected.last_alert_type ? `${selected.last_alert_type} / ${selected.last_alert_status || '-'}` : '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.media_channels')}</span><strong>{selected.media_channel_count || 0}</strong></div>
      <div><span>{t('ingestion_diagnostics.live_stream_status')}</span><strong>{selected.live_stream_status || '-'}</strong></div>
      <div><span>{t('ingestion_diagnostics.first_seen_at')}</span><strong>{formatDateTime(selected.first_seen_at)}</strong></div>
      <div><span>{t('ingestion_diagnostics.seen_count')}</span><strong>{selected.seen_count || 0}</strong></div>
    </div>
    <section className="detail-section">
      <h4>{t('ingestion_diagnostics.model_capabilities')}</h4>
      {selected.kind === 'device' && selected.capability_summary?.length ? (
        <div className="tag-row">
          {selected.capability_summary.map(capability => <span className="badge badge-active" key={capability}>{t(`device.capabilities.${capability}`)}</span>)}
        </div>
      ) : (
        <p className="empty-block">{selected.kind === 'unknown_device' ? t('ingestion_diagnostics.unknown_capabilities') : t('ingestion_diagnostics.no_model_capabilities')}</p>
      )}
      <p className="section-helper">{selected.kind === 'unknown_device' ? t('ingestion_diagnostics.unknown_capabilities_help') : t('ingestion_diagnostics.model_capabilities_help')}</p>
    </section>
    <section className="detail-section">
      <h4>{t('ingestion_diagnostics.readiness_checks')}</h4>
      <div className="detail-grid">
        {readinessChecks(selected).map(check => (
          <div key={check.key}>
            <span>{t(`ingestion_diagnostics.readiness_check_items.${check.key}`)}</span>
            <strong>{check.ok ? t('common.yes') : t('common.no')}</strong>
          </div>
        ))}
      </div>
      {selectedReadiness ? <p className="section-helper">{t(`ingestion_diagnostics.readiness_help.${selectedReadiness}`)}</p> : null}
    </section>
    <section className="detail-section">
      <h4>{t('ingestion_diagnostics.next_actions')}</h4>
      <div className="drawer-actions">
        {selected.diagnostic_status === 'unknown' && selected.unknown_device_id ? (
          <>
            <Link className="btn-secondary" to={`/unknown-devices?keyword=${encodeURIComponent(selectedKeyword)}&claim_id=${encodeURIComponent(selected.unknown_device_id)}&return_to=${encodeURIComponent('/ingestion-diagnostics')}&return_keyword=${encodeURIComponent(selectedKeyword)}`}>{canClaimUnknown ? t('ingestion_diagnostics.action_claim_unknown') : t('ingestion_diagnostics.view_unknown_device')}</Link>
          </>
        ) : null}
        {selected.diagnostic_status === 'no_telemetry' && selected.device_id ? <Link className="btn-secondary" to={`/devices/${selected.device_id}`}>{t('ingestion_diagnostics.action_check_device')}</Link> : null}
        {selected.diagnostic_status === 'stale' && selected.asset_id ? <Link className="btn-secondary" to={`/assets/${selected.asset_id}`}>{t('ingestion_diagnostics.action_request_location')}</Link> : null}
        {selected.diagnostic_status === 'command_failed' && selected.device_id ? <Link className="btn-secondary" to={`/commands?device_id=${selected.device_id}`}>{t('ingestion_diagnostics.action_review_command')}</Link> : null}
        {selected.diagnostic_status === 'alerting' && selected.device_id ? <Link className="btn-secondary" to={`/alerts?device_id=${selected.device_id}`}>{t('ingestion_diagnostics.action_review_alerts')}</Link> : null}
        {selected.device_id ? <Link className="btn-secondary" to={`/devices/${selected.device_id}`}>{t('ingestion_diagnostics.view_device')}</Link> : null}
        {selected.asset_id ? <Link className="btn-secondary" to={`/assets/${selected.asset_id}`}>{t('ingestion_diagnostics.view_asset')}</Link> : null}
      </div>
      <p className="section-helper">{t('ingestion_diagnostics.next_actions_help')}</p>
    </section>
    <div className="drawer-actions">
      {selected.unknown_device_id ? <Link className="btn-secondary" to={`/unknown-devices?keyword=${encodeURIComponent(selectedKeyword)}&return_to=${encodeURIComponent('/ingestion-diagnostics')}&return_keyword=${encodeURIComponent(selectedKeyword)}`}>{t('ingestion_diagnostics.view_unknown_device')}</Link> : null}
      {selected.device_id ? <Link className="btn-secondary" to={`/commands?device_id=${selected.device_id}`}>{t('ingestion_diagnostics.view_commands')}</Link> : null}
      <Link className="btn-secondary" to={encodedDiagnosticsReturn(selected)}>{t('ingestion_diagnostics.review_again')}</Link>
    </div>
    {selected.last_command_failure ? <p className="form-error">{selected.last_command_failure}</p> : null}
    {selected.kind === 'unknown_device' ? <section className="audit-json-section"><h4>{t('ingestion_diagnostics.sample_payload')}</h4><pre>{jsonText(selected.sample_payload)}</pre></section> : null}
  </ResourceDrawer> : undefined

  if (loading) return <div className="page"><p>{t('common.loading')}</p></div>

  return <div className="page">
    <ResourceWorkspace
      title={t('ingestion_diagnostics.title')}
      countLabel={`${t('common.total')} ${pagination.total}`}
      filters={filters}
      state={failed ? <ResourceErrorState label={t('ingestion_diagnostics.load_failed')} /> : undefined}
      table={<ResourceTable rows={items} rowKey={row => row.device_id || row.unknown_device_id || row.protocol_identity || row.kind} columns={columns} empty={<ResourceEmptyState label={t('ingestion_diagnostics.no_data')} />} />}
      pagination={<ResourcePagination pagination={pagination} pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS} onPageChange={page => updateQuery({ ...query, page })} onPageSizeChange={pageSize => updateQuery(resetResourcePage({ ...query, page_size: pageSize }))} />}
      drawer={drawer}
    />
  </div>
}
