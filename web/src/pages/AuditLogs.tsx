import { useCallback, useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getAuditLog, getAuditLogsPage } from '../api/client'
import {
  buildResourceSearchParams, parseResourceQuery, resetResourcePage, RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceDrawer, ResourceEmptyState, ResourceErrorState, ResourcePagination, ResourceTable,
  ResourceWorkspace, type ResourceColumn,
} from '../components/resource'
import { useAuth } from '../hooks/useAuth'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { AuditLogRecord, Pagination, ResourceListParams } from '../types'

const defaultPageSize = 20
const defaultSort = 'occurred_at:desc'
const emptyPagination: Pagination = { page: 1, page_size: defaultPageSize, total: 0, total_pages: 0 }
const formatDateTime = (value?: string | null) => value ? new Date(value).toLocaleString() : '-'

function jsonText(value: unknown) {
  if (value === undefined || value === null) return '-'
  return JSON.stringify(value, null, 2)
}

export default function AuditLogs() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const { hasTenantScope, loading: scopeLoading } = useOrganizationScope()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(() => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }), [searchParams])
  const [items, setItems] = useState<AuditLogRecord[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [failed, setFailed] = useState(false)
  const [selected, setSelected] = useState<AuditLogRecord | null>(null)
  const [detail, setDetail] = useState<AuditLogRecord | null>(null)

  const canRead = !!user?.permissions.includes('audit:read')
  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const value = (key: string) => typeof query[key] === 'string' ? query[key] as string : ''
  const updateQuery = useCallback((next: ResourceListParams) => setSearchParams(buildResourceSearchParams(next)), [setSearchParams])
  const updateFilter = (key: string, next: string) => updateQuery(resetResourcePage({ ...query, [key]: next || undefined }))

  const load = useCallback(async () => {
    if (!canRead || !hasTenantScope) {
      setItems([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    setFailed(false)
    try {
      const response = await getAuditLogsPage({
        page: currentPage,
        page_size: currentPageSize,
        keyword: value('keyword'),
        action: value('action'),
        resource_type: value('resource_type'),
        actor_account_id: value('actor_account_id'),
        resource_id: value('resource_id'),
        from: value('from') ? new Date(value('from')).toISOString() : undefined,
        to: value('to') ? new Date(value('to')).toISOString() : undefined,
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
  }, [canRead, hasTenantScope, currentPage, currentPageSize, query])

  useEffect(() => { if (!scopeLoading) void load() }, [scopeLoading, load])
  useEffect(() => {
    if (!selected) { setDetail(null); return }
    let live = true
    getAuditLog(selected.id).then(next => { if (live) setDetail(next) }).catch(() => { if (live) setDetail(selected) })
    return () => { live = false }
  }, [selected])

  const columns = useMemo<ResourceColumn<AuditLogRecord>[]>(() => [
    { key: 'occurred_at', header: t('audit.occurred_at'), render: row => formatDateTime(row.occurred_at) },
    { key: 'actor', header: t('audit.actor'), render: row => row.actor_display_name || row.actor_username || '-' },
    { key: 'action', header: t('audit.action'), render: row => <span className="audit-code">{row.action}</span> },
    { key: 'resource_type', header: t('audit.resource_type'), render: row => row.resource_type },
    { key: 'resource_id', header: t('audit.resource_id'), render: row => <span className="audit-id">{row.resource_id || '-'}</span> },
    { key: 'actions', header: t('common.action'), render: row => <button className="btn-secondary" type="button" onClick={() => setSelected(row)}>{t('common.view')}</button> },
  ], [t])

  const filters = <>
    <label className="field-inline"><span>{t('common.search')}</span><input aria-label={t('common.search')} value={value('keyword')} onChange={event => updateFilter('keyword', event.target.value)} /></label>
    <label className="field-inline"><span>{t('audit.action')}</span><input aria-label={t('audit.action')} value={value('action')} onChange={event => updateFilter('action', event.target.value)} /></label>
    <label className="field-inline"><span>{t('audit.resource_type')}</span><input aria-label={t('audit.resource_type')} value={value('resource_type')} onChange={event => updateFilter('resource_type', event.target.value)} /></label>
    <label className="field-inline"><span>{t('audit.from')}</span><input aria-label={t('audit.from')} type="datetime-local" value={value('from')} onChange={event => updateFilter('from', event.target.value)} /></label>
    <label className="field-inline"><span>{t('audit.to')}</span><input aria-label={t('audit.to')} type="datetime-local" value={value('to')} onChange={event => updateFilter('to', event.target.value)} /></label>
    <button className="btn-secondary" type="button" onClick={() => updateQuery({ page_size: currentPageSize, sort: defaultSort })}>{t('resource.reset_filters')}</button>
    <button className="btn-secondary" type="button" onClick={() => void load()}>{t('resource.refresh')}</button>
  </>

  const shown = detail || selected
  const drawer = shown ? <ResourceDrawer title={shown.action} onClose={() => setSelected(null)}>
    <div className="detail-grid">
      <div><span>{t('audit.occurred_at')}</span><strong>{formatDateTime(shown.occurred_at)}</strong></div>
      <div><span>{t('audit.actor')}</span><strong>{shown.actor_display_name || shown.actor_username || '-'}</strong></div>
      <div><span>{t('audit.resource_type')}</span><strong>{shown.resource_type}</strong></div>
      <div><span>{t('audit.resource_id')}</span><strong className="audit-id">{shown.resource_id || '-'}</strong></div>
      <div><span>{t('audit.ip_address')}</span><strong>{shown.ip_address || '-'}</strong></div>
      <div><span>{t('audit.user_agent')}</span><strong>{shown.user_agent || '-'}</strong></div>
    </div>
    <section className="audit-json-section"><h4>{t('audit.before_data')}</h4><pre>{jsonText(shown.before_data)}</pre></section>
    <section className="audit-json-section"><h4>{t('audit.after_data')}</h4><pre>{jsonText(shown.after_data)}</pre></section>
    <section className="audit-json-section"><h4>{t('audit.metadata')}</h4><pre>{jsonText(shown.metadata)}</pre></section>
  </ResourceDrawer> : undefined

  if (scopeLoading || loading) return <div className="page"><p>{t('common.loading')}</p></div>
  if (!hasTenantScope) return <div className="page"><ResourceErrorState label={t('audit.tenant_scope_required')} /></div>
  if (!canRead) return <div className="page"><ResourceErrorState label={t('scope.permission_denied')} /></div>

  return <div className="page">
    <ResourceWorkspace
      title={t('audit.title')}
      countLabel={`${t('common.total')} ${pagination.total}`}
      filters={filters}
      state={failed ? <ResourceErrorState label={t('audit.load_failed')} /> : undefined}
      table={<ResourceTable rows={items} rowKey={row => row.id} columns={columns} empty={<ResourceEmptyState label={t('audit.no_data')} />} />}
      pagination={<ResourcePagination pagination={pagination} pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS} onPageChange={page => updateQuery({ ...query, page })} onPageSizeChange={pageSize => updateQuery(resetResourcePage({ ...query, page_size: pageSize }))} />}
      drawer={drawer}
    />
  </div>
}
