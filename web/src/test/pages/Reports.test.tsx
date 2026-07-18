import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getOperationsReportSummary: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Reports from '../../pages/Reports'
import { getOperationsReportSummary, getOrganizationScope } from '../../api/client'

const reportSummary = {
  generated_at: '2026-07-18T08:30:00Z',
  from: '2026-07-18T00:00:00Z',
  to: '2026-07-18T08:30:00Z',
  assets: { visible: true, total: 8, online: 5, offline: 2, alerting: 1 },
  open_alerts: 4,
  new_alerts: 3,
  closed_alerts: 2,
  reporting_assets: 6,
  alert_types: [{ type: 'overspeed', count: 2 }, { type: 'sos', count: 1 }],
  top_alert_assets: [{ asset_id: 'asset-1', asset_name: '沪A1002', asset_code: 'A1002', count: 3 }],
  recent_asset_reports: [{ asset_id: 'asset-2', asset_name: '沪A1001', asset_code: 'A1001', last_telemetry_at: '2026-07-18T08:20:00Z' }],
}

describe('Reports', () => {
  beforeEach(() => {
    localStorage.clear()
    localStorage.setItem('openfms.organization_tree_dock', 'left')
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'fleet-1'],
      organizations: [
        { id: 'org-root', parent_id: null, code: 'ROOT', name: 'Root Org', type: 'company', path: '/root', status: 'active' },
        { id: 'fleet-1', parent_id: 'org-root', code: 'FLT-A', name: 'Fleet A', type: 'fleet', path: '/root/fleet-a', status: 'active' },
      ],
    })
    vi.mocked(getOperationsReportSummary).mockResolvedValue(reportSummary)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders operations report metrics and asset drilldowns', async () => {
    renderWithProviders(<Reports />)

    expect(await screen.findByText('report.title')).toBeInTheDocument()
    expect(await screen.findByText('report.assets_total')).toBeInTheDocument()
    expect(screen.getByText('8')).toBeInTheDocument()
    expect(screen.getByText('report.reporting_assets')).toBeInTheDocument()
    expect(screen.getByText('alert.types.overspeed')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /沪A1002/ })).toHaveAttribute('href', '/alerts?asset_id=asset-1')
    expect(screen.getByRole('link', { name: /沪A1001/ })).toHaveAttribute('href', '/map?asset_id=asset-2')
    await waitFor(() => expect(getOperationsReportSummary).toHaveBeenCalledWith(expect.objectContaining({
      asset_type: 'vehicle',
    })))
  })

  it('reloads report when time range or organization filter changes', async () => {
    renderWithProviders(<Reports />)

    await screen.findByText('report.assets_total')
    fireEvent.change(screen.getByLabelText('report.time_range'), { target: { value: 'last_7d' } })

    await waitFor(() => expect(getOperationsReportSummary).toHaveBeenCalledTimes(2))
    fireEvent.click(screen.getByText('Fleet A'))

    await waitFor(() => expect(getOperationsReportSummary).toHaveBeenLastCalledWith(expect.objectContaining({
      organization_id: 'fleet-1',
    })))
  })
})
