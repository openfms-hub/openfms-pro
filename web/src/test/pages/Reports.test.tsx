import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getAlertsPage: vi.fn(),
  getAssetsPage: vi.fn(),
  getDevicesPage: vi.fn(),
  getDriversPage: vi.fn(),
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
import { getAlertsPage, getAssetsPage, getDevicesPage, getDriversPage, getOperationsReportSummary, getOrganizationScope } from '../../api/client'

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

const assetPage = {
  items: [
    {
      id: 'asset-3',
      code: 'A1003',
      name: '沪A1003',
      plate_no: '沪A1003',
      org_id: 'fleet-1',
      org_name: 'Fleet A',
      status: 'active',
      online_status: 'online',
      motion_status: 'moving',
      last_telemetry_at: '2026-07-18T08:25:00Z',
      bound_device_count: 1,
      open_alert_count: 0,
    },
  ],
  pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
}

const devicePage = {
  items: [
    {
      id: 'device-1',
      name: 'Tracker A1003',
      device_id: 'DEV-A1003',
      model_code: 'demo-jtt808-tracker',
      device_type: 'gps_tracker',
      protocol_hint: 'jtt808',
      status: 'active',
      lifecycle_status: 'installed',
      bound_asset: { id: 'asset-3', name: '沪A1003', code: 'A1003', asset_type: 'vehicle' },
      runtime: { freshness_status: 'fresh', freshness_reason: 'recent', latest_telemetry_at: '2026-07-18T08:25:00Z' },
    },
  ],
  pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
}

const alertPage = {
  items: [
    {
      id: 'alert-1',
      asset_id: 'asset-3',
      asset_name: '沪A1003',
      asset_code: 'A1003',
      device_id: 'device-1',
      device_name: 'Tracker A1003',
      type: 'overspeed',
      severity: 'warning',
      status: 'active',
      title: 'Overspeed',
      detail: 'Speed exceeded threshold',
      acknowledged: false,
      triggered_at: '2026-07-18T08:20:00Z',
      last_seen_at: '2026-07-18T08:25:00Z',
      created_at: '2026-07-18T08:20:00Z',
    },
  ],
  pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
}

const driverPage = {
  items: [
    {
      id: 'driver-1',
      person_id: 'person-1',
      tenant_id: 'tenant-1',
      org_id: 'fleet-1',
      org_name: 'Fleet A',
      name: 'Honsen Wang',
      phone: '13800000000',
      email: 'honsen@example.com',
      employee_no: 'DRV-001',
      person_status: 'active',
      driver_status: 'active',
      license_no: 'LIC-001',
      license_class: 'C1',
      license_expiry: '2027-07-18',
      license_status: 'valid',
      active_assignment_count: 1,
      current_assets: [
        {
          assignment_id: 'asg-1',
          asset_id: 'asset-3',
          asset_code: 'A1003',
          asset_name: '沪A1003',
          assignment_type: 'primary',
          effective_from: '2026-07-18T08:00:00Z',
        },
      ],
      created_at: '2026-07-18T08:00:00Z',
      updated_at: '2026-07-18T08:00:00Z',
    },
  ],
  pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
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
    vi.mocked(getAssetsPage).mockResolvedValue(assetPage)
    vi.mocked(getDevicesPage).mockResolvedValue(devicePage)
    vi.mocked(getAlertsPage).mockResolvedValue(alertPage)
    vi.mocked(getDriversPage).mockResolvedValue(driverPage)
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

  it('renders asset detail report with filters, pagination, and drilldowns', async () => {
    renderWithProviders(<Reports />, { initialEntries: ['/?report=asset_detail'] })

    expect(await screen.findByRole('heading', { name: 'report.asset_detail_report' })).toBeInTheDocument()
    expect(await screen.findByText('沪A1003')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'asset_detail.profile' })).toHaveAttribute('href', '/assets/asset-3')
    expect(screen.getByRole('link', { name: 'asset_detail.view_map' })).toHaveAttribute('href', '/map?asset_id=asset-3')
    expect(screen.getByRole('link', { name: 'asset_detail.view_track' })).toHaveAttribute('href', '/tracks?asset_id=asset-3')
    expect(screen.getByRole('link', { name: 'asset_detail.view_alerts' })).toHaveAttribute('href', '/alerts?asset_id=asset-3')

    fireEvent.change(screen.getByPlaceholderText('report.asset_search_placeholder'), { target: { value: 'A1003' } })
    fireEvent.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      keyword: 'A1003',
      sort: 'last_seen_at:desc',
    })))
  })

  it('passes page organization scope to asset detail report', async () => {
    renderWithProviders(<Reports />, { initialEntries: ['/?report=asset_detail'] })

    await screen.findByText('沪A1003')
    const panel = await screen.findByLabelText('scope.dock_panel')
    fireEvent.click(await within(panel).findByText('Fleet A'))

    await waitFor(() => expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      organization_id: 'fleet-1',
    })))
  })

  it('renders device detail report with filters and drilldowns', async () => {
    renderWithProviders(<Reports />, { initialEntries: ['/?report=device_detail'] })

    expect(await screen.findByRole('heading', { name: 'report.device_detail_report' })).toBeInTheDocument()
    expect(await screen.findByText('Tracker A1003')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'device.detail' })).toHaveAttribute('href', '/devices/device-1')
    expect(screen.getByRole('link', { name: 'device_detail.view_asset' })).toHaveAttribute('href', '/assets/asset-3')
    expect(screen.getByRole('link', { name: 'device_detail.view_map' })).toHaveAttribute('href', '/map?asset_id=asset-3')

    fireEvent.change(screen.getByPlaceholderText('report.device_search_placeholder'), { target: { value: 'Tracker' } })
    fireEvent.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
      keyword: 'Tracker',
      sort: 'last_seen_at:desc',
    })))

    fireEvent.change(screen.getByLabelText('device.protocol'), { target: { value: 'jtt808' } })

    await waitFor(() => expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
      protocol: 'jtt808',
      sort: 'last_seen_at:desc',
    })))
  })

  it('renders alert detail report with filters and drilldowns', async () => {
    renderWithProviders(<Reports />, { initialEntries: ['/?report=alert_detail'] })

    expect(await screen.findByRole('heading', { name: 'report.alert_detail_report' })).toBeInTheDocument()
    expect(await screen.findByText('Overspeed')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'alert.detail' })).toHaveAttribute('href', '/alerts?alert_id=alert-1')
    expect(screen.getByRole('link', { name: 'asset_detail.view_track' })).toHaveAttribute('href', expect.stringContaining('/tracks?asset_id=asset-3'))
    expect(screen.getByRole('link', { name: 'asset_detail.view_map' })).toHaveAttribute('href', '/map?asset_id=asset-3')

    fireEvent.change(screen.getByPlaceholderText('report.alert_search_placeholder'), { target: { value: 'Overspeed' } })
    fireEvent.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => expect(getAlertsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      keyword: 'Overspeed',
      sort: 'last_seen_at:desc',
    })))

    fireEvent.change(screen.getByLabelText('alert.severity_filter'), { target: { value: 'warning' } })

    await waitFor(() => expect(getAlertsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      severity: 'warning',
      sort: 'last_seen_at:desc',
    })))
  })

  it('renders driver detail report with filters and drilldowns', async () => {
    renderWithProviders(<Reports />, { initialEntries: ['/?report=driver_detail'] })

    expect(await screen.findByRole('heading', { name: 'report.driver_detail_report' })).toBeInTheDocument()
    expect(await screen.findByText('Honsen Wang')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Honsen Wang' })).toHaveAttribute('href', '/drivers?driver_id=driver-1')
    expect(screen.getByRole('link', { name: '沪A1003' })).toHaveAttribute('href', '/assets/asset-3')

    fireEvent.change(screen.getByPlaceholderText('report.driver_search_placeholder'), { target: { value: 'Honsen' } })
    fireEvent.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => expect(getDriversPage).toHaveBeenLastCalledWith(expect.objectContaining({
      keyword: 'Honsen',
      sort: 'name:asc',
    })))

    fireEvent.change(screen.getByLabelText('driver.license_status'), { target: { value: 'valid' } })

    await waitFor(() => expect(getDriversPage).toHaveBeenLastCalledWith(expect.objectContaining({
      license_status: 'valid',
      sort: 'name:asc',
    })))
  })

  it('exports the current detail report rows as csv', async () => {
    const createObjectURL = vi.fn(() => 'blob:csv')
    const revokeObjectURL = vi.fn()
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    vi.stubGlobal('URL', { createObjectURL, revokeObjectURL })

    renderWithProviders(<Reports />, { initialEntries: ['/?report=driver_detail'] })

    await screen.findByText('Honsen Wang')
    fireEvent.click(screen.getByRole('button', { name: 'report.export_csv' }))

    expect(createObjectURL).toHaveBeenCalled()
    expect(click).toHaveBeenCalled()
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:csv')

    click.mockRestore()
    vi.unstubAllGlobals()
  })
})
