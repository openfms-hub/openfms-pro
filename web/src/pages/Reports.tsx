import { useCallback, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getAlertsPage, getAssetsPage, getDevicesPage, getDriversPage, getOperationsReportSummary } from '../api/client'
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
import type { AlertListItem, Device, DriverRecord, OperationsReportSummary, Pagination, ResourceListParams, VehicleAsset } from '../types'

type ReportKey = 'operations' | 'asset_detail' | 'device_detail' | 'alert_detail' | 'driver_detail'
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

function csvEscape(value: unknown) {
  const text = value === undefined || value === null ? '' : String(value)
  return /[",\n\r]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text
}

function downloadCsv(filename: string, headers: string[], rows: unknown[][]) {
  const csv = [headers, ...rows].map(row => row.map(csvEscape).join(',')).join('\n')
  const blob = new Blob([`\uFEFF${csv}`], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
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

const alertTypeLabels: Record<string, string> = {
  sos: 'alert.types.sos',
  overspeed: 'alert.types.overspeed',
  power_off: 'alert.types.power_off',
  vibration: 'alert.types.vibration',
  geofence_enter: 'alert.types.geofence_enter',
  geofence_exit: 'alert.types.geofence_exit',
  offline: 'alert.types.offline',
  adas_warning: 'alert.types.adas_warning',
  dms_warning: 'alert.types.dms_warning',
}

const severityClass: Record<string, string> = {
  info: 'badge-info',
  warning: 'badge-warning',
  critical: 'badge-critical',
}

function alertTime(alert: AlertListItem) {
  return alert.triggered_at || alert.ts || alert.created_at
}

function driverAssetLabels(driver: DriverRecord) {
  return (driver.current_assets || [])
    .map(asset => asset.asset_name || asset.asset_code || asset.asset_id)
    .filter(Boolean)
    .join('; ')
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
      sort: report === 'operations' ? undefined : report === 'driver_detail' ? 'name:asc' : defaultSort,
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
    { key: 'device_detail' as const, title: t('report.device_detail_report'), description: t('report.device_detail_report_desc') },
    { key: 'alert_detail' as const, title: t('report.alert_detail_report'), description: t('report.alert_detail_report_desc') },
    { key: 'driver_detail' as const, title: t('report.driver_detail_report'), description: t('report.driver_detail_report_desc') },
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
          ) : activeReport === 'asset_detail' ? (
            <AssetDetailReport
              query={query}
              updateQuery={updateQuery}
              organizationId={pageOrganizationScope.organizationId}
              outOfScope={pageOrganizationScope.outOfScope}
              scopeLoading={scopeLoading}
              hasBusinessScope={hasBusinessScope}
            />
          ) : activeReport === 'device_detail' ? (
            <DeviceDetailReport
              query={query}
              updateQuery={updateQuery}
              organizationId={pageOrganizationScope.organizationId}
              outOfScope={pageOrganizationScope.outOfScope}
              scopeLoading={scopeLoading}
              hasBusinessScope={hasBusinessScope}
            />
          ) : activeReport === 'alert_detail' ? (
            <AlertDetailReport
              query={query}
              updateQuery={updateQuery}
              organizationId={pageOrganizationScope.organizationId}
              outOfScope={pageOrganizationScope.outOfScope}
              scopeLoading={scopeLoading}
              hasBusinessScope={hasBusinessScope}
            />
          ) : (
            <DriverDetailReport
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
  if (raw === 'asset_detail' || raw === 'device_detail' || raw === 'alert_detail' || raw === 'driver_detail') return raw
  return 'operations'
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

  const exportCsv = () => {
    downloadCsv(
      'openfms-assets-report.csv',
      [
        t('vehicle.name'),
        t('vehicle.code'),
        t('vehicle.fleet'),
        t('vehicle.status'),
        t('asset_workspace.online_status'),
        t('asset_workspace.motion_status'),
        t('asset_workspace.last_seen'),
        t('resource.bound_devices'),
        t('resource.open_alerts'),
      ],
      assets.map(asset => [
        assetDisplayName(asset),
        asset.code || '',
        asset.org_name || '',
        asset.status || '',
        asset.online_status || 'unknown',
        asset.motion_status || 'unknown',
        formatDateTime(asset.last_telemetry_at),
        asset.bound_device_count ?? 0,
        asset.open_alert_count ?? 0,
      ]),
    )
  }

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
      actions={(
        <>
          <span>{t('common.total')} {pagination.total}</span>
          <button className="btn-secondary" type="button" disabled={!assets.length || loading || scopeLoading} onClick={exportCsv}>{t('report.export_csv')}</button>
        </>
      )}
      filters={filters}
    >
      {content}
    </ReportWorkspace>
  )
}

function DeviceDetailReport({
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
  const [devices, setDevices] = useState<Device[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword'])

  const updateDeviceQuery = useCallback((nextQuery: ResourceListParams) => {
    updateQuery({ ...nextQuery, report: 'device_detail' })
  }, [updateQuery])

  const updateFilter = (key: string, value: string) => {
    updateDeviceQuery(resetResourcePage({
      ...query,
      [key]: value || undefined,
      report: 'device_detail',
    }))
  }

  const submitFilters = () => {
    updateDeviceQuery(resetResourcePage({
      ...applyDraft(query),
      report: 'device_detail',
    }))
  }

  const resetFilters = () => {
    updateDeviceQuery(resetResourcePage({
      report: 'device_detail',
      organization_id: stringParam(query, 'organization_id'),
      page_size: currentPageSize,
      sort: stringParam(query, 'sort') || defaultSort,
    }))
  }

  const load = useCallback(async () => {
    if (!hasBusinessScope || outOfScope) {
      setDevices([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    setError(false)
    try {
      const page = await getDevicesPage({
        page: currentPage,
        page_size: currentPageSize,
        keyword: stringParam(query, 'keyword'),
        status: stringParam(query, 'status'),
        device_type: stringParam(query, 'device_type'),
        protocol: stringParam(query, 'protocol'),
        binding_state: stringParam(query, 'binding_state'),
        organization_id: organizationId,
        sort: stringParam(query, 'sort') || defaultSort,
      })
      setDevices(page.items)
      setPagination(page.pagination)
    } catch {
      setDevices([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setError(true)
    } finally {
      setLoading(false)
    }
  }, [currentPage, currentPageSize, hasBusinessScope, organizationId, outOfScope, query])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [load, scopeLoading])

  const exportCsv = () => {
    downloadCsv(
      'openfms-devices-report.csv',
      [
        t('device.name'),
        t('device.device_id'),
        t('device.model'),
        t('device.type'),
        t('device.protocol'),
        t('device_detail.lifecycle'),
        t('device.status'),
        t('device.asset'),
        t('runtime.latest_telemetry'),
      ],
      devices.map(device => [
        device.name || device.device_id || '',
        device.device_id || device.serial_no || '',
        device.model_code || '',
        device.device_type || '',
        device.protocol_hint || device.protocol || '',
        device.lifecycle_status || '',
        device.status || '',
        device.bound_asset?.name || device.bound_asset?.code || device.bound_asset?.id || '',
        formatDateTime(device.runtime?.latest_telemetry_at || device.latest_telemetry?.ts),
      ]),
    )
  }

  const columns = useMemo<ResourceColumn<Device>[]>(() => [
    {
      key: 'name',
      header: t('device.name'),
      render: device => (
        <div className="resource-asset-cell">
          <strong><Link className="text-link" to={`/devices/${device.id}`}>{device.name || device.device_id}</Link></strong>
          <span className="muted-count">{device.device_id || device.serial_no || '-'}</span>
        </div>
      ),
    },
    { key: 'model', header: t('device.model'), render: device => device.model_code || '-' },
    { key: 'type', header: t('device.type'), render: device => device.device_type || '-' },
    { key: 'protocol', header: t('device.protocol'), render: device => device.protocol_hint || device.protocol || '-' },
    { key: 'lifecycle', header: t('device_detail.lifecycle'), render: device => device.lifecycle_status || '-' },
    {
      key: 'status',
      header: t('device.status'),
      render: device => <span className={`badge badge-${device.status}`}>{device.status}</span>,
    },
    {
      key: 'asset',
      header: t('device.asset'),
      render: device => device.bound_asset?.id ? (
        <Link className="text-link" to={`/assets/${device.bound_asset.id}`}>{device.bound_asset.name || device.bound_asset.code || device.bound_asset.id}</Link>
      ) : '-',
    },
    { key: 'last_seen', header: t('runtime.latest_telemetry'), render: device => formatDateTime(device.runtime?.latest_telemetry_at || device.latest_telemetry?.ts) },
    {
      key: 'actions',
      header: t('common.action'),
      render: device => (
        <div className="table-actions">
          <Link className="text-link" to={`/devices/${device.id}`}>{t('device.detail')}</Link>
          {device.bound_asset?.id ? <Link className="text-link" to={`/assets/${device.bound_asset.id}`}>{t('device_detail.view_asset')}</Link> : null}
          {device.bound_asset?.id ? <Link className="text-link" to={`/map?asset_id=${device.bound_asset.id}`}>{t('device_detail.view_map')}</Link> : null}
        </div>
      ),
    },
  ], [t])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input aria-label={t('common.search')} value={draftValue('keyword')} onChange={event => setDraftValue('keyword', event.target.value)} placeholder={t('report.device_search_placeholder')} />
      </label>
      <label className="field-inline">
        <span>{t('device.status')}</span>
        <select aria-label={t('device.status')} value={stringParam(query, 'status') || ''} onChange={event => updateFilter('status', event.target.value)}>
          <option value="">{t('common.all')}</option>
          <option value="active">{t('device.status_active')}</option>
          <option value="inactive">{t('device.status_inactive')}</option>
          <option value="offline">{t('device.status_offline')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('device.type')}</span>
        <select aria-label={t('device.type')} value={stringParam(query, 'device_type') || ''} onChange={event => updateFilter('device_type', event.target.value)}>
          <option value="">{t('common.all')}</option>
          <option value="gps_tracker">{t('device.type_gps_tracker')}</option>
          <option value="mdvr">{t('device.type_mdvr')}</option>
          <option value="dashcam">{t('device.type_dashcam')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('device.protocol')}</span>
        <select aria-label={t('device.protocol')} value={stringParam(query, 'protocol') || ''} onChange={event => updateFilter('protocol', event.target.value)}>
          <option value="">{t('common.all')}</option>
          <option value="jtt808">{t('device.protocol_jtt808')}</option>
          <option value="teltonika_fmb">{t('device.protocol_teltonika_fmb')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('device.asset')}</span>
        <select aria-label={t('device.asset')} value={stringParam(query, 'binding_state') || ''} onChange={event => updateFilter('binding_state', event.target.value)}>
          <option value="">{t('common.all')}</option>
          <option value="bound">{t('device.binding_bound')}</option>
          <option value="unbound">{t('device.binding_unbound')}</option>
        </select>
      </label>
      <button className="btn-primary" type="submit">{t('common.filter')}</button>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </form>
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
      <ResourceTable rows={devices} rowKey={device => device.id} columns={columns} empty={<ResourceEmptyState label={t('report.no_device_rows')} />} />
      <ResourcePagination
        pagination={pagination}
        onPageChange={nextPage => updateDeviceQuery({ ...query, report: 'device_detail', page: nextPage })}
        pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS}
        onPageSizeChange={nextPageSize => updateDeviceQuery(resetResourcePage({ ...query, report: 'device_detail', page_size: nextPageSize }))}
      />
    </>
  )

  return (
    <ReportWorkspace
      title={t('report.device_detail_report')}
      description={t('report.device_detail_report_desc')}
      actions={(
        <>
          <span>{t('common.total')} {pagination.total}</span>
          <button className="btn-secondary" type="button" disabled={!devices.length || loading || scopeLoading} onClick={exportCsv}>{t('report.export_csv')}</button>
        </>
      )}
      filters={filters}
    >
      {content}
    </ReportWorkspace>
  )
}

function AlertDetailReport({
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
  const [alerts, setAlerts] = useState<AlertListItem[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword'])

  const updateAlertQuery = useCallback((nextQuery: ResourceListParams) => {
    updateQuery({ ...nextQuery, report: 'alert_detail' })
  }, [updateQuery])

  const updateFilter = (key: string, value: string) => {
    updateAlertQuery(resetResourcePage({
      ...query,
      [key]: value || undefined,
      report: 'alert_detail',
    }))
  }

  const submitFilters = () => {
    updateAlertQuery(resetResourcePage({
      ...applyDraft(query),
      report: 'alert_detail',
    }))
  }

  const resetFilters = () => {
    updateAlertQuery(resetResourcePage({
      report: 'alert_detail',
      organization_id: stringParam(query, 'organization_id'),
      page_size: currentPageSize,
      sort: stringParam(query, 'sort') || defaultSort,
    }))
  }

  const load = useCallback(async () => {
    if (!hasBusinessScope || outOfScope) {
      setAlerts([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    setError(false)
    try {
      const page = await getAlertsPage({
        page: currentPage,
        page_size: currentPageSize,
        keyword: stringParam(query, 'keyword'),
        status: stringParam(query, 'status'),
        severity: stringParam(query, 'severity'),
        type: stringParam(query, 'type'),
        asset_id: stringParam(query, 'asset_id'),
        organization_id: organizationId,
        sort: stringParam(query, 'sort') || defaultSort,
      })
      setAlerts(page.items)
      setPagination(page.pagination)
    } catch {
      setAlerts([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setError(true)
    } finally {
      setLoading(false)
    }
  }, [currentPage, currentPageSize, hasBusinessScope, organizationId, outOfScope, query])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [load, scopeLoading])

  const exportCsv = () => {
    downloadCsv(
      'openfms-alerts-report.csv',
      [
        t('alert.severity'),
        t('alert.status'),
        t('alert.title_text'),
        t('alert.asset'),
        t('alert.device'),
        t('alert.type'),
        t('alert.triggered_at'),
        t('alert.last_seen'),
      ],
      alerts.map(alert => [
        t(`alert.severities.${alert.severity}`),
        alert.status || '',
        alert.title || alert.detail || alert.id,
        alert.asset_name || alert.asset_code || alert.asset_id || '',
        alert.device_name || alert.device_id || '',
        t(alertTypeLabels[alert.type] || alert.type),
        formatDateTime(alertTime(alert)),
        formatDateTime(alert.last_seen_at),
      ]),
    )
  }

  const columns = useMemo<ResourceColumn<AlertListItem>[]>(() => [
    {
      key: 'severity',
      header: t('alert.severity'),
      render: alert => <span className={`badge ${severityClass[alert.severity] || 'badge-info'}`}>{t(`alert.severities.${alert.severity}`)}</span>,
    },
    { key: 'status', header: t('alert.status'), render: alert => <span className={`badge badge-${alert.status || 'active'}`}>{alert.status || '-'}</span> },
    {
      key: 'title',
      header: t('alert.title_text'),
      render: alert => (
        <div className="resource-asset-cell">
          <strong><Link className="text-link" to={`/alerts?alert_id=${alert.id}`}>{alert.title || alert.detail || alert.id}</Link></strong>
          <span className="muted-count">{alert.detail || '-'}</span>
        </div>
      ),
    },
    {
      key: 'asset',
      header: t('alert.asset'),
      render: alert => alert.asset_id ? <Link className="text-link" to={`/assets/${alert.asset_id}`}>{alert.asset_name || alert.asset_code || alert.asset_id}</Link> : '-',
    },
    { key: 'device', header: t('alert.device'), render: alert => alert.device_name || alert.device_id || '-' },
    { key: 'type', header: t('alert.type'), render: alert => t(alertTypeLabels[alert.type] || alert.type) },
    { key: 'triggered', header: t('alert.triggered_at'), render: alert => formatDateTime(alertTime(alert)) },
    { key: 'last_seen', header: t('alert.last_seen'), render: alert => formatDateTime(alert.last_seen_at) },
    {
      key: 'actions',
      header: t('common.action'),
      render: alert => (
        <div className="table-actions">
          <Link className="text-link" to={`/alerts?alert_id=${alert.id}`}>{t('alert.detail')}</Link>
          {alert.asset_id ? <Link className="text-link" to={`/tracks?asset_id=${alert.asset_id}&alert_id=${alert.id}&alert_time=${encodeURIComponent(alertTime(alert))}&alert_type=${encodeURIComponent(alert.type)}`}>{t('asset_detail.view_track')}</Link> : null}
          {alert.asset_id ? <Link className="text-link" to={`/map?asset_id=${alert.asset_id}`}>{t('asset_detail.view_map')}</Link> : null}
        </div>
      ),
    },
  ], [t])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input aria-label={t('common.search')} value={draftValue('keyword')} onChange={event => setDraftValue('keyword', event.target.value)} placeholder={t('report.alert_search_placeholder')} />
      </label>
      <label className="field-inline">
        <span>{t('alert.status_filter')}</span>
        <select aria-label={t('alert.status_filter')} value={stringParam(query, 'status') || ''} onChange={event => updateFilter('status', event.target.value)}>
          <option value="">{t('alert.all_statuses')}</option>
          <option value="active">active</option>
          <option value="acknowledged">{t('alert.acknowledged')}</option>
          <option value="closed">{t('alert.closed')}</option>
          <option value="cleared">cleared</option>
          <option value="suppressed">suppressed</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('alert.severity_filter')}</span>
        <select aria-label={t('alert.severity_filter')} value={stringParam(query, 'severity') || ''} onChange={event => updateFilter('severity', event.target.value)}>
          <option value="">{t('alert.all_severities')}</option>
          <option value="info">{t('alert.severities.info')}</option>
          <option value="warning">{t('alert.severities.warning')}</option>
          <option value="critical">{t('alert.severities.critical')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('alert.type_filter')}</span>
        <select aria-label={t('alert.type_filter')} value={stringParam(query, 'type') || ''} onChange={event => updateFilter('type', event.target.value)}>
          <option value="">{t('alert.all_types')}</option>
          {Object.keys(alertTypeLabels).map(type => <option key={type} value={type}>{t(alertTypeLabels[type])}</option>)}
        </select>
      </label>
      <button className="btn-primary" type="submit">{t('common.filter')}</button>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </form>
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
      <ResourceTable rows={alerts} rowKey={alert => alert.id} columns={columns} empty={<ResourceEmptyState label={t('report.no_alert_rows')} />} />
      <ResourcePagination
        pagination={pagination}
        onPageChange={nextPage => updateAlertQuery({ ...query, report: 'alert_detail', page: nextPage })}
        pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS}
        onPageSizeChange={nextPageSize => updateAlertQuery(resetResourcePage({ ...query, report: 'alert_detail', page_size: nextPageSize }))}
      />
    </>
  )

  return (
    <ReportWorkspace
      title={t('report.alert_detail_report')}
      description={t('report.alert_detail_report_desc')}
      actions={(
        <>
          <span>{t('common.total')} {pagination.total}</span>
          <button className="btn-secondary" type="button" disabled={!alerts.length || loading || scopeLoading} onClick={exportCsv}>{t('report.export_csv')}</button>
        </>
      )}
      filters={filters}
    >
      {content}
    </ReportWorkspace>
  )
}

function DriverDetailReport({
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
  const [drivers, setDrivers] = useState<DriverRecord[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const currentSort = stringParam(query, 'sort')
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword'])

  const updateDriverQuery = useCallback((nextQuery: ResourceListParams) => {
    updateQuery({ ...nextQuery, report: 'driver_detail' })
  }, [updateQuery])

  const updateFilter = (key: string, value: string) => {
    updateDriverQuery(resetResourcePage({
      ...query,
      [key]: value || undefined,
      report: 'driver_detail',
    }))
  }

  const submitFilters = () => {
    updateDriverQuery(resetResourcePage({
      ...applyDraft(query),
      report: 'driver_detail',
    }))
  }

  const resetFilters = () => {
    updateDriverQuery(resetResourcePage({
      report: 'driver_detail',
      organization_id: stringParam(query, 'organization_id'),
      page_size: currentPageSize,
      sort: 'name:asc',
    }))
  }

  const load = useCallback(async () => {
    if (!hasBusinessScope || outOfScope) {
      setDrivers([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    setError(false)
    try {
      const page = await getDriversPage({
        page: currentPage,
        page_size: currentPageSize,
        keyword: stringParam(query, 'keyword'),
        organization_id: organizationId,
        status: stringParam(query, 'status'),
        license_status: stringParam(query, 'license_status'),
        sort: currentSort && currentSort !== defaultSort ? currentSort : 'name:asc',
      })
      setDrivers(page.items)
      setPagination(page.pagination)
    } catch {
      setDrivers([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setError(true)
    } finally {
      setLoading(false)
    }
  }, [currentPage, currentPageSize, currentSort, hasBusinessScope, organizationId, outOfScope, query])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [load, scopeLoading])

  const exportCsv = () => {
    downloadCsv(
      'openfms-drivers-report.csv',
      [
        t('driver.driver'),
        t('driver.employee_no'),
        t('driver.organization'),
        t('driver.status'),
        t('driver.phone'),
        t('driver.email'),
        t('driver.license_no'),
        t('driver.license_class'),
        t('driver.license_expiry'),
        t('driver.license_status'),
        t('driver.current_assets'),
      ],
      drivers.map(driver => [
        driver.name,
        driver.employee_no || '',
        driver.org_name || t('driver.unassigned'),
        t(`driver.statuses.${driver.driver_status}`),
        driver.phone || '',
        driver.email || '',
        driver.license_no || '',
        driver.license_class || '',
        driver.license_expiry || '',
        t(`driver.license_statuses.${driver.license_status}`),
        driverAssetLabels(driver),
      ]),
    )
  }

  const columns = useMemo<ResourceColumn<DriverRecord>[]>(() => [
    {
      key: 'driver',
      header: t('driver.driver'),
      render: driver => (
        <div className="resource-asset-cell">
          <strong><Link className="text-link" to={`/drivers?driver_id=${driver.id}`}>{driver.name}</Link></strong>
          <span className="muted-count">{driver.employee_no || '-'}</span>
        </div>
      ),
    },
    { key: 'organization', header: t('driver.organization'), render: driver => driver.org_name || t('driver.unassigned') },
    { key: 'status', header: t('driver.status'), render: driver => <span className={`badge badge-${driver.driver_status}`}>{t(`driver.statuses.${driver.driver_status}`)}</span> },
    { key: 'license_class', header: t('driver.license_class'), render: driver => driver.license_class?.toUpperCase() || '-' },
    { key: 'license_status', header: t('driver.license_status'), render: driver => <span className={`badge driver-license-${driver.license_status}`}>{t(`driver.license_statuses.${driver.license_status}`)}</span> },
    {
      key: 'assets',
      header: t('driver.current_assets'),
      render: driver => driver.current_assets?.length ? (
        <div className="table-actions">
          {driver.current_assets.slice(0, 2).map(asset => (
            <Link className="text-link" key={asset.assignment_id} to={`/assets/${asset.asset_id}`}>{asset.asset_name || asset.asset_code || asset.asset_id}</Link>
          ))}
          {driver.current_assets.length > 2 ? <span className="muted-count">+{driver.current_assets.length - 2}</span> : null}
        </div>
      ) : String(driver.active_assignment_count || 0),
    },
    { key: 'phone', header: t('driver.phone'), render: driver => driver.phone || '-' },
    {
      key: 'actions',
      header: t('common.action'),
      render: driver => (
        <div className="table-actions">
          <Link className="text-link" to={`/drivers?driver_id=${driver.id}`}>{t('driver.inspect')}</Link>
          {driver.current_assets?.[0]?.asset_id ? <Link className="text-link" to={`/assets/${driver.current_assets[0].asset_id}`}>{t('report.view_asset')}</Link> : null}
        </div>
      ),
    },
  ], [t])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input aria-label={t('common.search')} value={draftValue('keyword')} onChange={event => setDraftValue('keyword', event.target.value)} placeholder={t('report.driver_search_placeholder')} />
      </label>
      <label className="field-inline">
        <span>{t('driver.status')}</span>
        <select aria-label={t('driver.status')} value={stringParam(query, 'status') || ''} onChange={event => updateFilter('status', event.target.value)}>
          <option value="">{t('driver.all_statuses')}</option>
          <option value="active">{t('driver.statuses.active')}</option>
          <option value="suspended">{t('driver.statuses.suspended')}</option>
          <option value="inactive">{t('driver.statuses.inactive')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('driver.license_status')}</span>
        <select aria-label={t('driver.license_status')} value={stringParam(query, 'license_status') || ''} onChange={event => updateFilter('license_status', event.target.value)}>
          <option value="">{t('driver.all_license_statuses')}</option>
          <option value="valid">{t('driver.license_statuses.valid')}</option>
          <option value="expiring">{t('driver.license_statuses.expiring')}</option>
          <option value="expired">{t('driver.license_statuses.expired')}</option>
          <option value="missing">{t('driver.license_statuses.missing')}</option>
        </select>
      </label>
      <button className="btn-primary" type="submit">{t('common.filter')}</button>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </form>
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
      <ResourceTable rows={drivers} rowKey={driver => driver.id} columns={columns} empty={<ResourceEmptyState label={t('report.no_driver_rows')} />} />
      <ResourcePagination
        pagination={pagination}
        onPageChange={nextPage => updateDriverQuery({ ...query, report: 'driver_detail', page: nextPage })}
        pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS}
        onPageSizeChange={nextPageSize => updateDriverQuery(resetResourcePage({ ...query, report: 'driver_detail', page_size: nextPageSize }))}
      />
    </>
  )

  return (
    <ReportWorkspace
      title={t('report.driver_detail_report')}
      description={t('report.driver_detail_report_desc')}
      actions={(
        <>
          <span>{t('common.total')} {pagination.total}</span>
          <button className="btn-secondary" type="button" disabled={!drivers.length || loading || scopeLoading} onClick={exportCsv}>{t('report.export_csv')}</button>
        </>
      )}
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
