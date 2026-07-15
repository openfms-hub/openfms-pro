import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getDashboardOverview: vi.fn(),
  getOrganizationScope: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Dashboard from '../../pages/Dashboard'
import { getDashboardOverview, getOrganizationScope } from '../../api/client'
import type { DashboardOverview } from '../../types'

const overview: DashboardOverview = {
  scope: {
    tenant_id: 'tenant-1',
    scope_kind: 'tenant',
  },
  sections: {
    assets: { visible: true, total: 12, online: 8, offline: 4, alerting: 2 },
    devices: { visible: true, total: 14, online: 9, offline: 5, stale: 3 },
    alerts: {
      visible: true,
      open: 3,
      active: 2,
      acknowledged: 1,
      closed_today: 4,
      recent: [{
        id: 'alert-1',
        title: 'Overspeed',
        type: 'overspeed',
        severity: 'warning',
        status: 'active',
        asset_name: '沪A1002',
        last_seen_at: '2026-07-15T08:00:00Z',
      }],
    },
    unknown_devices: {
      visible: true,
      open: 1,
      recent: [{
        id: 'unknown-1',
        protocol: 'jtt808',
        identity_type: 'terminal_id',
        normalized_value: '013800009999',
        status: 'new',
        last_seen_at: '2026-07-15T08:00:00Z',
      }],
    },
    notifications: {
      visible: true,
      unread: 2,
      recent: [{
        id: 'notification-1',
        alert_id: 'alert-1',
        channel: 'web',
        status: 'delivered',
        title: 'Overspeed notification',
        created_at: '2026-07-15T08:01:00Z',
      }],
    },
  },
  quick_links: [
    { key: 'assets', label_key: 'nav.assets', path: '/vehicles', permission: 'vehicle:read' },
    { key: 'map', label_key: 'nav.map', path: '/map', permission: 'alert:read' },
  ],
  generated_at: '2026-07-15T08:02:00Z',
}

describe('Dashboard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    localStorage.setItem('access_token', 'token')
    localStorage.setItem('user', JSON.stringify({
      id: 'account-1',
      username: 'admin',
      roles: ['admin'],
      permissions: ['vehicle:read', 'device:read', 'alert:read', 'unknown_device:read'],
    }))
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [{ scope_type: 'tenant' }],
      root_organization_ids: ['org-1'],
      organization_ids: ['org-1'],
      organizations: [{ id: 'org-1', parent_id: null, code: 'ORG', name: 'Shanghai Fleet', type: 'fleet', path: '/org-1/', status: 'active' }],
    })
    vi.mocked(getDashboardOverview).mockResolvedValue(overview)
  })

  it('renders visible dashboard sections and recent lists', async () => {
    renderWithProviders(<Dashboard />)

    expect(await screen.findByText('dashboard.title')).toBeInTheDocument()
    expect(screen.getByText('dashboard.assets')).toBeInTheDocument()
    expect(screen.getByText('dashboard.devices')).toBeInTheDocument()
    expect(screen.getByText('dashboard.alerts')).toBeInTheDocument()
    expect(screen.getAllByText('Overspeed').length).toBeGreaterThan(0)
    expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0)
    expect(screen.getAllByText('Overspeed notification').length).toBeGreaterThan(0)
    expect(screen.getByRole('link', { name: /dashboard.alerts/ })).toHaveAttribute('href', '/alerts?status=active')
    expect(screen.getByText('dashboard.work_items')).toBeInTheDocument()
  })

  it('loads overview for the active organization scope', async () => {
    localStorage.setItem('openfms.active_organization_scope', JSON.stringify({ kind: 'organization', organization_id: 'org-1' }))

    renderWithProviders(<Dashboard />)

    await waitFor(() => expect(getDashboardOverview).toHaveBeenCalledWith({
      organization_id: 'org-1',
      recent_limit: 5,
    }))
  })

  it('shows no-scope state without calling overview', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })

    renderWithProviders(<Dashboard />)

    expect(await screen.findByText('dashboard.no_scope')).toBeInTheDocument()
    expect(getDashboardOverview).not.toHaveBeenCalled()
  })

  it('hides sections marked invisible by the API', async () => {
    vi.mocked(getDashboardOverview).mockResolvedValue({
      ...overview,
      sections: {
        ...overview.sections,
        devices: { visible: false, total: 0, online: 0, offline: 0, stale: 0 },
      },
    })

    renderWithProviders(<Dashboard />)

    expect(await screen.findByText('dashboard.title')).toBeInTheDocument()
    expect(screen.queryByText('dashboard.devices')).not.toBeInTheDocument()
  })
})
