import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import {
  getAlertsPage,
  getAssetMarkerRules,
  getAssetsPage,
  getCommandsPage,
  getDashboardOverview,
  getIngestionDiagnosticsPage,
  getMapSettings,
  getUnknownDevicesPage,
} from '../api/client'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type {
  AlertListItem,
  AssetCommandRecord,
  AssetMarkerRule,
  DashboardOverview,
  IngestionDiagnosticItem,
  MapSettings,
  UnknownDevice,
  VehicleAsset,
} from '../types'

type ScenarioStatus = 'ready' | 'warning' | 'blocked'

interface DemoScenarioData {
  dashboard?: DashboardOverview
  assets: VehicleAsset[]
  diagnostics: IngestionDiagnosticItem[]
  alerts: AlertListItem[]
  commands: AssetCommandRecord[]
  unknownDevices: UnknownDevice[]
  mapSettings?: MapSettings
  markerRules: AssetMarkerRule[]
  generatedAt: string
}

interface ScenarioCard {
  key: string
  title: string
  description: string
  status: ScenarioStatus
  metric: string
  link: string
  action: string
}

const formatDateTime = (value?: string | null) => value ? new Date(value).toLocaleString() : '-'

export default function DemoScenarios() {
  const { t } = useTranslation()
  const { activeScope, loading: scopeLoading, error: scopeError, hasBusinessScope } = useOrganizationScope()
  const [data, setData] = useState<DemoScenarioData | null>(null)
  const [loading, setLoading] = useState(true)
  const [failed, setFailed] = useState(false)

  const organizationId = activeScope.kind === 'organization' ? activeScope.organization_id : undefined

  const load = useCallback(async () => {
    if (scopeLoading) return
    if (scopeError || !hasBusinessScope || activeScope.kind === 'none') {
      setData(null)
      setLoading(false)
      return
    }
    setLoading(true)
    setFailed(false)
    try {
      const [dashboard, assets, diagnostics, alerts, commands, unknownDevices, mapSettings, markerRules] = await Promise.all([
        getDashboardOverview({ organization_id: organizationId, recent_limit: 5 }),
        getAssetsPage({ page: 1, page_size: 20, organization_id: organizationId, sort: 'last_seen_at:desc' }),
        getIngestionDiagnosticsPage({ page: 1, page_size: 8, organization_id: organizationId, sort: 'last_seen_at:desc' }),
        getAlertsPage({ page: 1, page_size: 8, organization_id: organizationId, sort: 'last_seen_at:desc' }),
        getCommandsPage({ page: 1, page_size: 8, organization_id: organizationId, sort: 'created_at:desc' }),
        getUnknownDevicesPage({ page: 1, page_size: 8, status: 'new', sort: 'last_seen_at:desc' }),
        getMapSettings(),
        getAssetMarkerRules(),
      ])
      setData({
        dashboard,
        assets: assets.items,
        diagnostics: diagnostics.items,
        alerts: alerts.items,
        commands: commands.items,
        unknownDevices: unknownDevices.items,
        mapSettings,
        markerRules,
        generatedAt: new Date().toISOString(),
      })
    } catch {
      setData(null)
      setFailed(true)
    } finally {
      setLoading(false)
    }
  }, [scopeLoading, scopeError, hasBusinessScope, activeScope.kind, organizationId])

  useEffect(() => { void load() }, [load])

  const demoAsset = useMemo(() => {
    if (!data?.assets.length) return undefined
    return data.assets.find(asset => asset.code === '沪A1002' || asset.plate_no === '沪A1002' || asset.name === '沪A1002')
      || data.assets.find(asset => asset.last_telemetry_at || asset.current_state)
      || data.assets[0]
  }, [data])

  const cards = useMemo<ScenarioCard[]>(() => {
    if (!data) return []
    const positionedAssets = data.assets.filter(asset => asset.last_telemetry_at || asset.current_state).length
    const openAlerts = data.dashboard?.sections.alerts.open ?? data.alerts.filter(alert => alert.status !== 'closed').length
    const liveCommands = data.commands.filter(command => command.command_type === 'start_live_video' || command.live_stream).length
    const activeMarkerRules = data.markerRules.filter(rule => rule.enabled).length
    const openUnknownDevices = data.dashboard?.sections.unknown_devices.open ?? data.unknownDevices.length
    return [
      {
        key: 'assets',
        title: t('demo_scenarios.cards.assets.title'),
        description: t('demo_scenarios.cards.assets.description'),
        status: data.assets.length > 0 ? 'ready' : 'blocked',
        metric: t('demo_scenarios.metrics.asset_count', { count: data.assets.length }),
        link: demoAsset ? `/assets/${demoAsset.id}` : '/vehicles',
        action: t('demo_scenarios.actions.open_asset'),
      },
      {
        key: 'map',
        title: t('demo_scenarios.cards.map.title'),
        description: t('demo_scenarios.cards.map.description'),
        status: positionedAssets > 0 ? 'ready' : data.assets.length > 0 ? 'warning' : 'blocked',
        metric: t('demo_scenarios.metrics.positioned_assets', { count: positionedAssets }),
        link: demoAsset ? `/map?asset_id=${demoAsset.id}` : '/map',
        action: t('demo_scenarios.actions.open_map'),
      },
      {
        key: 'ingestion',
        title: t('demo_scenarios.cards.ingestion.title'),
        description: t('demo_scenarios.cards.ingestion.description'),
        status: data.diagnostics.length > 0 ? 'ready' : 'warning',
        metric: t('demo_scenarios.metrics.diagnostics', { count: data.diagnostics.length }),
        link: '/ingestion-diagnostics',
        action: t('demo_scenarios.actions.open_diagnostics'),
      },
      {
        key: 'formal_ingestion',
        title: t('demo_scenarios.cards.formal_ingestion.title'),
        description: t('demo_scenarios.cards.formal_ingestion.description'),
        status: data.diagnostics.some(item => item.kind === 'device' && item.protocol_identity === '13800001002') ? 'ready' : 'warning',
        metric: t('demo_scenarios.metrics.formal_identity', { identity: '13800001002' }),
        link: '/ingestion-diagnostics?keyword=13800001002',
        action: t('demo_scenarios.actions.open_formal_ingestion'),
      },
      {
        key: 'unknown_devices',
        title: t('demo_scenarios.cards.unknown_devices.title'),
        description: t('demo_scenarios.cards.unknown_devices.description'),
        status: openUnknownDevices > 0 ? 'ready' : 'warning',
        metric: t('demo_scenarios.metrics.unknown_devices', { count: openUnknownDevices }),
        link: '/unknown-devices?status=new',
        action: t('demo_scenarios.actions.open_unknown_devices'),
      },
      {
        key: 'alerts',
        title: t('demo_scenarios.cards.alerts.title'),
        description: t('demo_scenarios.cards.alerts.description'),
        status: openAlerts > 0 ? 'ready' : 'warning',
        metric: t('demo_scenarios.metrics.open_alerts', { count: openAlerts }),
        link: '/alerts',
        action: t('demo_scenarios.actions.open_alerts'),
      },
      {
        key: 'commands',
        title: t('demo_scenarios.cards.commands.title'),
        description: t('demo_scenarios.cards.commands.description'),
        status: data.commands.length > 0 ? 'ready' : 'warning',
        metric: t('demo_scenarios.metrics.commands', { count: data.commands.length }),
        link: '/commands',
        action: t('demo_scenarios.actions.open_commands'),
      },
      {
        key: 'video',
        title: t('demo_scenarios.cards.video.title'),
        description: t('demo_scenarios.cards.video.description'),
        status: liveCommands > 0 ? 'ready' : 'warning',
        metric: t('demo_scenarios.metrics.live_commands', { count: liveCommands }),
        link: '/commands?command_type=start_live_video',
        action: t('demo_scenarios.actions.open_live_commands'),
      },
      {
        key: 'reports',
        title: t('demo_scenarios.cards.reports.title'),
        description: t('demo_scenarios.cards.reports.description'),
        status: 'ready',
        metric: t('demo_scenarios.metrics.report_types', { count: 4 }),
        link: '/reports',
        action: t('demo_scenarios.actions.open_reports'),
      },
      {
        key: 'settings',
        title: t('demo_scenarios.cards.settings.title'),
        description: t('demo_scenarios.cards.settings.description'),
        status: data.mapSettings && activeMarkerRules > 0 ? 'ready' : 'warning',
        metric: t('demo_scenarios.metrics.marker_rules', { count: activeMarkerRules }),
        link: '/system-settings',
        action: t('demo_scenarios.actions.open_settings'),
      },
    ]
  }, [data, demoAsset, t])

  if (scopeLoading || loading) return <div className="page"><p>{t('common.loading')}</p></div>
  if (scopeError || failed) return <div className="page"><div className="resource-error">{t('demo_scenarios.load_failed')}</div></div>
  if (!hasBusinessScope || activeScope.kind === 'none') return <div className="page"><div className="resource-empty">{t('dashboard.no_scope')}</div></div>
  if (!data) return <div className="page"><div className="resource-empty">{t('demo_scenarios.no_data')}</div></div>

  const scopeName = data.dashboard?.scope_summary?.organization_name || data.dashboard?.scope.organization_name || t(`dashboard.scope_${data.dashboard?.scope_summary?.scope_kind || data.dashboard?.scope.scope_kind || 'tenant'}`)

  return (
    <div className="page demo-scenarios-page">
      <div className="dashboard-header">
        <div>
          <h1>{t('demo_scenarios.title')}</h1>
          <p>{t('demo_scenarios.subtitle')}</p>
          <div className="dashboard-scope-summary">
            <span>{t('dashboard.scope_summary')}</span>
            <strong>{scopeName}</strong>
          </div>
        </div>
        <span>{t('dashboard.generated_at')}: {formatDateTime(data.generatedAt)}</span>
      </div>

      <section className="demo-scenario-grid">
        {cards.map(card => (
          <Link className={`demo-scenario-card scenario-${card.status}`} key={card.key} to={card.link}>
            <div>
              <span className={`scenario-status-dot status-${card.status}`} aria-hidden="true" />
              <strong>{card.title}</strong>
            </div>
            <p>{card.description}</p>
            <footer>
              <span>{card.metric}</span>
              <em>{card.action}</em>
            </footer>
          </Link>
        ))}
      </section>

      <section className="dashboard-lists">
        <div className="dashboard-panel dashboard-work-items">
          <div className="dashboard-panel-title">
            <h2>{t('demo_scenarios.acceptance_path')}</h2>
          </div>
          {acceptanceSteps(demoAsset?.id).map(step => (
            <Link className="dashboard-list-row" key={step.key} to={step.href}>
              <strong>{t(`demo_scenarios.steps.${step.key}.title`)}</strong>
              <span>{t(`demo_scenarios.steps.${step.key}.description`)}</span>
              <em className="badge badge-info">{step.order}</em>
            </Link>
          ))}
        </div>
        <div className="dashboard-panel">
          <div className="dashboard-panel-title">
            <h2>{t('demo_scenarios.recent_context')}</h2>
          </div>
          <div className="detail-grid">
            <div><span>{t('dashboard.assets')}</span><strong>{data.dashboard?.sections.assets.total ?? data.assets.length}</strong></div>
            <div><span>{t('dashboard.devices')}</span><strong>{data.dashboard?.sections.devices.total ?? '-'}</strong></div>
            <div><span>{t('dashboard.alerts')}</span><strong>{data.dashboard?.sections.alerts.open ?? data.alerts.length}</strong></div>
            <div><span>{t('dashboard.unknown_devices')}</span><strong>{data.dashboard?.sections.unknown_devices.open ?? '-'}</strong></div>
            <div><span>{t('map_settings.current_provider')}</span><strong>{data.mapSettings?.provider || '-'}</strong></div>
            <div><span>{t('demo_scenarios.demo_asset')}</span><strong>{demoAsset?.name || demoAsset?.code || '-'}</strong></div>
          </div>
        </div>
      </section>
    </div>
  )
}

function acceptanceSteps(assetId?: string) {
  return [
    { key: 'map', order: '01', href: assetId ? `/map?asset_id=${assetId}` : '/map' },
    { key: 'asset', order: '02', href: assetId ? `/assets/${assetId}` : '/vehicles' },
    { key: 'diagnostics', order: '03', href: '/ingestion-diagnostics' },
    { key: 'formal_ingestion', order: '04', href: '/ingestion-diagnostics?keyword=13800001002' },
    { key: 'unknown_devices', order: '05', href: '/unknown-devices?status=new' },
    { key: 'alerts', order: '06', href: '/alerts' },
    { key: 'commands', order: '07', href: '/commands' },
    { key: 'reports', order: '08', href: '/reports' },
    { key: 'settings', order: '09', href: '/system-settings' },
  ]
}
