import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getDashboardOverview } from '../api/client'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { DashboardOverview } from '../types'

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

  const { assets, devices, alerts, unknown_devices: unknownDevices, notifications } = overview.sections

  return (
    <div className="page dashboard-page">
      <div className="dashboard-header">
        <div>
          <h1>{t('dashboard.title')}</h1>
          <p>{overview.scope.organization_name || t(`dashboard.scope_${overview.scope.scope_kind}`)}</p>
        </div>
        <span>{t('dashboard.generated_at')}: {formatDateTime(overview.generated_at)}</span>
      </div>

      <section className="dashboard-grid">
        {assets.visible && (
          <DashboardCard title={t('dashboard.assets')} value={assets.total} to="/vehicles">
            <Metric label={t('dashboard.online')} value={assets.online} tone="good" />
            <Metric label={t('dashboard.offline')} value={assets.offline} />
            <Metric label={t('dashboard.alerting')} value={assets.alerting} tone="warn" />
          </DashboardCard>
        )}
        {devices.visible && (
          <DashboardCard title={t('dashboard.devices')} value={devices.total} to="/devices">
            <Metric label={t('dashboard.online')} value={devices.online} tone="good" />
            <Metric label={t('dashboard.offline')} value={devices.offline} />
            <Metric label={t('dashboard.stale')} value={devices.stale} tone="warn" />
          </DashboardCard>
        )}
        {alerts.visible && (
          <DashboardCard title={t('dashboard.alerts')} value={alerts.open} to="/alerts">
            <Metric label={t('dashboard.active')} value={alerts.active} tone="warn" />
            <Metric label={t('dashboard.acknowledged')} value={alerts.acknowledged} />
            <Metric label={t('dashboard.closed_today')} value={alerts.closed_today} tone="good" />
          </DashboardCard>
        )}
        {unknownDevices.visible && (
          <DashboardCard title={t('dashboard.unknown_devices')} value={unknownDevices.open} to="/unknown-devices">
            <Metric label={t('dashboard.pending_governance')} value={unknownDevices.open} tone="warn" />
          </DashboardCard>
        )}
        {notifications.visible && (
          <DashboardCard title={t('dashboard.notifications')} value={notifications.unread} to="/notifications">
            <Metric label={t('dashboard.unread')} value={notifications.unread} tone="warn" />
          </DashboardCard>
        )}
      </section>

      <section className="dashboard-lists">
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

      {overview.quick_links.length ? (
        <section className="dashboard-quick-links">
          {overview.quick_links.map(link => (
            <Link key={link.key} to={link.path}>{t(link.label_key)}</Link>
          ))}
        </section>
      ) : null}
    </div>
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
