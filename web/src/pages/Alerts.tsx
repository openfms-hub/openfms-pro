import { useCallback, useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router-dom'
import {
  acknowledgeAlert,
  closeAlert,
  commentAlert,
  getAlertDetail,
  getAlertEvents,
  getAlertsPage,
} from '../api/client'
import {
  buildResourceSearchParams,
  parseResourceQuery,
  resetResourcePage,
  RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceDrawer,
  ResourceEmptyState,
  ResourceErrorState,
  ResourceLoadingState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  ResourceWorkspaceDockLayout,
  useResourceFilterDraft,
  type ResourceColumn,
} from '../components/resource'
import { NoScopeState } from '../components/ScopeState'
import AlertMediaEvidence from '../components/alert/AlertMediaEvidence'
import { DockableOrganizationTreePanel } from '../components/organization'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import type { AlertDetail, AlertListItem, AlertTimelineEvent, Pagination, ResourceListParams, RuntimeSummary } from '../types'

const defaultPageSize = 20
const defaultSort = 'last_seen_at:desc'

const emptyPagination: Pagination = {
  page: 1,
  page_size: defaultPageSize,
  total: 0,
  total_pages: 0,
}

const TYPE_LABELS: Record<string, string> = {
  sos: 'alert.types.sos',
  overspeed: 'alert.types.overspeed',
  power_off: 'alert.types.power_off',
  vibration: 'alert.types.vibration',
  fatigue_driving: 'alert.types.fatigue_driving',
  positioning_fault: 'alert.types.positioning_fault',
  geofence_enter: 'alert.types.geofence_enter',
  geofence_exit: 'alert.types.geofence_exit',
  offline: 'alert.types.offline',
  adas_warning: 'alert.types.adas_warning',
  dms_warning: 'alert.types.dms_warning',
}

const SEVERITY_CLASS: Record<string, string> = {
  info: 'badge-info',
  warning: 'badge-warning',
  critical: 'badge-critical',
}

type AlertDispositionRecommendation = {
  key: string
  labelKey: string
  action?: 'comment' | 'acknowledge' | 'close'
  href?: string
}

function formatDate(value?: string | null) {
  if (!value) return '-'
  return new Date(value).toLocaleString()
}

function alertTime(alert: AlertListItem) {
  return alert.triggered_at || alert.ts || alert.created_at
}

function buildAlertTrackHref(alert: AlertListItem, assetID?: string | null) {
  if (!assetID) return ''
  const params = new URLSearchParams({
    asset_id: assetID,
    alert_id: alert.id,
    alert_time: alertTime(alert),
    alert_type: alert.type,
  })
  return `/tracks?${params.toString()}`
}

function timelineComment(event: AlertTimelineEvent) {
  const value = event.payload?.comment
  return typeof value === 'string' ? value : ''
}

function timelineTime(event: AlertTimelineEvent) {
  const time = new Date(event.occurred_at).getTime()
  return Number.isFinite(time) ? time : 0
}

function runtimeStatusLabel(runtime?: RuntimeSummary | null) {
  if (!runtime) return '-'
  return `${runtime.freshness_status || '-'} / ${runtime.freshness_reason || '-'}`
}

function runtimeSourceDevice(runtime?: RuntimeSummary | null) {
  if (!runtime) return '-'
  return runtime.source_device_name || runtime.source_device_id || '-'
}

function alertMetadataValue(metadata: Record<string, any> | undefined, key: string) {
  const value = metadata?.[key]
  if (value === undefined || value === null || value === '') return '-'
  if (typeof value === 'number') return Number.isFinite(value) ? value.toString() : '-'
  if (typeof value === 'string') return value
  if (key === 'position' && typeof value === 'object') {
    const lat = Number(value.lat)
    const lng = Number(value.lng)
    if (Number.isFinite(lat) && Number.isFinite(lng)) return `${lat.toFixed(6)}, ${lng.toFixed(6)}`
  }
  return JSON.stringify(value)
}

function isRuntimeFresh(runtime?: RuntimeSummary | null) {
  return !runtime || runtime.freshness_status === 'fresh'
}

function mediaEvidenceStatus(detail?: AlertDetail | null) {
  if (!detail) return 'missing'
  if (detail.media_evidence?.length) return 'available'
  if (detail.media_hints?.length) return 'hinted'
  return 'missing'
}

function buildDispositionRecommendations(detail: AlertDetail | null, selectedAlert: AlertListItem | null): AlertDispositionRecommendation[] {
  if (!selectedAlert) return []
  const items: AlertDispositionRecommendation[] = []
  const status = selectedAlert.status || 'active'

  if (status === 'active') {
    items.push({ key: 'acknowledge', labelKey: 'alert.recommend_acknowledge', action: 'acknowledge' })
  }
  if (status === 'acknowledged') {
    items.push({ key: 'close', labelKey: 'alert.recommend_close', action: 'close' })
  }
  if (selectedAlert.severity === 'critical') {
    items.push({ key: 'critical', labelKey: 'alert.recommend_critical_review' })
  }
  if (!detail?.asset && !selectedAlert.asset_id) {
    items.push({ key: 'asset_context', labelKey: 'alert.recommend_missing_asset_context' })
  }
  if (!detail?.device && !selectedAlert.device_id) {
    items.push({ key: 'device_context', labelKey: 'alert.recommend_missing_device_context' })
  }
  if (!isRuntimeFresh(detail?.asset_runtime) || !isRuntimeFresh(detail?.device_runtime)) {
    items.push({ key: 'runtime', labelKey: 'alert.recommend_runtime_check' })
  }
  if (mediaEvidenceStatus(detail) === 'available') {
    items.push({ key: 'media', labelKey: 'alert.recommend_review_media' })
  }
  const trackHref = buildAlertTrackHref(selectedAlert, detail?.asset?.id || selectedAlert.asset_id)
  if (trackHref) {
    items.push({ key: 'track', labelKey: 'alert.recommend_review_track', href: trackHref })
  }

  return items
}

function AlertDispositionWorkbench({
  detail,
  selectedAlert,
  timeline,
  onAcknowledge,
  onComment,
  onClose,
  t,
}: {
  detail: AlertDetail | null
  selectedAlert: AlertListItem
  timeline: AlertTimelineEvent[]
  onAcknowledge: () => void
  onComment: () => void
  onClose: () => void
  t: (key: string) => string
}) {
  const recommendations = buildDispositionRecommendations(detail, selectedAlert)
  const mediaStatus = mediaEvidenceStatus(detail)
  const assetRuntime = detail?.asset_runtime?.freshness_status || '-'
  const deviceRuntime = detail?.device_runtime?.freshness_status || '-'

  const runAction = (action?: AlertDispositionRecommendation['action']) => {
    if (action === 'acknowledge') onAcknowledge()
    if (action === 'comment') onComment()
    if (action === 'close') onClose()
  }

  return (
    <section className="alert-detail-section">
      <div className="section-header-inline">
        <h4>{t('alert.disposition_workbench')}</h4>
        <Link className="btn-secondary" to={`/audit-logs?resource_type=alert&resource_id=${selectedAlert.id}`}>{t('alert.view_audit_logs')}</Link>
      </div>
      <div className="operations-summary-grid" aria-label={t('alert.disposition_summary')}>
        <div><span>{t('alert.status')}</span><strong>{selectedAlert.status || '-'}</strong></div>
        <div><span>{t('alert.severity')}</span><strong>{t(`alert.severities.${selectedAlert.severity}`)}</strong></div>
        <div><span>{t('alert.asset_runtime')}</span><strong>{assetRuntime}</strong></div>
        <div><span>{t('alert.device_runtime')}</span><strong>{deviceRuntime}</strong></div>
        <div><span>{t('alert.media_status')}</span><strong>{t(`alert.media_statuses.${mediaStatus}`)}</strong></div>
        <div><span>{t('alert.timeline_count')}</span><strong>{timeline.length}</strong></div>
      </div>
      <div className="operations-checklist">
        {recommendations.length ? recommendations.map(item => (
          <div className="operations-checklist-item" key={item.key}>
            <span className="badge badge-warning">{t('alert.needs_action')}</span>
            <strong>{t(item.labelKey)}</strong>
            {item.action ? <button className="btn-secondary" type="button" onClick={() => runAction(item.action)}>{t('alert.handle_now')}</button> : null}
            {item.href ? <Link className="text-link" to={item.href}>{t('alert.view_related')}</Link> : null}
          </div>
        )) : (
          <div className="operations-checklist-item operations-checklist-ready">
            <span className="badge badge-online">{t('alert.ready')}</span>
            <strong>{t('alert.recommend_ready')}</strong>
          </div>
        )}
      </div>
    </section>
  )
}

export default function Alerts() {
  const { t } = useTranslation()
  const { scope, activeScope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const { dockPosition } = useOrganizationTreeDockPreference()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(
    () => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }),
    [searchParams],
  )
  const [alerts, setAlerts] = useState<AlertListItem[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [drawerAlertID, setDrawerAlertID] = useState<string | null>(null)
  const [detail, setDetail] = useState<AlertDetail | null>(null)
  const [timeline, setTimeline] = useState<AlertTimelineEvent[]>([])
  const [timelineOrder, setTimelineOrder] = useState<'desc' | 'asc'>('desc')
  const [detailLoading, setDetailLoading] = useState(false)
  const [comment, setComment] = useState('')
  const [actionError, setActionError] = useState('')

  const stringParam = (key: string) => {
    const value = query[key]
    return typeof value === 'string' && value !== '' ? value : undefined
  }

  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const visibleOrganizations = useMemo(
    () => organizationsWithinActiveScope(scope, activeScope),
    [scope, activeScope],
  )
  const pageOrganizationScope = useMemo(
    () => resolvePageOrganizationScope(activeScope, visibleOrganizations, stringParam('organization_id')),
    [activeScope, visibleOrganizations, query],
  )
  const sortedTimeline = useMemo(
    () => [...timeline].sort((a, b) => timelineOrder === 'desc' ? timelineTime(b) - timelineTime(a) : timelineTime(a) - timelineTime(b)),
    [timeline, timelineOrder],
  )

  const updateQuery = useCallback((nextQuery: ResourceListParams) => {
    setSearchParams(buildResourceSearchParams(nextQuery))
  }, [setSearchParams])
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword'])
  const submitFilters = () => updateQuery(applyDraft(query))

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
    if (pageOrganizationScope.outOfScope) {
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
        asset_id: stringParam('asset_id'),
        organization_id: pageOrganizationScope.organizationId,
        sort: stringParam('sort') || defaultSort,
      })
      setAlerts(page.items)
      setPagination(page.pagination)
    } catch {
      setAlerts([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
    }
    setLoading(false)
  }, [currentPage, currentPageSize, hasBusinessScope, pageOrganizationScope, query])

  const loadDetail = useCallback(async (id: string) => {
    setDetailLoading(true)
    setActionError('')
    try {
      const [nextDetail, nextEvents] = await Promise.all([
        getAlertDetail(id),
        getAlertEvents(id),
      ])
      setDetail(nextDetail)
      setTimeline(nextEvents)
    } catch {
      setDetail(null)
      setTimeline([])
    }
    setDetailLoading(false)
  }, [])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, load])

  useEffect(() => {
    const alertID = stringParam('alert_id')
    if (alertID && alertID !== drawerAlertID) {
      setDrawerAlertID(alertID)
      loadDetail(alertID)
    }
  }, [query, drawerAlertID, loadDetail])

  const resetFilters = () => {
    updateQuery(resetResourcePage({
      page_size: currentPageSize,
      sort: stringParam('sort') || defaultSort,
    }))
  }

  const openDrawer = (id: string) => {
    setDrawerAlertID(id)
    updateQuery({ ...query, alert_id: id })
    loadDetail(id)
  }

  const closeDrawer = () => {
    const nextQuery = { ...query }
    delete nextQuery.alert_id
    setDrawerAlertID(null)
    setDetail(null)
    setTimeline([])
    setTimelineOrder('desc')
    setComment('')
    setActionError('')
    updateQuery(nextQuery)
  }

  const refreshAfterAction = async (id: string) => {
    await Promise.all([load(), loadDetail(id)])
  }

  const handleAcknowledge = async () => {
    if (!drawerAlertID) return
    const text = comment.trim()
    await acknowledgeAlert(drawerAlertID, { comment: text || undefined })
    setComment('')
    await refreshAfterAction(drawerAlertID)
  }

  const handleComment = async () => {
    if (!drawerAlertID) return
    const text = comment.trim()
    if (!text) {
      setActionError(t('alert.comment_required'))
      return
    }
    await commentAlert(drawerAlertID, { comment: text })
    setComment('')
    await loadDetail(drawerAlertID)
  }

  const handleClose = async () => {
    if (!drawerAlertID) return
    const text = comment.trim()
    await closeAlert(drawerAlertID, { comment: text || undefined })
    setComment('')
    await refreshAfterAction(drawerAlertID)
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
        <button className="btn-secondary" type="button" onClick={() => openDrawer(alert.id)}>{t('alert.detail')}</button>
      ),
    },
  ], [t, query])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={draftValue('keyword')}
          onChange={event => setDraftValue('keyword', event.target.value)}
          placeholder={t('alert.title_text')}
        />
      </label>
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
          <option value="sos">{t('alert.types.sos')}</option>
          <option value="overspeed">{t('alert.types.overspeed')}</option>
          <option value="power_off">{t('alert.types.power_off')}</option>
          <option value="vibration">{t('alert.types.vibration')}</option>
          <option value="geofence_enter">{t('alert.types.geofence_enter')}</option>
          <option value="geofence_exit">{t('alert.types.geofence_exit')}</option>
          <option value="offline">{t('alert.types.offline')}</option>
          <option value="adas_warning">adas_warning</option>
          <option value="dms_warning">dms_warning</option>
        </select>
      </label>
      <button className="btn-primary" type="submit">{t('common.filter')}</button>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </form>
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
      : pageOrganizationScope.outOfScope
        ? <ResourceErrorState label={t('scope.out_of_scope')} />
        : alerts.length === 0
        ? undefined
        : undefined

  const selectedAlert = detail?.alert || alerts.find(alert => alert.id === drawerAlertID) || null
  const hasRuntimeContext = Boolean(detail?.asset_runtime || detail?.device_runtime)

  const drawer = drawerAlertID ? (
    <ResourceDrawer title={t('alert.drawer_title')} onClose={closeDrawer}>
      {detailLoading && !detail ? <ResourceLoadingState label={t('common.loading')} /> : null}
      {selectedAlert ? (
        <div className="alert-detail-body">
          <AlertDispositionWorkbench
            detail={detail}
            selectedAlert={selectedAlert}
            timeline={timeline}
            onAcknowledge={handleAcknowledge}
            onComment={handleComment}
            onClose={handleClose}
            t={t}
          />

          <section className="alert-detail-section">
            <h4>{t('alert.summary')}</h4>
            <div className="detail-grid">
              <div><span>{t('alert.status')}</span><strong>{selectedAlert.status || '-'}</strong></div>
              <div><span>{t('alert.severity')}</span><strong>{t(`alert.severities.${selectedAlert.severity}`)}</strong></div>
              <div><span>{t('alert.type')}</span><strong>{t(TYPE_LABELS[selectedAlert.type] || selectedAlert.type)}</strong></div>
              <div><span>{t('alert.triggered_at')}</span><strong>{formatDate(alertTime(selectedAlert))}</strong></div>
              <div><span>{t('alert.last_seen')}</span><strong>{formatDate(selectedAlert.last_seen_at)}</strong></div>
            </div>
            <p className="alert-detail-text">{selectedAlert.detail || '-'}</p>
          </section>

          <section className="alert-detail-section">
            <h4>{t('alert.context')}</h4>
            <div className="detail-grid">
              <div><span>{t('alert.asset')}</span><strong>{detail?.asset?.name || detail?.asset?.code || selectedAlert.asset_name || selectedAlert.asset_code || selectedAlert.asset_id || '-'}</strong></div>
              <div><span>{t('alert.device')}</span><strong>{detail?.device?.name || selectedAlert.device_name || selectedAlert.device_id || '-'}</strong></div>
              <div><span>{t('alert.rule')}</span><strong>{detail?.rule?.name || selectedAlert.rule_name || selectedAlert.rule_id || '-'}</strong></div>
            </div>
            <div className="alert-detail-links">
              {detail?.asset?.id ? <Link className="text-link" to={`/assets/${detail.asset.id}`}>{t('alert.view_asset')}</Link> : null}
              {detail?.device?.id ? <Link className="text-link" to={`/devices/${detail.device.id}`}>{t('alert.view_device')}</Link> : null}
              {detail?.asset?.id ? <Link className="text-link" to={buildAlertTrackHref(selectedAlert, detail.asset.id)}>{t('alert.view_track')}</Link> : null}
              {detail?.asset?.id ? <Link className="text-link" to={`/map?asset_id=${detail.asset.id}`}>{t('alert.view_map')}</Link> : null}
              {detail?.rule?.id ? <Link className="text-link" to={`/alert-rules?rule_id=${detail.rule.id}`}>{t('alert.view_rule')}</Link> : null}
            </div>
            {hasRuntimeContext ? (
              <div className="detail-grid">
                {detail?.asset_runtime ? (
                  <>
                    <div><span>{t('alert.asset')} {t('alert.status')}</span><strong>{runtimeStatusLabel(detail.asset_runtime)}</strong></div>
                    <div><span>{t('alert.asset')} {t('track_history.source_device')}</span><strong>{runtimeSourceDevice(detail.asset_runtime)}</strong></div>
                  </>
                ) : null}
                {detail?.device_runtime ? (
                  <>
                    <div><span>{t('alert.device')} {t('alert.status')}</span><strong>{runtimeStatusLabel(detail.device_runtime)}</strong></div>
                    <div><span>{t('alert.device')} {t('track_history.source_device')}</span><strong>{runtimeSourceDevice(detail.device_runtime)}</strong></div>
                  </>
                ) : null}
              </div>
            ) : null}
          </section>

          <section className="alert-detail-section">
            <h4>{t('alert.source_context')}</h4>
            <div className="detail-grid">
              <div><span>{t('alert.source')}</span><strong>{alertMetadataValue(selectedAlert.metadata, 'source')}</strong></div>
              <div><span>{t('alert.protocol')}</span><strong>{alertMetadataValue(selectedAlert.metadata, 'protocol')}</strong></div>
              <div><span>{t('alert.observed_device_id')}</span><strong>{alertMetadataValue(selectedAlert.metadata, 'observed_device_id')}</strong></div>
              <div><span>{t('alert.speed')}</span><strong>{alertMetadataValue(selectedAlert.metadata, 'speed')}</strong></div>
              <div><span>{t('alert.position')}</span><strong>{alertMetadataValue(selectedAlert.metadata, 'position')}</strong></div>
            </div>
          </section>

          <section className="alert-detail-section">
            <AlertMediaEvidence evidence={detail?.media_evidence} hints={detail?.media_hints} />
          </section>

          <section className="alert-detail-section">
            <label className="alert-comment-field">
              <span>{t('alert.comment')}</span>
              <textarea
                aria-label={t('alert.comment')}
                value={comment}
                placeholder={t('alert.comment_placeholder')}
                onChange={event => {
                  setComment(event.target.value)
                  setActionError('')
                }}
              />
            </label>
            {actionError ? <p className="error-text">{actionError}</p> : null}
          </section>

          <section className="alert-detail-section">
            <div className="section-header-inline">
              <h4>{t('alert.timeline')}</h4>
              <div className="segmented-control" role="group" aria-label={t('alert.timeline_order')}>
                <button
                  className={timelineOrder === 'desc' ? 'active' : ''}
                  type="button"
                  onClick={() => setTimelineOrder('desc')}
                >
                  {t('alert.timeline_latest_first')}
                </button>
                <button
                  className={timelineOrder === 'asc' ? 'active' : ''}
                  type="button"
                  onClick={() => setTimelineOrder('asc')}
                >
                  {t('alert.timeline_earliest_first')}
                </button>
              </div>
            </div>
            <div className="alert-timeline">
              {sortedTimeline.length ? sortedTimeline.map(event => (
                <div key={event.id} className="alert-timeline-item">
                  <strong>{event.event_type}</strong>
                  <span>{formatDate(event.occurred_at)}{event.actor_display_name ? ` · ${event.actor_display_name}` : ''}</span>
                  {timelineComment(event) ? <p>{timelineComment(event)}</p> : null}
                </div>
              )) : <p className="empty-block">{t('alert.no_data')}</p>}
            </div>
          </section>

          <div className="alert-disposition-actions">
            <button className="btn-secondary" type="button" onClick={handleComment}>{t('alert.add_comment')}</button>
            <button className="btn-primary" type="button" onClick={handleAcknowledge}>{t('alert.acknowledge')}</button>
            <button className="btn-danger" type="button" onClick={handleClose}>{t('alert.close')}</button>
          </div>
        </div>
      ) : (
        <ResourceEmptyState label={t('alert.no_data')} />
      )}
    </ResourceDrawer>
  ) : null

  const dockPanel = dockPosition !== 'hidden' && visibleOrganizations.length ? (
    <DockableOrganizationTreePanel
      position={dockPosition}
      organizations={visibleOrganizations}
      activeScope={activeScope}
      selectedId={stringParam('organization_id')}
      onSelect={organizationId => updateFilter('organization_id', organizationId)}
      onClear={() => updateFilter('organization_id', '')}
    />
  ) : null

  const workspace = (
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
  )

  return (
    <div className="page">
      <ResourceWorkspaceDockLayout dockPosition={dockPosition} dockPanel={dockPanel}>
        {workspace}
      </ResourceWorkspaceDockLayout>
    </div>
  )
}
