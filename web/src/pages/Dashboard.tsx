import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getDashboardOverview } from '../api/client'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { DashboardMetric, DashboardOverview, DashboardWorkItem } from '../types'

const formatDateTime = (value?: string | null) => value ? new Date(value).toLocaleString() : '-'

export default function Dashboard() {
  const { t } = useTranslation()
  const { activeScope, loading: scopeLoading, error: scopeError, hasBusinessScope } = useOrganizationScope()
  const [overview, setOverview] = useState<DashboardOverview | null>(null)
  const [loading, setLoading] = useState(true)
  const [failed, setFailed] = useState(false)

  const organizationId = activeScope.kind === 'organization' ? activeScope.organization_id : undefined

  useEffect(() => {
    if (scopeLoading) return
    if (scopeError || !hasBusinessScope || activeScope.kind === 'none') {
      setOverview(null)
      setLoading(false)
      return
    }
    let live = true
    setLoading(true)
    setFailed(false)
    getDashboardOverview({ organization_id: organizationId, recent_limit: 5 })
      .then(data => {
        if (live) setOverview(data)
      })
      .catch(() => {
        if (live) {
          setOverview(null)
          setFailed(true)
        }
      })
      .finally(() => {
        if (live) setLoading(false)
      })
    return () => { live = false }
  }, [scopeLoading, scopeError, hasBusinessScope, activeScope.kind, organizationId])

  const visibleSectionCount = useMemo(() => {
    if (!overview) return 0
    return Object.values(overview.sections).filter(section => section.visible).length
  }, [overview])

  if (scopeLoading || loading) {
    return <div className="page"><p>{t('common.loading')}</p></div>
  }
  if (scopeError || failed) {
    return <div className="page"><div className="resource-error">{t('dashboard.load_failed')}</div></div>
  }
  if (!hasBusinessScope || activeScope.kind === 'none') {
    return <div className="page"><div className="resource-empty">{t('dashboard.no_scope')}</div></div>
  }
  if (!overview || visibleSectionCount === 0) {
    return <div className="page"><div className="resource-empty">{t('dashboard.no_visible_sections')}</div></div>
  }

  const { alerts, unknown_devices: unknownDevices, notifications } = overview.sections
  const scopeSummary = overview.scope_summary || overview.scope
  const metrics = overview.metrics?.length ? overview.metrics : fallbackMetrics(overview)
  const workItems = overview.work_items?.length ? overview.work_items : fallbackWorkItems(overview)
  const quickActions = overview.quick_actions?.length ? overview.quick_actions : overview.quick_links

  return (
    <div className="page dashboard-page">
      <div className="dashboard-header">
        <div>
          <h1>{t('dashboard.title')}</h1>
          <p>{scopeSummary.organization_name || t(`dashboard.scope_${scopeSummary.scope_kind}`)}</p>
          <div className="dashboard-scope-summary">
            <span>{t('dashboard.scope_summary')}</span>
            <strong>{scopeSummary.organization_name || t(`dashboard.scope_${scopeSummary.scope_kind}`)}</strong>
          </div>
        </div>
        <span>{t('dashboard.generated_at')}: {formatDateTime(overview.generated_at)}</span>
      </div>

      <section className="dashboard-grid">
        {metrics.map(metric => (
          <DashboardMetricCard key={metric.key} metric={metric} />
        ))}
      </section>

      <section className="dashboard-lists">
        <div className="dashboard-panel dashboard-work-items">
          <div className="dashboard-panel-title">
            <h2>{t('dashboard.work_items')}</h2>
          </div>
          {workItems.length ? workItems.map(item => (
            <Link className="dashboard-list-row" key={item.key} to={item.link?.href || fallbackResourcePath(item.resource)}>
              <strong>{item.title}</strong>
              <span>{item.subtitle || item.resource}</span>
              <em className={`badge ${item.severity ? `severity-${item.severity}` : ''}`}>{item.status || t('dashboard.pending')}</em>
            </Link>
          )) : <p className="dashboard-empty-line">{t('dashboard.no_work_items')}</p>}
        </div>
        {alerts.visible && (
          <div className="dashboard-panel">
            <div className="dashboard-panel-title">
              <h2>{t('dashboard.recent_alerts')}</h2>
              <Link to="/alerts">{t('common.view')}</Link>
            </div>
            {alerts.recent.length ? alerts.recent.map(alert => (
              <Link className="dashboard-list-row" key={alert.id} to={`/alerts?keyword=${encodeURIComponent(alert.title)}`}>
                <strong>{alert.title}</strong>
                <span>{alert.asset_name || alert.asset_code || alert.device_name || '-'}</span>
                <em className={`badge severity-${alert.severity}`}>{alert.severity}</em>
              </Link>
            )) : <p className="dashboard-empty-line">{t('dashboard.no_recent_alerts')}</p>}
          </div>
        )}
        {unknownDevices.visible && (
          <div className="dashboard-panel">
            <div className="dashboard-panel-title">
              <h2>{t('dashboard.recent_unknown_devices')}</h2>
              <Link to="/unknown-devices">{t('common.view')}</Link>
            </div>
            {unknownDevices.recent.length ? unknownDevices.recent.map(device => (
              <Link className="dashboard-list-row" key={device.id} to={`/unknown-devices?keyword=${encodeURIComponent(device.normalized_value)}`}>
                <strong>{device.normalized_value}</strong>
                <span>{device.protocol} / {device.identity_type}</span>
                <em className="badge">{device.status}</em>
              </Link>
            )) : <p className="dashboard-empty-line">{t('dashboard.no_unknown_devices')}</p>}
          </div>
        )}
        {notifications.visible && (
          <div className="dashboard-panel">
            <div className="dashboard-panel-title">
              <h2>{t('dashboard.recent_notifications')}</h2>
              <Link to="/notifications">{t('common.view')}</Link>
            </div>
            {notifications.recent.length ? notifications.recent.map(notification => (
              <Link className="dashboard-list-row" key={notification.id} to="/notifications">
                <strong>{notification.title}</strong>
                <span>{notification.channel}</span>
                <em className="badge">{notification.status}</em>
              </Link>
            )) : <p className="dashboard-empty-line">{t('dashboard.no_notifications')}</p>}
          </div>
        )}
      </section>

      {quickActions.length ? (
        <section className="dashboard-quick-links">
          {quickActions.map(link => (
            <Link key={link.key} to={link.href || link.path}>{t(link.label_key)}</Link>
          ))}
        </section>
      ) : null}
    </div>
  )
}

function DashboardMetricCard({ metric }: { metric: DashboardMetric }) {
  const { t } = useTranslation()
  const tone = metric.severity === 'warning' || metric.severity === 'critical' ? 'warn' : metric.severity === 'normal' ? 'good' : undefined
  return (
    <DashboardCard title={t(metric.label_key)} value={metric.value} to={metric.link?.href || fallbackResourcePath(metric.link?.resource)}>
      <Metric label={t('dashboard.action')} value={metric.value} tone={tone} />
    </DashboardCard>
  )
}

function DashboardCard({ title, value, to, children }: { title: string; value: number; to: string; children: React.ReactNode }) {
  return (
    <Link className="dashboard-card" to={to}>
      <span>{title}</span>
      <strong>{value}</strong>
      <div className="dashboard-metrics">{children}</div>
    </Link>
  )
}

function Metric({ label, value, tone }: { label: string; value: number; tone?: 'good' | 'warn' }) {
  return <span className={tone ? `dashboard-metric metric-${tone}` : 'dashboard-metric'}>{label}: <b>{value}</b></span>
}

function fallbackMetrics(overview: DashboardOverview): DashboardMetric[] {
  const metrics: DashboardMetric[] = []
  const { assets, devices, alerts, unknown_devices: unknownDevices, notifications } = overview.sections
  if (assets.visible) metrics.push({ key: 'assets_total', label_key: 'dashboard.assets', value: assets.total, link: { resource: 'vehicles', href: '/vehicles' } })
  if (devices.visible) metrics.push({ key: 'devices_total', label_key: 'dashboard.devices', value: devices.total, link: { resource: 'devices', href: '/devices' } })
  if (alerts.visible) metrics.push({ key: 'alerts_open', label_key: 'dashboard.alerts', value: alerts.open, severity: alerts.open > 0 ? 'warning' : 'normal', link: { resource: 'alerts', href: '/alerts?status=active', filters: { status: 'active' } } })
  if (unknownDevices.visible) metrics.push({ key: 'unknown_devices_open', label_key: 'dashboard.unknown_devices', value: unknownDevices.open, severity: unknownDevices.open > 0 ? 'warning' : 'normal', link: { resource: 'unknown_devices', href: '/unknown-devices?status=new', filters: { status: 'new' } } })
  if (notifications.visible) metrics.push({ key: 'notifications_unread', label_key: 'dashboard.notifications', value: notifications.unread, severity: notifications.unread > 0 ? 'warning' : 'normal', link: { resource: 'notifications', href: '/notifications' } })
  return metrics
}

function fallbackWorkItems(overview: DashboardOverview): DashboardWorkItem[] {
  const items: DashboardWorkItem[] = []
  overview.sections.alerts.recent.forEach(alert => {
    items.push({
      id: alert.id,
      key: `alert:${alert.id}`,
      resource: 'alerts',
      title: alert.title,
      subtitle: alert.asset_name || alert.asset_code || alert.device_name,
      status: alert.status,
      severity: alert.severity,
      occurred_at: alert.last_seen_at,
      link: { resource: 'alerts', href: `/alerts?alert_id=${alert.id}`, filters: { alert_id: alert.id } },
    })
  })
  overview.sections.unknown_devices.recent.forEach(device => {
    items.push({
      id: device.id,
      key: `unknown_device:${device.id}`,
      resource: 'unknown_devices',
      title: device.normalized_value,
      subtitle: `${device.protocol} / ${device.identity_type}`,
      status: device.status,
      severity: device.status === 'new' ? 'warning' : 'normal',
      occurred_at: device.last_seen_at,
      link: { resource: 'unknown_devices', href: `/unknown-devices?keyword=${encodeURIComponent(device.normalized_value)}`, filters: { keyword: device.normalized_value } },
    })
  })
  overview.sections.notifications.recent.forEach(notification => {
    items.push({
      id: notification.id,
      key: `notification:${notification.id}`,
      resource: 'notifications',
      title: notification.title,
      subtitle: notification.channel,
      status: notification.status,
      occurred_at: notification.created_at,
      link: { resource: 'notifications', href: '/notifications' },
    })
  })
  return items
}

function fallbackResourcePath(resource?: string) {
  switch (resource) {
    case 'alerts': return '/alerts'
    case 'devices': return '/devices'
    case 'vehicles': return '/vehicles'
    case 'unknown_devices': return '/unknown-devices'
    case 'notifications': return '/notifications'
    case 'map': return '/map'
    default: return '/'
  }
}
