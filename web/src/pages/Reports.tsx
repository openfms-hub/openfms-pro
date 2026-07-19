import { useCallback, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getAssetsPage, getOperationsReportSummary } from '../api/client'
import { DockableOrganizationTreePanel } from '../components/organization'
import {
  buildResourceSearchParams,
  parseResourceQuery,
  resetResourcePage,
  RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceEmptyState,
  ResourcePagination,
  ResourceTable,
  useResourceFilterDraft,
  type ResourceColumn,
} from '../components/resource'
import { NoScopeState } from '../components/ScopeState'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import type { OperationsReportSummary, Pagination, ResourceListParams, VehicleAsset } from '../types'

type ReportKey = 'operations' | 'asset_detail'
type RangeKey = 'today' | 'last_24h' | 'last_7d'

const defaultPageSize = 20
const defaultSort = 'last_seen_at:desc'
const emptyPagination: Pagination = {
  page: 1,
  page_size: defaultPageSize,
  total: 0,
  total_pages: 0,
}

function formatDateTime(value?: string | null) {
  if (!value) return '-'
  return new Date(value).toLocaleString()
}

function buildRange(key: RangeKey) {
  const now = new Date()
  if (key === 'today') {
    const start = new Date(now)
    start.setHours(0, 0, 0, 0)
    return { from: start.toISOString(), to: now.toISOString() }
  }
  const hours = key === 'last_7d' ? 24 * 7 : 24
  return { from: new Date(now.getTime() - hours * 60 * 60 * 1000).toISOString(), to: now.toISOString() }
}

function assetLabel(asset: { asset_name?: string; asset_code?: string; asset_id: string }) {
  return asset.asset_name || asset.asset_code || asset.asset_id
}

function assetDisplayName(asset: VehicleAsset) {
  return asset.plate_no || asset.name || asset.code || asset.id
}

function stringParam(query: ResourceListParams, key: string) {
  const value = query[key]
  return typeof value === 'string' && value !== '' ? value : undefined
}

export default function Reports() {
  const { t } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const { scope, activeScope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const { dockPosition } = useOrganizationTreeDockPreference()
  const activeReport = resolveReportKey(searchParams.get('report'))
  const query = useMemo(
    () => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }),
    [searchParams],
  )
  const requestedOrganizationId = stringParam(query, 'organization_id')
  const visibleOrganizations = useMemo(
    () => organizationsWithinActiveScope(scope, activeScope),
    [scope, activeScope],
  )
  const pageOrganizationScope = useMemo(
    () => resolvePageOrganizationScope(activeScope, visibleOrganizations, requestedOrganizationId),
    [activeScope, requestedOrganizationId, visibleOrganizations],
  )

  const updateQuery = useCallback((nextQuery: ResourceListParams) => {
    setSearchParams(buildResourceSearchParams(nextQuery))
  }, [setSearchParams])

  const updateOrganizationFilter = (organizationId: string) => {
    updateQuery(resetResourcePage({ ...query, organization_id: organizationId, report: activeReport }))
  }

  const clearOrganizationFilter = () => {
    updateQuery(resetResourcePage({ ...query, organization_id: undefined, report: activeReport }))
  }

  const selectReport = (report: ReportKey) => {
    updateQuery(resetResourcePage({
      report,
      organization_id: requestedOrganizationId,
      page_size: typeof query.page_size === 'number' ? query.page_size : defaultPageSize,
      sort: report === 'asset_detail' ? defaultSort : undefined,
    }))
  }

  const dockPanel = dockPosition !== 'hidden' && visibleOrganizations.length ? (
    <DockableOrganizationTreePanel
      position={dockPosition}
      organizations={visibleOrganizations}
      activeScope={activeScope}
      selectedId={requestedOrganizationId}
      onSelect={updateOrganizationFilter}
      onClear={clearOrganizationFilter}
    />
  ) : null

  const reports = [
    { key: 'operations' as const, title: t('report.operations_report'), description: t('report.operations_report_desc') },
    { key: 'asset_detail' as const, title: t('report.asset_detail_report'), description: t('report.asset_detail_report_desc') },
  ]

  return (
    <div className="page reports-page">
      <div className="reports-header">
        <div>
          <h1>{t('report.title')}</h1>
          <p>{t('report.subtitle')}</p>
        </div>
      </div>

      <div className="report-center-tabs" role="tablist" aria-label={t('report.report_list')}>
        {reports.map(report => (
          <button
            key={report.key}
            type="button"
            role="tab"
            aria-selected={activeReport === report.key}
            className={activeReport === report.key ? 'report-center-tab active' : 'report-center-tab'}
            onClick={() => selectReport(report.key)}
          >
            <strong>{report.title}</strong>
            <span>{report.description}</span>
          </button>
        ))}
      </div>

      <div className={`report-workspace report-dock-${dockPosition === 'right' ? 'right' : 'left'}`}>
        {dockPanel}
        <div className="report-content">
          {activeReport === 'operations' ? (
            <OperationsSummaryReport
              organizationId={pageOrganizationScope.organizationId}
              outOfScope={pageOrganizationScope.outOfScope}
              scopeLoading={scopeLoading}
              hasBusinessScope={hasBusinessScope}
            />
          ) : (
            <AssetDetailReport
              query={query}
              updateQuery={updateQuery}
              organizationId={pageOrganizationScope.organizationId}
              outOfScope={pageOrganizationScope.outOfScope}
              scopeLoading={scopeLoading}
              hasBusinessScope={hasBusinessScope}
            />
          )}
        </div>
      </div>
    </div>
  )
}

function resolveReportKey(raw: string | null): ReportKey {
  return raw === 'asset_detail' ? 'asset_detail' : 'operations'
}

function OperationsSummaryReport({
  organizationId,
  outOfScope,
  scopeLoading,
  hasBusinessScope,
}: {
  organizationId?: string
  outOfScope: boolean
  scopeLoading: boolean
  hasBusinessScope: boolean
}) {
  const { t } = useTranslation()
  const [range, setRange] = useState<RangeKey>('last_24h')
  const [summary, setSummary] = useState<OperationsReportSummary | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)

  const load = useCallback(async () => {
    if (!hasBusinessScope || outOfScope) {
      setSummary(null)
      setLoading(false)
      return
    }
    setLoading(true)
    setError(false)
    try {
      const nextRange = buildRange(range)
      const data = await getOperationsReportSummary({
        organization_id: organizationId,
        from: nextRange.from,
        to: nextRange.to,
        asset_type: 'vehicle',
      })
      setSummary(data)
    } catch {
      setSummary(null)
      setError(true)
    } finally {
      setLoading(false)
    }
  }, [hasBusinessScope, organizationId, outOfScope, range])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [load, scopeLoading])

  const content = loading || scopeLoading ? (
    <p>{t('common.loading')}</p>
  ) : !hasBusinessScope ? (
    <NoScopeState />
  ) : outOfScope || error ? (
    <div className="resource-error">{t('report.load_failed')}</div>
  ) : !summary ? (
    <p className="empty-block">{t('report.no_data')}</p>
  ) : (
    <>
      <section className="report-metric-grid">
        <ReportMetric label={t('report.assets_total')} value={summary.assets.total} />
        <ReportMetric label={t('report.assets_online')} value={summary.assets.online} />
        <ReportMetric label={t('report.assets_offline')} value={summary.assets.offline} tone={summary.assets.offline > 0 ? 'warn' : 'good'} />
        <ReportMetric label={t('report.assets_alerting')} value={summary.assets.alerting} tone={summary.assets.alerting > 0 ? 'warn' : 'good'} />
        <ReportMetric label={t('report.open_alerts')} value={summary.open_alerts} tone={summary.open_alerts > 0 ? 'warn' : 'good'} />
        <ReportMetric label={t('report.new_alerts')} value={summary.new_alerts} />
        <ReportMetric label={t('report.closed_alerts')} value={summary.closed_alerts} />
        <ReportMetric label={t('report.reporting_assets')} value={summary.reporting_assets} />
      </section>

      <section className="report-panels">
        <ReportPanel title={t('report.alert_types')} empty={!summary.alert_types.length}>
          {summary.alert_types.map(item => (
            <div className="report-list-row" key={item.type}>
              <strong>{t(`alert.types.${item.type}`)}</strong>
              <span>{item.count}</span>
            </div>
          ))}
        </ReportPanel>
        <ReportPanel title={t('report.top_alert_assets')} empty={!summary.top_alert_assets.length}>
          {summary.top_alert_assets.map(item => (
            <Link className="report-list-row" key={item.asset_id} to={`/alerts?asset_id=${item.asset_id}`}>
              <strong>{assetLabel(item)}</strong>
              <span>{item.count}</span>
            </Link>
          ))}
        </ReportPanel>
        <ReportPanel title={t('report.recent_asset_reports')} empty={!summary.recent_asset_reports.length}>
          {summary.recent_asset_reports.map(item => (
            <Link className="report-list-row" key={item.asset_id} to={`/map?asset_id=${item.asset_id}`}>
              <strong>{assetLabel(item)}</strong>
              <span>{formatDateTime(item.last_telemetry_at)}</span>
            </Link>
          ))}
        </ReportPanel>
      </section>
    </>
  )

  return (
    <ReportWorkspace
      title={t('report.operations_report')}
      description={t('report.operations_report_desc')}
      actions={(
        <>
          <label className="field-inline">
            <span>{t('report.time_range')}</span>
            <select aria-label={t('report.time_range')} value={range} onChange={event => setRange(event.target.value as RangeKey)}>
              <option value="today">{t('report.today')}</option>
              <option value="last_24h">{t('report.last_24h')}</option>
              <option value="last_7d">{t('report.last_7d')}</option>
            </select>
          </label>
          {summary ? <span>{t('report.generated_at')}: {formatDateTime(summary.generated_at)}</span> : null}
        </>
      )}
      meta={summary ? (
        <div className="dashboard-scope-summary">
          <span>{t('report.from_to')}</span>
          <strong>{formatDateTime(summary.from)} - {formatDateTime(summary.to)}</strong>
        </div>
      ) : null}
    >
      {content}
    </ReportWorkspace>
  )
}

function AssetDetailReport({
  query,
  updateQuery,
  organizationId,
  outOfScope,
  scopeLoading,
  hasBusinessScope,
}: {
  query: ResourceListParams
  updateQuery: (query: ResourceListParams) => void
  organizationId?: string
  outOfScope: boolean
  scopeLoading: boolean
  hasBusinessScope: boolean
}) {
  const { t } = useTranslation()
  const [assets, setAssets] = useState<VehicleAsset[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword'])

  const updateAssetQuery = useCallback((nextQuery: ResourceListParams) => {
    updateQuery({ ...nextQuery, report: 'asset_detail' })
  }, [updateQuery])

  const updateFilter = (key: string, value: string) => {
    updateAssetQuery(resetResourcePage({
      ...query,
      [key]: value || undefined,
      report: 'asset_detail',
    }))
  }

  const submitFilters = () => {
    updateAssetQuery(resetResourcePage({
      ...applyDraft(query),
      report: 'asset_detail',
    }))
  }

  const resetFilters = () => {
    updateAssetQuery(resetResourcePage({
      report: 'asset_detail',
      organization_id: stringParam(query, 'organization_id'),
      page_size: currentPageSize,
      sort: stringParam(query, 'sort') || defaultSort,
    }))
  }

  const load = useCallback(async () => {
    if (!hasBusinessScope || outOfScope) {
      setAssets([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    setError(false)
    try {
      const page = await getAssetsPage({
        page: currentPage,
        page_size: currentPageSize,
        keyword: stringParam(query, 'keyword'),
        status: stringParam(query, 'status'),
        organization_id: organizationId,
        online_status: stringParam(query, 'online_status'),
        motion_status: stringParam(query, 'motion_status'),
        has_open_alerts: stringParam(query, 'has_open_alerts'),
        sort: stringParam(query, 'sort') || defaultSort,
      })
      setAssets(page.items)
      setPagination(page.pagination)
    } catch {
      setAssets([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setError(true)
    } finally {
      setLoading(false)
    }
  }, [currentPage, currentPageSize, hasBusinessScope, organizationId, outOfScope, query])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [load, scopeLoading])

  const columns = useMemo<ResourceColumn<VehicleAsset>[]>(() => [
    {
      key: 'asset',
      header: t('vehicle.name'),
      render: asset => (
        <div className="resource-asset-cell">
          <strong>
            <Link className="text-link" to={`/assets/${asset.id}`}>
              {assetDisplayName(asset)}
            </Link>
          </strong>
          <span className="muted-count">{asset.code || '-'}</span>
        </div>
      ),
    },
    { key: 'org', header: t('vehicle.fleet'), render: asset => asset.org_name || '-' },
    { key: 'status', header: t('vehicle.status'), render: asset => asset.status || '-' },
    {
      key: 'online',
      header: t('asset_workspace.online_status'),
      render: asset => <span className={`badge badge-${asset.online_status || 'unknown'}`}>{asset.online_status || 'unknown'}</span>,
    },
    { key: 'motion', header: t('asset_workspace.motion_status'), render: asset => asset.motion_status || 'unknown' },
    { key: 'last_seen', header: t('asset_workspace.last_seen'), render: asset => formatDateTime(asset.last_telemetry_at) },
    { key: 'devices', header: t('resource.bound_devices'), render: asset => asset.bound_device_count ?? 0 },
    { key: 'alerts', header: t('resource.open_alerts'), render: asset => asset.open_alert_count ?? 0 },
    {
      key: 'actions',
      header: t('common.action'),
      render: asset => (
        <div className="table-actions">
          <Link className="text-link" to={`/assets/${asset.id}`}>{t('asset_detail.profile')}</Link>
          <Link className="text-link" to={`/map?asset_id=${asset.id}`}>{t('asset_detail.view_map')}</Link>
          <Link className="text-link" to={`/tracks?asset_id=${asset.id}`}>{t('asset_detail.view_track')}</Link>
          <Link className="text-link" to={`/alerts?asset_id=${asset.id}`}>{t('asset_detail.view_alerts')}</Link>
        </div>
      ),
    },
  ], [t])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={draftValue('keyword')}
          onChange={event => setDraftValue('keyword', event.target.value)}
          placeholder={t('report.asset_search_placeholder')}
        />
      </label>
      <label className="field-inline">
        <span>{t('vehicle.status')}</span>
        <select
          aria-label={t('vehicle.status')}
          value={stringParam(query, 'status') || ''}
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
          value={stringParam(query, 'online_status') || ''}
          onChange={event => updateFilter('online_status', event.target.value)}
        >
          <option value="">{t('common.all')}</option>
          <option value="online">{t('status.online')}</option>
          <option value="offline">{t('status.offline')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('asset_workspace.motion_status')}</span>
        <select
          aria-label={t('asset_workspace.motion_status')}
          value={stringParam(query, 'motion_status') || ''}
          onChange={event => updateFilter('motion_status', event.target.value)}
        >
          <option value="">{t('common.all')}</option>
          <option value="moving">moving</option>
          <option value="stopped">stopped</option>
          <option value="idle">idle</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('asset_workspace.has_open_alerts')}</span>
        <select
          aria-label={t('asset_workspace.has_open_alerts')}
          value={stringParam(query, 'has_open_alerts') || ''}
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

  const table = (
    <ResourceTable
      rows={assets}
      rowKey={asset => asset.id}
      columns={columns}
      empty={<ResourceEmptyState label={t('report.no_asset_rows')} />}
    />
  )

  const content = scopeLoading || loading ? (
    <p>{t('common.loading')}</p>
  ) : !hasBusinessScope ? (
    <NoScopeState />
  ) : outOfScope ? (
    <div className="resource-error">{t('scope.out_of_scope')}</div>
  ) : error ? (
    <div className="resource-error">{t('report.load_failed')}</div>
  ) : (
    <>
      {table}
      <ResourcePagination
        pagination={pagination}
        onPageChange={nextPage => updateAssetQuery({ ...query, report: 'asset_detail', page: nextPage })}
        pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS}
        onPageSizeChange={nextPageSize => updateAssetQuery(resetResourcePage({ ...query, report: 'asset_detail', page_size: nextPageSize }))}
      />
    </>
  )

  return (
    <ReportWorkspace
      title={t('report.asset_detail_report')}
      description={t('report.asset_detail_report_desc')}
      actions={<span>{t('common.total')} {pagination.total}</span>}
      filters={filters}
    >
      {content}
    </ReportWorkspace>
  )
}

function ReportWorkspace({
  title,
  description,
  actions,
  filters,
  meta,
  children,
}: {
  title: ReactNode
  description?: ReactNode
  actions?: ReactNode
  filters?: ReactNode
  meta?: ReactNode
  children: ReactNode
}) {
  return (
    <section className="report-section">
      <div className="report-section-header">
        <div>
          <h2>{title}</h2>
          {description ? <p>{description}</p> : null}
          {meta}
        </div>
        {actions ? <div className="reports-actions">{actions}</div> : null}
      </div>
      {filters ? <div className="report-filter-bar">{filters}</div> : null}
      <div className="report-section-body">{children}</div>
    </section>
  )
}

function ReportMetric({ label, value, tone }: { label: string; value: number; tone?: 'good' | 'warn' }) {
  return (
    <div className={tone ? `report-metric report-metric-${tone}` : 'report-metric'}>
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  )
}

function ReportPanel({ title, empty, children }: { title: string; empty: boolean; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <div className="report-panel">
      <h2>{title}</h2>
      {empty ? <p className="dashboard-empty-line">{t('report.no_data')}</p> : children}
    </div>
  )
}
