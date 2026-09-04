import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../hooks/useOrganizationScope', () => ({
  useOrganizationScope: vi.fn(),
}))

vi.mock('../../api/client', () => ({
  getDashboardOverview: vi.fn(),
  getAssetsPage: vi.fn(),
  getIngestionDiagnosticsPage: vi.fn(),
  getAlertsPage: vi.fn(),
  getCommandsPage: vi.fn(),
  getMapSettings: vi.fn(),
  getUnknownDevicesPage: vi.fn(),
  getAssetMarkerRules: vi.fn(),
}))

import DemoScenarios from '../../pages/DemoScenarios'
import { useOrganizationScope } from '../../hooks/useOrganizationScope'
import {
  getAlertsPage,
  getAssetMarkerRules,
  getAssetsPage,
  getCommandsPage,
  getDashboardOverview,
  getIngestionDiagnosticsPage,
  getMapSettings,
  getUnknownDevicesPage,
} from '../../api/client'

describe('DemoScenarios', () => {
  beforeEach(() => {
    vi.mocked(useOrganizationScope).mockReturnValue({
      activeScope: { kind: 'tenant' },
      setActiveScope: vi.fn(),
      scope: {
        tenant_id: 'tenant-1',
        has_tenant_scope: true,
        direct_scopes: [],
        root_organization_ids: [],
        organization_ids: [],
        organizations: [],
      },
      loading: false,
      error: null,
      hasBusinessScope: true,
      availableOrganizations: [],
      activeOrganizationIds: [],
      activeOrganizationSet: new Set(),
      canAccessOrganization: vi.fn(() => true),
    } as any)
    vi.mocked(getDashboardOverview).mockResolvedValue({
      scope: { tenant_id: 'tenant-1', scope_kind: 'tenant' },
      sections: {
        assets: { visible: true, total: 2, online: 1, offline: 1, alerting: 1 },
        devices: { visible: true, total: 2, online: 1, offline: 1, stale: 0 },
        alerts: { visible: true, open: 1, active: 1, acknowledged: 0, closed_today: 0, recent: [] },
        unknown_devices: { visible: true, open: 0, recent: [] },
        notifications: { visible: true, unread: 0, recent: [] },
      },
      quick_links: [],
      generated_at: '2026-07-21T08:00:00Z',
    } as any)
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [{ id: 'asset-1', code: '沪A1002', name: '沪A1002', last_telemetry_at: '2026-07-21T08:00:00Z' }],
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    } as any)
    vi.mocked(getIngestionDiagnosticsPage).mockResolvedValue({
      items: [{ kind: 'device', device_id: 'device-1', protocol_identity: '13800001002', diagnostic_status: 'connected' }],
      pagination: { page: 1, page_size: 8, total: 1, total_pages: 1 },
    } as any)
    vi.mocked(getAlertsPage).mockResolvedValue({
      items: [{ id: 'alert-1', status: 'active', severity: 'critical', type: 'overspeed' }],
      pagination: { page: 1, page_size: 8, total: 1, total_pages: 1 },
    } as any)
    vi.mocked(getCommandsPage).mockResolvedValue({
      items: [{ id: 'cmd-1', asset_id: 'asset-1', device_id: 'device-1', command_type: 'start_live_video', status: 'succeeded', created_at: '2026-07-21T08:00:00Z' }],
      pagination: { page: 1, page_size: 8, total: 1, total_pages: 1 },
    } as any)
    vi.mocked(getUnknownDevicesPage).mockResolvedValue({
      items: [{ id: 'unknown-1', protocol: 'jtt808', identity_type: 'terminal_phone_number', raw_value: '13999990001', status: 'new', first_seen_at: '2026-07-21T08:00:00Z', last_seen_at: '2026-07-21T08:00:00Z' }],
      pagination: { page: 1, page_size: 8, total: 1, total_pages: 1 },
    } as any)
    vi.mocked(getMapSettings).mockResolvedValue({ provider: 'osm' } as any)
    vi.mocked(getAssetMarkerRules).mockResolvedValue([{ id: 'rule-1', enabled: true, state_key: 'alert_active' }] as any)
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders demo readiness cards and links', async () => {
    renderWithProviders(<DemoScenarios />)

    expect(await screen.findByText('demo_scenarios.title')).toBeInTheDocument()
    expect(screen.getByText('demo_scenarios.cards.map.title')).toBeInTheDocument()
    expect(screen.getByText('demo_scenarios.cards.formal_ingestion.title')).toBeInTheDocument()
    expect(screen.getByText('demo_scenarios.cards.unknown_devices.title')).toBeInTheDocument()
    expect(screen.getByText('demo_scenarios.cards.commands.title')).toBeInTheDocument()
    expect(screen.getByText('demo_scenarios.acceptance_path')).toBeInTheDocument()
    await waitFor(() => expect(getDashboardOverview).toHaveBeenCalled())
    expect(getAssetsPage).toHaveBeenCalledWith(expect.objectContaining({ sort: 'last_seen_at:desc' }))
    expect(getUnknownDevicesPage).toHaveBeenCalledWith(expect.objectContaining({ status: 'new', sort: 'last_seen_at:desc' }))
    expect(screen.getByRole('link', { name: /demo_scenarios.cards.formal_ingestion.title/i })).toHaveAttribute('href', '/ingestion-diagnostics?keyword=13800001002')
  })

  it('does not call readiness APIs without business scope', async () => {
    vi.mocked(useOrganizationScope).mockReturnValue({
      activeScope: { kind: 'none' },
      setActiveScope: vi.fn(),
      scope: null,
      loading: false,
      error: null,
      hasBusinessScope: false,
      availableOrganizations: [],
      activeOrganizationIds: [],
      activeOrganizationSet: new Set(),
      canAccessOrganization: vi.fn(() => false),
    } as any)

    renderWithProviders(<DemoScenarios />)

    expect(await screen.findByText('dashboard.no_scope')).toBeInTheDocument()
    expect(getDashboardOverview).not.toHaveBeenCalled()
    expect(getUnknownDevicesPage).not.toHaveBeenCalled()
  })
})
