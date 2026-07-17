import { useCallback, useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getAuditLog, getAuditLogsPage } from '../api/client'
import {
  buildResourceSearchParams, parseResourceQuery, resetResourcePage, RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceDrawer, ResourceEmptyState, ResourceErrorState, ResourcePagination, ResourceTable,
  ResourceWorkspace, useResourceFilterDraft, type ResourceColumn,
} from '../components/resource'
import { useAuth } from '../hooks/useAuth'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { AuditLogRecord, Pagination, ResourceListParams } from '../types'

const defaultPageSize = 20
const defaultSort = 'occurred_at:desc'
const emptyPagination: Pagination = { page: 1, page_size: defaultPageSize, total: 0, total_pages: 0 }
const formatDateTime = (value?: string | null) => value ? new Date(value).toLocaleString() : '-'
const auditActionOptions = [
  'asset.created', 'asset.updated', 'asset.archived',
  'asset_device_binding.created', 'asset_device_binding.ended',
  'device.created', 'device.updated', 'device_identity.created', 'device_component.created',
  'unknown_device.ignored', 'unknown_device.blocked', 'unknown_device.claimed',
  'organization.created', 'organization.updated', 'organization.archived',
  'fleet.created', 'fleet.updated', 'fleet.archived',
  'driver.created', 'driver.updated', 'driver.disabled', 'driver.enabled',
  'assignment.created', 'assignment.ended',
  'account.created', 'account.updated', 'account.disabled', 'account.enabled', 'account.password_reset', 'account.role_bindings_replaced',
  'role.created', 'role.updated', 'role.archived', 'role.permissions_replaced',
]
const auditResourceTypeOptions = [
  'asset', 'asset_device_binding', 'device', 'device_identity', 'device_component',
  'unknown_device', 'organization', 'fleet', 'driver', 'driver_asset_assignment', 'account', 'role',
]

function jsonText(value: unknown) {
  if (value === undefined || value === null) return '-'
  return JSON.stringify(value, null, 2)
}

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return !!value && typeof value === 'object' && !Array.isArray(value)
}

function compactValue(value: unknown) {
  if (value === undefined || value === null || value === '') return '-'
  if (typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean') return String(value)
  return JSON.stringify(value)
}

function auditChangeSummary(before: unknown, after: unknown) {
  if (!isPlainObject(before) && !isPlainObject(after)) return []
  const beforeObject = isPlainObject(before) ? before : {}
  const afterObject = isPlainObject(after) ? after : {}
  const keys = Array.from(new Set([...Object.keys(beforeObject), ...Object.keys(afterObject)])).sort()
  return keys
    .filter(key => compactValue(beforeObject[key]) !== compactValue(afterObject[key]))
    .map(key => ({ key, before: compactValue(beforeObject[key]), after: compactValue(afterObject[key]) }))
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
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword', 'action', 'resource_type', 'from', 'to'])
  const submitFilters = () => updateQuery(applyDraft(query))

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

  const filters = <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
    <label className="field-inline"><span>{t('common.search')}</span><input aria-label={t('common.search')} value={draftValue('keyword')} onChange={event => setDraftValue('keyword', event.target.value)} /></label>
    <label className="field-inline"><span>{t('audit.action')}</span><select aria-label={t('audit.action')} value={draftValue('action')} onChange={event => setDraftValue('action', event.target.value)}><option value="">{t('audit.all_actions')}</option>{auditActionOptions.map(action => <option key={action} value={action}>{action}</option>)}</select></label>
    <label className="field-inline"><span>{t('audit.resource_type')}</span><select aria-label={t('audit.resource_type')} value={draftValue('resource_type')} onChange={event => setDraftValue('resource_type', event.target.value)}><option value="">{t('audit.all_resource_types')}</option>{auditResourceTypeOptions.map(type => <option key={type} value={type}>{type}</option>)}</select></label>
    <label className="field-inline"><span>{t('audit.from')}</span><input aria-label={t('audit.from')} type="datetime-local" value={draftValue('from')} onChange={event => setDraftValue('from', event.target.value)} /></label>
    <label className="field-inline"><span>{t('audit.to')}</span><input aria-label={t('audit.to')} type="datetime-local" value={draftValue('to')} onChange={event => setDraftValue('to', event.target.value)} /></label>
    <button className="btn-primary" type="submit">{t('common.filter')}</button>
    <button className="btn-secondary" type="button" onClick={() => updateQuery({ page_size: currentPageSize, sort: defaultSort })}>{t('resource.reset_filters')}</button>
    <button className="btn-secondary" type="button" onClick={() => void load()}>{t('resource.refresh')}</button>
  </form>

  const shown = detail || selected
  const changeSummary = shown ? auditChangeSummary(shown.before_data, shown.after_data) : []
  const drawer = shown ? <ResourceDrawer title={shown.action} onClose={() => setSelected(null)}>
    <div className="detail-grid">
      <div><span>{t('audit.occurred_at')}</span><strong>{formatDateTime(shown.occurred_at)}</strong></div>
      <div><span>{t('audit.actor')}</span><strong>{shown.actor_display_name || shown.actor_username || '-'}</strong></div>
      <div><span>{t('audit.resource_type')}</span><strong>{shown.resource_type}</strong></div>
      <div><span>{t('audit.resource_id')}</span><strong className="audit-id">{shown.resource_id || '-'}</strong></div>
      <div><span>{t('audit.ip_address')}</span><strong>{shown.ip_address || '-'}</strong></div>
      <div><span>{t('audit.user_agent')}</span><strong>{shown.user_agent || '-'}</strong></div>
    </div>
    <section className="audit-json-section">
      <h4>{t('audit.change_summary')}</h4>
      {changeSummary.length ? (
        <table className="audit-change-table">
          <thead><tr><th>{t('audit.field')}</th><th>{t('audit.before_data')}</th><th>{t('audit.after_data')}</th></tr></thead>
          <tbody>{changeSummary.map(row => <tr key={row.key}><td>{row.key}</td><td>{row.before}</td><td>{row.after}</td></tr>)}</tbody>
        </table>
      ) : <p className="audit-no-change">{t('audit.no_change_summary')}</p>}
    </section>
    <section className="audit-json-section"><h4>{t('audit.before_data')}</h4><pre>{jsonText(shown.before_data)}</pre></section>
    <section className="audit-json-section"><h4>{t('audit.after_data')}</h4><pre>{jsonText(shown.after_data)}</pre></section>
    <section className="audit-json-section"><h4>{t('audit.metadata')}</h4><pre>{jsonText(shown.metadata)}</pre></section>
  </ResourceDrawer> : undefined

  if (scopeLoading || loading) return <div className="page"><p>{t('common.loading')}</p></div>
  if (!canRead) return <div className="page"><ResourceErrorState label={t('scope.permission_denied')} /></div>
  if (!hasTenantScope) return <div className="page"><ResourceErrorState label={t('audit.tenant_scope_required')} /></div>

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
