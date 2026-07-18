import { useCallback, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getOperationsReportSummary } from '../api/client'
import { DockableOrganizationTreePanel } from '../components/organization'
import { NoScopeState } from '../components/ScopeState'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import type { OperationsReportSummary } from '../types'

type RangeKey = 'today' | 'last_24h' | 'last_7d'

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

export default function Reports() {
  const { t } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const { scope, activeScope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const { dockPosition } = useOrganizationTreeDockPreference()
  const [range, setRange] = useState<RangeKey>('last_24h')
  const [summary, setSummary] = useState<OperationsReportSummary | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const requestedOrganizationId = searchParams.get('organization_id') || undefined
  const visibleOrganizations = useMemo(
    () => organizationsWithinActiveScope(scope, activeScope),
    [scope, activeScope],
  )
  const pageOrganizationScope = useMemo(
    () => resolvePageOrganizationScope(activeScope, visibleOrganizations, requestedOrganizationId),
    [activeScope, requestedOrganizationId, visibleOrganizations],
  )

  const load = useCallback(async () => {
    if (!hasBusinessScope || pageOrganizationScope.outOfScope) {
      setSummary(null)
      setLoading(false)
      return
    }
    setLoading(true)
    setError(false)
    try {
      const nextRange = buildRange(range)
      const data = await getOperationsReportSummary({
        organization_id: pageOrganizationScope.organizationId,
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
  }, [hasBusinessScope, pageOrganizationScope, range])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [load, scopeLoading])

  const updateOrganizationFilter = (organizationId: string) => {
    const next = new URLSearchParams(searchParams)
    next.set('organization_id', organizationId)
    setSearchParams(next)
  }

  const clearOrganizationFilter = () => {
    const next = new URLSearchParams(searchParams)
    next.delete('organization_id')
    setSearchParams(next)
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

  const content = loading || scopeLoading ? (
    <p>{t('common.loading')}</p>
  ) : !hasBusinessScope ? (
    <NoScopeState />
  ) : pageOrganizationScope.outOfScope || error ? (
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
    <div className="page reports-page">
      <div className="reports-header">
        <div>
          <h1>{t('report.title')}</h1>
          <p>{t('report.subtitle')}</p>
          {summary ? (
            <div className="dashboard-scope-summary">
              <span>{t('report.from_to')}</span>
              <strong>{formatDateTime(summary.from)} - {formatDateTime(summary.to)}</strong>
            </div>
          ) : null}
        </div>
        <div className="reports-actions">
          <label className="field-inline">
            <span>{t('report.time_range')}</span>
            <select aria-label={t('report.time_range')} value={range} onChange={event => setRange(event.target.value as RangeKey)}>
              <option value="today">{t('report.today')}</option>
              <option value="last_24h">{t('report.last_24h')}</option>
              <option value="last_7d">{t('report.last_7d')}</option>
            </select>
          </label>
          {summary ? <span>{t('report.generated_at')}: {formatDateTime(summary.generated_at)}</span> : null}
        </div>
      </div>
      <div className={`report-workspace report-dock-${dockPosition === 'right' ? 'right' : 'left'}`}>
        {dockPanel}
        <div className="report-content">{content}</div>
      </div>
    </div>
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
