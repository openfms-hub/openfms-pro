import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAlertsPage: vi.fn(),
  getAlertDetail: vi.fn(),
  getAlertEvents: vi.fn(),
  getMediaPreviewBlob: vi.fn(),
  acknowledgeAlert: vi.fn(),
  commentAlert: vi.fn(),
  closeAlert: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Alerts from '../../pages/Alerts'
import {
  acknowledgeAlert,
  closeAlert,
  commentAlert,
  getAlertDetail,
  getAlertEvents,
  getAlertsPage,
  getOrganizationScope,
} from '../../api/client'

const alertRows = [
  {
    id: '1',
    type: 'overspeed',
    severity: 'warning',
    status: 'active',
    title: 'Overspeed',
    detail: 'Speed 150km/h',
    acknowledged: false,
    ts: '2026-01-01T00:00:00Z',
    triggered_at: '2026-01-01T00:00:00Z',
    last_seen_at: '2026-01-01T00:01:00Z',
    created_at: '2026-01-01T00:00:00Z',
    asset_name: '沪A1002',
    device_name: 'MDVR-1002',
  },
]

const alertDetail = {
  alert: alertRows[0],
  asset: { id: 'asset-1', code: 'A1002', name: '沪A1002', asset_type: 'vehicle', org_name: 'Shanghai Fleet' },
  device: { id: 'device-1', name: 'MDVR-1002', device_type: 'mdvr', protocol: 'jt808' },
  rule: { id: 'rule-1', name: 'Overspeed Rule', type: 'overspeed', severity: 'warning' },
  event: { id: 'event-source-1', event_type: 'overspeed', ts: '2026-01-01T00:00:00Z' },
  asset_runtime: {
    freshness_status: 'fresh',
    freshness_reason: 'telemetry_recent',
    latest_telemetry_at: '2026-01-01T00:01:00Z',
    source_device_id: 'device-asset',
    source_device_name: 'Asset GPS',
  },
  device_runtime: {
    freshness_status: 'stale',
    freshness_reason: 'position_missing',
    latest_telemetry_at: '2026-01-01T00:02:00Z',
    source_device_id: 'device-runtime',
    source_device_name: 'Device GPS',
  },
  media_hints: [{ media_type: 'event_video', channel_no: '1', status: 'placeholder' }],
  media_evidence: [{
    id: 'media-1',
    media_type: 'clip',
    channel: { id: 'channel-1', channel_no: 'CH1', name: 'Front Camera', channel_type: 'front_camera', status: 'active' },
    started_at: '2026-01-01T00:00:00Z',
    ended_at: '2026-01-01T00:00:30Z',
    duration_seconds: 30,
    preview: { status: 'available', kind: 'image', url: '/api/media/media-1/preview' },
    metadata: { codec: 'h264', resolution: '1080p' },
  }],
}

const organizationRows = [
  { id: 'org-1', code: 'sh', name: 'Shanghai Fleet', type: 'fleet', path: '/sh', status: 'active' },
  { id: 'org-2', parent_id: 'org-1', code: 'pd', name: 'Pudong Team', type: 'team', path: '/sh/pd', status: 'active' },
]

describe('Alerts', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: ['org-1'],
      organization_ids: ['org-1', 'org-2'],
      organizations: organizationRows,
    })
    vi.mocked(getAlertsPage).mockResolvedValue({
      items: alertRows,
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
    vi.mocked(getAlertDetail).mockResolvedValue(alertDetail)
    vi.mocked(getAlertEvents).mockResolvedValue([
      { id: 'event-1', alert_id: '1', event_type: 'triggered', occurred_at: '2026-01-01T00:00:00Z', payload: {} },
      { id: 'event-2', alert_id: '1', event_type: 'acknowledged', occurred_at: '2026-01-01T00:03:00Z', payload: { comment: 'reviewed' }, actor_display_name: 'Admin' },
      { id: 'event-3', alert_id: '1', event_type: 'commented', occurred_at: '2026-01-01T00:02:00Z', payload: { comment: 'checking track' }, actor_display_name: 'Dispatcher' },
    ])
    vi.mocked(acknowledgeAlert).mockResolvedValue(alertDetail)
    vi.mocked(commentAlert).mockResolvedValue({ id: 'event-2', alert_id: '1', event_type: 'commented', occurred_at: '2026-01-01T00:01:00Z', payload: {} })
    vi.mocked(closeAlert).mockResolvedValue({ ...alertDetail, alert: { ...alertRows[0], status: 'closed' } })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders alert resource workspace filters and pagination', async () => {
    renderWithProviders(<Alerts />)

    expect(await screen.findByText('alert.workspace_title')).toBeInTheDocument()
    expect(screen.getByLabelText('common.search')).toBeInTheDocument()
    expect(screen.queryByLabelText('scope.organization_filter')).not.toBeInTheDocument()
    expect(screen.getByLabelText('alert.status_filter')).toBeInTheDocument()
    expect(screen.getByLabelText('alert.severity_filter')).toBeInTheDocument()
    expect(screen.getByLabelText('alert.type_filter')).toBeInTheDocument()
    expect(await screen.findByText('Overspeed')).toBeInTheDocument()
    expect(screen.getByRole('navigation', { name: 'Resource pagination' })).toBeInTheDocument()
  })

  it('resets page when status filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Alerts />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getAlertsPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))
    await user.selectOptions(screen.getByLabelText('alert.status_filter'), 'active')

    await waitFor(() => expect(getAlertsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 1,
      status: 'active',
    })))
  })

  it('does not render organization filter in the filter bar', async () => {
    renderWithProviders(<Alerts />)

    await screen.findByText('Overspeed')
    expect(screen.queryByLabelText('scope.organization_filter')).not.toBeInTheDocument()
  })

  it('filters alerts from the docked organization tree panel', async () => {
    const user = userEvent.setup()
    localStorage.setItem('openfms.organization_tree_dock', 'right')

    renderWithProviders(<Alerts />)

    const panel = await screen.findByLabelText('scope.dock_panel')
    expect(panel).toHaveClass('dock-right')
    await user.click(await within(panel).findByText('Pudong Team'))

    await waitFor(() => expect(getAlertsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 1,
      organization_id: 'org-2',
    })))
  })

  it('does not load alert rows when account has no business scope', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })

    renderWithProviders(<Alerts />)

    expect(await screen.findByText('scope.no_scope')).toBeInTheDocument()
    expect(getAlertsPage).not.toHaveBeenCalled()
  })

  it('opens alert detail drawer from row action', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Alerts />)

    await user.click(await screen.findByRole('button', { name: 'alert.detail' }))

    expect(await screen.findByText('alert.drawer_title')).toBeInTheDocument()
    expect(getAlertDetail).toHaveBeenCalledWith('1')
    expect(getAlertEvents).toHaveBeenCalledWith('1')
    expect(screen.getByText('alert.disposition_workbench')).toBeInTheDocument()
    expect(screen.getByLabelText('alert.disposition_summary')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'alert.view_audit_logs' })).toHaveAttribute('href', '/audit-logs?resource_type=alert&resource_id=1')
    expect(screen.getByText('alert.recommend_acknowledge')).toBeInTheDocument()
    expect(screen.getByText('alert.recommend_runtime_check')).toBeInTheDocument()
    expect(screen.getByText('alert.recommend_review_media')).toBeInTheDocument()
    expect(screen.getByText('alert.recommend_review_track')).toBeInTheDocument()
    expect(screen.getByText('alert.timeline')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'alert.view_asset' })).toHaveAttribute('href', '/assets/asset-1')
    expect(screen.getByRole('link', { name: 'alert.view_device' })).toHaveAttribute('href', '/devices/device-1')
    expect(screen.getByRole('link', { name: 'alert.view_track' })).toHaveAttribute(
      'href',
      '/tracks?asset_id=asset-1&alert_id=1&alert_time=2026-01-01T00%3A00%3A00Z&alert_type=overspeed',
    )
    expect(screen.getByRole('link', { name: 'alert.view_map' })).toHaveAttribute('href', '/map?asset_id=asset-1')
    expect(screen.getByText('CH1 · Front Camera')).toBeInTheDocument()
  })

  it('shows alert timeline newest first by default and can switch to earliest first', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Alerts />)

    await user.click(await screen.findByRole('button', { name: 'alert.detail' }))

    const timeline = await screen.findByText('alert.timeline')
    const timelineSection = timeline.closest('section')
    expect(timelineSection).not.toBeNull()

    const items = within(timelineSection as HTMLElement).getAllByText(/triggered|acknowledged|commented/)
    expect(items.map(item => item.textContent)).toEqual(['acknowledged', 'commented', 'triggered'])

    expect(screen.getByRole('group', { name: 'alert.timeline_order' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'alert.timeline_latest_first' })).toHaveClass('active')

    await user.click(screen.getByRole('button', { name: 'alert.timeline_earliest_first' }))

    const ascendingItems = within(timelineSection as HTMLElement).getAllByText(/triggered|acknowledged|commented/)
    expect(ascendingItems.map(item => item.textContent)).toEqual(['triggered', 'commented', 'acknowledged'])
    expect(screen.getByRole('button', { name: 'alert.timeline_earliest_first' })).toHaveClass('active')
  })

  it('shows runtime context in the alert detail drawer', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Alerts />)

    await user.click(await screen.findByRole('button', { name: 'alert.detail' }))

    expect(await screen.findByText('fresh / telemetry_recent')).toBeInTheDocument()
    expect(screen.getByText('stale / position_missing')).toBeInTheDocument()
    expect(screen.getByText('Asset GPS')).toBeInTheDocument()
    expect(screen.getByText('Device GPS')).toBeInTheDocument()
  })

  it('opens alert detail from alert_id query', async () => {
    renderWithProviders(<Alerts />, { initialEntries: ['/?alert_id=1'] })

    expect(await screen.findByText('alert.drawer_title')).toBeInTheDocument()
    expect(getAlertDetail).toHaveBeenCalledWith('1')
  })

  it('can comment acknowledge and close from drawer', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Alerts />)

    await user.click(await screen.findByRole('button', { name: 'alert.detail' }))
    await user.type(await screen.findByLabelText('alert.comment'), 'checked')
    await user.click(screen.getByRole('button', { name: 'alert.add_comment' }))
    expect(commentAlert).toHaveBeenCalledWith('1', { comment: 'checked' })

    await user.type(await screen.findByLabelText('alert.comment'), 'ack note')
    await user.click(screen.getByRole('button', { name: 'alert.acknowledge' }))
    expect(acknowledgeAlert).toHaveBeenCalledWith('1', { comment: 'ack note' })

    await user.type(await screen.findByLabelText('alert.comment'), 'close note')
    await user.click(screen.getByRole('button', { name: 'alert.close' }))
    expect(closeAlert).toHaveBeenCalledWith('1', { comment: 'close note' })
  })

  it('can run acknowledge from the disposition recommendation', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Alerts />)

    await user.click(await screen.findByRole('button', { name: 'alert.detail' }))
    await user.click((await screen.findAllByRole('button', { name: 'alert.handle_now' }))[0])

    expect(acknowledgeAlert).toHaveBeenCalledWith('1', {})
  })
})
