import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAssetsPage: vi.fn(),
  getDeviceModels: vi.fn(),
  getUnknownDevices: vi.fn(),
  getUnknownDevicesPage: vi.fn(),
  getUnknownDevice: vi.fn(),
  ignoreUnknownDevice: vi.fn().mockResolvedValue(undefined),
  blockUnknownDevice: vi.fn().mockResolvedValue(undefined),
  claimUnknownDevice: vi.fn().mockResolvedValue(undefined),
  claimUnknownDeviceAsNewDevice: vi.fn().mockResolvedValue(undefined),
  claimUnknownDeviceAsExistingDevice: vi.fn().mockResolvedValue(undefined),
  bindClaimedUnknownDeviceAsset: vi.fn().mockResolvedValue(undefined),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import UnknownDevices from '../../pages/UnknownDevices'
import {
  blockUnknownDevice,
  claimUnknownDeviceAsNewDevice,
  getAssetsPage,
  getDeviceModels,
  getOrganizationScope,
  getUnknownDevice,
  getUnknownDevices,
  getUnknownDevicesPage,
  ignoreUnknownDevice,
} from '../../api/client'

const deviceModels = [
  {
    id: 'model-tracker',
    vendor: { id: 'vendor-demo', code: 'demo', name: 'Demo Devices', status: 'active' },
    model_code: 'demo-jtt808-tracker',
    name: 'Demo JT/T 808 GPS Tracker',
    device_type: 'gps_tracker',
    supported_protocols: ['jtt808'],
    capabilities: { positioning: ['gps'], commands: ['position_query'] },
    status: 'active',
  },
  {
    id: 'model-mdvr',
    vendor: { id: 'vendor-demo', code: 'demo', name: 'Demo Devices', status: 'active' },
    model_code: 'demo-mdvr',
    name: 'Demo MDVR',
    device_type: 'mdvr',
    supported_protocols: ['jtt808', 'jtt1078'],
    capabilities: { media: { video: true, channels: 4 }, commands: ['start_video_stream'] },
    status: 'active',
  },
]

const unknownRows = [
  {
    id: 'unknown-1',
    protocol: 'jtt808',
    identity_type: 'terminal_phone',
    raw_value: '013800009999',
    normalized_value: '013800009999',
    status: 'new',
    first_seen_at: '2026-07-07T08:00:00Z',
    last_seen_at: '2026-07-07T08:30:00Z',
    seen_count: 12,
    latest_gateway_id: 'gateway-1',
  },
]

describe('UnknownDevices', () => {
  beforeEach(() => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })
    vi.mocked(getUnknownDevices).mockResolvedValue(unknownRows)
    vi.mocked(getUnknownDevicesPage).mockResolvedValue({
      items: unknownRows,
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
    vi.mocked(getDeviceModels).mockResolvedValue(deviceModels)
    vi.mocked(getUnknownDevice).mockResolvedValue({ ...unknownRows[0], observations: [] })
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [{
        id: 'asset-1',
        code: 'VH-001',
        name: '沪A1002',
        plate_no: '沪A1002',
        status: 'active',
        lifecycle_status: 'operating',
      }],
      pagination: { page: 1, page_size: 100, total: 1, total_pages: 1 },
    })
    vi.mocked(claimUnknownDeviceAsNewDevice).mockResolvedValue({
      ...unknownRows[0],
      status: 'claimed',
      claimed_device_id: 'device-claimed-1',
    })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: ['unknown_device:write'],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('renders unknown device table and status filter', async () => {
    renderWithProviders(<UnknownDevices />)

    expect(screen.getByText('unknown_device.title')).toBeInTheDocument()
    expect(screen.getByLabelText('unknown_device.status_filter')).toBeInTheDocument()
    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    expect(screen.getByText('jtt808')).toBeInTheDocument()
    expect(screen.getByText('terminal_phone')).toBeInTheDocument()
    expect(screen.getByText('12')).toBeInTheDocument()
  })

  it('reloads when status filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    await waitFor(() => expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))
    await user.selectOptions(screen.getByLabelText('unknown_device.status_filter'), 'ignored')

    await waitFor(() => {
      expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        status: 'ignored',
      }))
    })
  })

  it('loads unknown devices with standard workspace query params', async () => {
    renderWithProviders(<UnknownDevices />, { initialEntries: ['/?page=2&page_size=50'] })

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))

    expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 2,
      page_size: 50,
      sort: 'last_seen_at:desc',
    }))
    expect(screen.getByText('1 / 1')).toBeInTheDocument()
  })

  it('resets to page 1 when keyword filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))

    fireEvent.change(screen.getByLabelText('common.search'), { target: { value: '9999' } })
    await user.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => {
      expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        keyword: '9999',
      }))
    })
  })

  it('resets to page 1 when page size changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))

    await user.selectOptions(screen.getByLabelText(/page size/i), '50')

    await waitFor(() => {
      expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 50,
      }))
    })
  })

  it('offers 10 rows as a standard page size', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))
    await user.selectOptions(screen.getByLabelText(/page size/i), '10')

    await waitFor(() => {
      expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 10,
      }))
    })
  })

  it('shows concrete filter labels', async () => {
    renderWithProviders(<UnknownDevices />)

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))

    expect(screen.getByText('unknown_device.status_filter')).toBeInTheDocument()
    expect(screen.getAllByText('unknown_device.protocol').length).toBeGreaterThan(0)
  })

  it('filters by the Teltonika protocol observed by the gateway', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />)

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    const protocolFilter = screen.getByLabelText('unknown_device.protocol')
    expect(protocolFilter).toHaveTextContent('unknown_device.protocol_jtt808')
    expect(protocolFilter).toHaveTextContent('unknown_device.protocol_teltonika_fmb')
    expect(protocolFilter).not.toHaveTextContent('unknown_device.protocol_openfms_demo')

    await user.selectOptions(protocolFilter, 'teltonika_fmb')

    await waitFor(() => {
      expect(getUnknownDevicesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        protocol: 'teltonika_fmb',
      }))
    })
  })

  it('renders resource empty state when there are no unknown devices', async () => {
    vi.mocked(getUnknownDevicesPage).mockResolvedValue({
      items: [],
      pagination: { page: 1, page_size: 20, total: 0, total_pages: 0 },
    })

    renderWithProviders(<UnknownDevices />)

    expect(await screen.findByText('unknown_device.no_data')).toBeInTheDocument()
  })

  it('shows and clears the resource bulk bar when a row is selected', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />)

    await user.click(await screen.findByRole('checkbox', { name: /select row/i }))

    expect(screen.getByText(/selected/i)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /clear selection/i }))

    expect(screen.queryByText(/selected/i)).not.toBeInTheDocument()
  })

  it('can ignore and block an unknown device', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />)

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    await user.click(screen.getByRole('button', { name: 'unknown_device.ignore' }))
    await user.click(screen.getByRole('button', { name: 'unknown_device.block' }))

    expect(ignoreUnknownDevice).toHaveBeenCalledWith('unknown-1')
    expect(blockUnknownDevice).toHaveBeenCalledWith('unknown-1')
  })

  it('can claim an unknown device as a new managed device', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />)

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    await user.click(screen.getByRole('button', { name: 'unknown_device.claim' }))
    await user.click(screen.getByLabelText('unknown_device.claim_as_new_device'))
    expect(getAssetsPage).toHaveBeenCalledWith(expect.objectContaining({ page: 1, page_size: 100 }))
    expect(screen.getByText('device.model_help')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'device.raw_value_help' })).not.toBeInTheDocument()
    expect(screen.getByText('device.serial_no_help')).toBeInTheDocument()
    expect(screen.getByText('unknown_device.optional_asset_help')).toBeInTheDocument()
    expect(screen.getByLabelText('device.type')).toHaveValue('gps_tracker')
    await user.type(screen.getByLabelText('unknown_device.device_name'), 'Claimed MDVR')
    await user.selectOptions(screen.getByLabelText('device.model'), 'demo-mdvr')
    expect(screen.getByLabelText('device.type')).toHaveValue('mdvr')
    await user.selectOptions(screen.getByLabelText('unknown_device.optional_asset'), 'asset-1')
    expect(screen.getByLabelText('asset_detail.binding_role')).toHaveValue('auxiliary_tracker')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    expect(claimUnknownDeviceAsNewDevice).toHaveBeenCalledWith('unknown-1', {
      device: {
        name: 'Claimed MDVR',
        model_code: 'demo-mdvr',
        protocol_hint: 'jtt808',
        status: 'active',
        lifecycle_status: 'installed',
      },
      identity: {
        status: 'verified',
      },
      asset_binding: {
        asset_id: 'asset-1',
        binding_role: 'auxiliary_tracker',
      },
    })
  })

  it('opens guided claim from diagnostics return context and links back after claim', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />, { initialEntries: ['/unknown-devices?keyword=013800009999&claim_id=unknown-1&return_to=%2Fingestion-diagnostics&return_keyword=013800009999'] })

    expect(await screen.findByRole('heading', { name: 'unknown_device.claim' })).toBeInTheDocument()
    expect(screen.getByText('unknown_device.identity_readonly_help')).toBeInTheDocument()
    await user.type(screen.getByLabelText('unknown_device.device_name'), 'Claimed From Diagnostics')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    expect(await screen.findByRole('link', { name: 'unknown_device.return_to_diagnostics' })).toHaveAttribute('href', '/ingestion-diagnostics?keyword=013800009999')
  })

  it('shows claim errors instead of failing silently', async () => {
    const user = userEvent.setup()
    vi.mocked(claimUnknownDeviceAsNewDevice).mockRejectedValueOnce(new Error('claim failed'))
    renderWithProviders(<UnknownDevices />)

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    await user.click(screen.getByRole('button', { name: 'unknown_device.claim' }))
    await user.type(screen.getByLabelText('unknown_device.device_name'), 'Broken Claim')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    expect(await screen.findByText('unknown_device.claim_failed')).toBeInTheDocument()
  })

  it('shows permission state for non-tenant scope accounts', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [{ scope_type: 'organization', scope_id: 'org-east' }],
      root_organization_ids: ['org-east'],
      organization_ids: ['org-east'],
      organizations: [],
    })

    renderWithProviders(<UnknownDevices />)

    expect(await screen.findByText('scope.permission_denied')).toBeInTheDocument()
    expect(getUnknownDevicesPage).not.toHaveBeenCalled()
  })
})
