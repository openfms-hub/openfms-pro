import { useCallback, useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router-dom'
import { getAlertsPage } from '../api/client'
import {
  buildResourceSearchParams,
  parseResourceQuery,
  resetResourcePage,
  RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceDrawer,
  ResourceEmptyState,
  ResourceLoadingState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  type ResourceColumn,
} from '../components/resource'
import { NoScopeState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { AlertListItem, Pagination, ResourceListParams } from '../types'

const defaultPageSize = 20
const defaultSort = 'last_seen_at:desc'

const emptyPagination: Pagination = {
  page: 1,
  page_size: defaultPageSize,
  total: 0,
  total_pages: 0,
}

const TYPE_LABELS: Record<string, string> = {
  overspeed: 'alert.types.overspeed',
  geofence_enter: 'alert.types.geofence_enter',
  geofence_exit: 'alert.types.geofence_exit',
  offline: 'alert.types.offline',
}

const SEVERITY_CLASS: Record<string, string> = {
  info: 'badge-info',
  warning: 'badge-warning',
  critical: 'badge-critical',
}

function formatDate(value?: string | null) {
  if (!value) return '-'
  return new Date(value).toLocaleString()
}

function alertTime(alert: AlertListItem) {
  return alert.triggered_at || alert.ts || alert.created_at
}

export default function Alerts() {
  const { t } = useTranslation()
  const { scope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(
    () => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }),
    [searchParams],
  )
  const [alerts, setAlerts] = useState<AlertListItem[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [drawerAlert, setDrawerAlert] = useState<AlertListItem | null>(null)

  const stringParam = (key: string) => {
    const value = query[key]
    return typeof value === 'string' && value !== '' ? value : undefined
  }

  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize

  const updateQuery = useCallback((nextQuery: ResourceListParams) => {
    setSearchParams(buildResourceSearchParams(nextQuery))
  }, [setSearchParams])

  const updateFilter = (key: string, value: string) => {
    updateQuery(resetResourcePage({
      ...query,
      [key]: value || undefined,
    }))
  }

  const load = useCallback(async () => {
    if (!hasBusinessScope) {
      setAlerts([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    try {
      const page = await getAlertsPage({
        page: currentPage,
        page_size: currentPageSize,
        keyword: stringParam('keyword'),
        status: stringParam('status'),
        severity: stringParam('severity'),
        type: stringParam('type'),
        organization_id: stringParam('organization_id'),
        sort: stringParam('sort') || defaultSort,
      })
      setAlerts(page.items)
      setPagination(page.pagination)
    } catch {
      setAlerts([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
    }
    setLoading(false)
  }, [currentPage, currentPageSize, hasBusinessScope, query])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, load])

  useEffect(() => {
    setDrawerAlert(alert => alert && alerts.some(item => item.id === alert.id) ? alert : null)
  }, [alerts])

  const resetFilters = () => {
    updateQuery(resetResourcePage({
      page_size: currentPageSize,
      sort: stringParam('sort') || defaultSort,
    }))
  }

  const columns = useMemo<ResourceColumn<AlertListItem>[]>(() => [
    {
      key: 'severity',
      header: t('alert.severity'),
      render: alert => <span className={`badge ${SEVERITY_CLASS[alert.severity] || 'badge-info'}`}>{t(`alert.severities.${alert.severity}`)}</span>,
    },
    {
      key: 'status',
      header: t('alert.status'),
      render: alert => <span className={`badge badge-${alert.status || 'active'}`}>{alert.status || '-'}</span>,
    },
    {
      key: 'title',
      header: t('alert.title_text'),
      render: alert => (
        <div className="resource-asset-cell">
          <strong>{alert.title || alert.detail || alert.id}</strong>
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
    { key: 'type', header: t('alert.type'), render: alert => t(TYPE_LABELS[alert.type] || alert.type) },
    { key: 'triggered', header: t('alert.triggered_at'), render: alert => formatDate(alertTime(alert)) },
    { key: 'last_seen', header: t('alert.last_seen'), render: alert => formatDate(alert.last_seen_at) },
    {
      key: 'actions',
      header: t('common.action'),
      render: alert => (
        <button className="btn-secondary" type="button" onClick={() => setDrawerAlert(alert)}>{t('alert.detail')}</button>
      ),
    },
  ], [t])

  const filters = (
    <>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={stringParam('keyword') || ''}
          onChange={event => updateFilter('keyword', event.target.value)}
          placeholder={t('alert.title_text')}
        />
      </label>
      {scope?.organizations.length ? (
        <label className="field-inline">
          <span>{t('scope.organization_filter')}</span>
          <select
            aria-label={t('scope.organization_filter')}
            value={stringParam('organization_id') || ''}
            onChange={event => updateFilter('organization_id', event.target.value)}
          >
            <option value="">{t('scope.all_organizations')}</option>
            {scope.organizations.map(org => (
              <option key={org.id} value={org.id}>{org.name}</option>
            ))}
          </select>
        </label>
      ) : null}
      <label className="field-inline">
        <span>{t('alert.status_filter')}</span>
        <select
          aria-label={t('alert.status_filter')}
          value={stringParam('status') || ''}
          onChange={event => updateFilter('status', event.target.value)}
        >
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
        <select
          aria-label={t('alert.severity_filter')}
          value={stringParam('severity') || ''}
          onChange={event => updateFilter('severity', event.target.value)}
        >
          <option value="">{t('alert.all_severities')}</option>
          <option value="info">{t('alert.severities.info')}</option>
          <option value="warning">{t('alert.severities.warning')}</option>
          <option value="critical">{t('alert.severities.critical')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('alert.type_filter')}</span>
        <select
          aria-label={t('alert.type_filter')}
          value={stringParam('type') || ''}
          onChange={event => updateFilter('type', event.target.value)}
        >
          <option value="">{t('alert.all_types')}</option>
          <option value="overspeed">{t('alert.types.overspeed')}</option>
          <option value="geofence_enter">{t('alert.types.geofence_enter')}</option>
          <option value="geofence_exit">{t('alert.types.geofence_exit')}</option>
          <option value="offline">{t('alert.types.offline')}</option>
          <option value="adas_warning">adas_warning</option>
          <option value="dms_warning">dms_warning</option>
        </select>
      </label>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </>
  )

  const table = (
    <ResourceTable
      rows={alerts}
      rowKey={alert => alert.id}
      columns={columns}
      empty={<ResourceEmptyState label={t('alert.no_data')} />}
    />
  )

  const state = scopeLoading || loading
    ? <ResourceLoadingState label={t('common.loading')} />
    : !hasBusinessScope
      ? <NoScopeState />
      : alerts.length === 0
        ? undefined
        : undefined

  const drawer = drawerAlert ? (
    <ResourceDrawer title={t('alert.drawer_title')} onClose={() => setDrawerAlert(null)}>
      <div className="detail-grid">
        <div><span>{t('alert.status')}</span><strong>{drawerAlert.status || '-'}</strong></div>
        <div><span>{t('alert.severity')}</span><strong>{drawerAlert.severity}</strong></div>
        <div><span>{t('alert.type')}</span><strong>{drawerAlert.type}</strong></div>
        <div><span>{t('alert.triggered_at')}</span><strong>{formatDate(alertTime(drawerAlert))}</strong></div>
      </div>
      <p>{drawerAlert.detail}</p>
    </ResourceDrawer>
  ) : null

  return (
    <div className="page">
      <ResourceWorkspace
        title={t('alert.workspace_title')}
        countLabel={`${pagination.total} ${t('common.total')}`}
        filters={filters}
        state={state}
        table={table}
        pagination={(
          <ResourcePagination
            pagination={pagination}
            pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS}
            onPageChange={page => updateQuery({ ...query, page })}
            onPageSizeChange={pageSize => updateQuery(resetResourcePage({ ...query, page_size: pageSize }))}
          />
        )}
        drawer={drawer}
      />
    </div>
  )
}
