import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getDevices: vi.fn(),
  getDevicesPage: vi.fn(),
  getDeviceModels: vi.fn(),
  getAssetsPage: vi.fn(),
  createDevice: vi.fn(),
  deleteDevice: vi.fn().mockResolvedValue(undefined),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Devices from '../../pages/Devices'
import { getAssetsPage, getDeviceModels, getDevices, getDevicesPage, getOrganizationScope } from '../../api/client'

const deviceModels = [
  {
    id: 'model-mdvr',
    vendor: { id: 'vendor-demo', code: 'demo', name: 'Demo Devices', status: 'active' },
    model_code: 'demo-mdvr',
    name: 'Demo MDVR',
    device_type: 'mdvr',
    supported_protocols: ['jtt808', 'jtt1078'],
    capabilities: { media: { video: true, channels: 4 }, commands: ['position_query', 'start_video_stream'] },
    status: 'active',
  },
]

const deviceRows = [
  {
    id: '1',
    name: 'MDVR-001',
    device_id: 'DEV001',
    model_code: 'demo-mdvr',
    device_type: 'mdvr',
    protocol_hint: 'jtt808',
    status: 'active',
    bound_asset: { id: 'a1', asset_type: 'vehicle', code: 'VH-001', name: '沪A12345' },
  },
]

const organizationRows = [
  {
    id: 'org-root',
    parent_id: null,
    code: 'ROOT',
    name: '上海城市配送车队',
    type: 'fleet',
    path: '/org-root',
    status: 'active',
  },
  {
    id: 'org-child',
    parent_id: 'org-root',
    code: 'PD',
    name: '浦东运营部',
    type: 'department',
    path: '/org-root/org-child',
    status: 'active',
  },
]

describe('Devices', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'org-child'],
      organizations: organizationRows,
    })
    vi.mocked(getDevices).mockResolvedValue(deviceRows)
    vi.mocked(getDevicesPage).mockResolvedValue({
      items: deviceRows,
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
    vi.mocked(getDeviceModels).mockResolvedValue(deviceModels)
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [],
      pagination: { page: 1, page_size: 50, total: 0, total_pages: 0 },
    })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders device title', () => {
    renderWithProviders(<Devices />)
    expect(screen.getByText('device.title')).toBeInTheDocument()
  })

  it('renders search input', () => {
    renderWithProviders(<Devices />)
    expect(screen.getByPlaceholderText('device.search')).toBeInTheDocument()
  })

  it('renders device table headers', async () => {
    renderWithProviders(<Devices />)
    expect(await screen.findByText('device.name')).toBeInTheDocument()
    expect(screen.getByText('device.model')).toBeInTheDocument()
    expect(screen.getAllByText('device.type').length).toBeGreaterThan(0)
    expect(screen.getAllByText('device.protocol').length).toBeGreaterThan(0)
    expect(screen.getAllByText('device.status').length).toBeGreaterThan(0)
  })

  it('renders device rows after loading', async () => {
    renderWithProviders(<Devices />)
    expect(await screen.findByText('MDVR-001')).toBeInTheDocument()
    expect(screen.getByText('demo-mdvr')).toBeInTheDocument()
    expect(screen.getByText('mdvr')).toBeInTheDocument()
    expect(screen.getByText('jtt808')).toBeInTheDocument()
    expect(screen.getByText('沪A12345')).toBeInTheDocument()
  })

  it('renders the device operations summary for the current page', async () => {
    renderWithProviders(<Devices />)

    const summary = await screen.findByLabelText('device.operations_summary')
    expect(within(summary).getByText('device.summary_total')).toBeInTheDocument()
    expect(within(summary).getByText('device.summary_bound')).toBeInTheDocument()
    expect(within(summary).getByText('device.summary_unbound')).toBeInTheDocument()
    expect(within(summary).getByText('device.summary_attention')).toBeInTheDocument()
    expect(within(summary).getByText('device.summary_no_identity')).toBeInTheDocument()
  })

  it('renders pagination controls', async () => {
    renderWithProviders(<Devices />)
    await screen.findByText('device.name')
    expect(screen.getByText('1 / 1')).toBeInTheDocument()
  })

  it('links device rows to device detail pages', async () => {
    renderWithProviders(<Devices />)
    const deviceLink = await screen.findByRole('link', { name: 'MDVR-001' })
    expect(deviceLink).toHaveAttribute('href', '/devices/1')
  })

  it('loads devices with standard workspace query params', async () => {
    renderWithProviders(<Devices />, { initialEntries: ['/?page=2&page_size=50'] })

    await screen.findByText('MDVR-001')

    expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 2,
      page_size: 50,
      sort: 'last_seen_at:desc',
    }))
  })

  it('resets to page 1 when keyword filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Devices />, { initialEntries: ['/?page=2&page_size=20'] })

    await screen.findByText('MDVR-001')
    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }))
    })

    await user.type(await screen.findByLabelText('common.search'), 'MDVR')
    await user.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        keyword: 'MDVR',
      }))
    })
  })

  it('filters by online status and resets to page 1', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Devices />, { initialEntries: ['/?page=2&page_size=20'] })

    await screen.findByText('MDVR-001')
    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }))
    })

    await user.selectOptions(screen.getByLabelText('device.online_status'), 'offline')

    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        online_status: 'offline',
      }))
    })
  })

  it('loads online_status from the dashboard deep link without touching record status', async () => {
    renderWithProviders(<Devices />, { initialEntries: ['/?online_status=offline'] })

    await screen.findByText('MDVR-001')

    expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
      online_status: 'offline',
      status: undefined,
    }))
  })

  it('resets to page 1 when status filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Devices />, { initialEntries: ['/?page=2&page_size=20'] })

    await screen.findByText('MDVR-001')
    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }))
    })

    await user.selectOptions(screen.getByLabelText('device.status'), 'offline')

    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        status: 'offline',
      }))
    })
  })

  it('resets to page 1 when page size changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Devices />, { initialEntries: ['/?page=2&page_size=20'] })

    await screen.findByText('MDVR-001')
    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }))
    })

    await user.selectOptions(screen.getByLabelText(/page size/i), '50')

    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 50,
      }))
    })
  })

  it('offers 10 rows as a standard page size', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Devices />, { initialEntries: ['/?page=2&page_size=20'] })

    await screen.findByText('MDVR-001')
    await user.selectOptions(screen.getByLabelText(/page size/i), '10')

    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 10,
      }))
    })
  })

  it('shows concrete filter labels', async () => {
    renderWithProviders(<Devices />)

    await screen.findByText('MDVR-001')

    expect(screen.getAllByText('device.status').length).toBeGreaterThan(0)
    expect(screen.getAllByText('device.type').length).toBeGreaterThan(0)
    expect(screen.getAllByText('device.protocol').length).toBeGreaterThan(0)
    expect(screen.getAllByText('device.asset').length).toBeGreaterThan(0)
  })

  it('filters by the Teltonika protocol used by device records', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Devices />)

    await screen.findByText('MDVR-001')
    const protocolFilter = screen.getByLabelText('device.protocol')
    expect(protocolFilter).toHaveTextContent('device.protocol_jtt808')
    expect(protocolFilter).toHaveTextContent('device.protocol_teltonika_fmb')
    expect(protocolFilter).not.toHaveTextContent('device.protocol_openfms_demo')

    await user.selectOptions(protocolFilter, 'teltonika_fmb')

    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        protocol: 'teltonika_fmb',
      }))
    })
  })

  it('does not render organization filter in the filter bar', async () => {
    renderWithProviders(<Devices />)

    await screen.findByText('MDVR-001')
    expect(screen.queryByLabelText('scope.organization_filter')).not.toBeInTheDocument()
  })

  it('filters devices from the docked organization tree panel', async () => {
    const user = userEvent.setup()
    localStorage.setItem('openfms.organization_tree_dock', 'left')

    renderWithProviders(<Devices />)

    const panel = await screen.findByLabelText('scope.dock_panel')
    expect(panel).toHaveClass('dock-left')
    await user.click(await within(panel).findByText('浦东运营部'))

    await waitFor(() => {
      expect(getDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        organization_id: 'org-child',
      }))
    })
  })

  it('renders resource empty state when there are no devices', async () => {
    vi.mocked(getDevicesPage).mockResolvedValue({
      items: [],
      pagination: { page: 1, page_size: 20, total: 0, total_pages: 0 },
    })

    renderWithProviders(<Devices />)

    expect(await screen.findByText('device.no_data')).toBeInTheDocument()
  })

  it('shows and clears the resource bulk bar when a row is selected', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Devices />)

    await user.click(await screen.findByRole('checkbox', { name: /select row/i }))

    expect(screen.getByText(/selected/i)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /clear selection/i }))

    expect(screen.queryByText(/selected/i)).not.toBeInTheDocument()
  })

  it('shows no-scope state when account has no business scope', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })

    renderWithProviders(<Devices />)

    expect(await screen.findByText('scope.no_scope')).toBeInTheDocument()
    expect(getDevicesPage).not.toHaveBeenCalled()
  })
})
