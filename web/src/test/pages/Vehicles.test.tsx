import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAssetsPage: vi.fn(),
  getFleets: vi.fn(),
  createVehicle: vi.fn().mockResolvedValue(undefined),
  updateVehicle: vi.fn().mockResolvedValue(undefined),
  deleteVehicle: vi.fn().mockResolvedValue(undefined),
}))

const i18nMock = vi.hoisted(() => ({
  t: (key: string) => key,
  changeLanguage: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: i18nMock.t,
    i18n: { language: 'en', changeLanguage: i18nMock.changeLanguage },
  }),
}))

import Vehicles from '../../pages/Vehicles'
import { createVehicle, deleteVehicle, getAssetsPage, getFleets, getOrganizationScope } from '../../api/client'
import { ORGANIZATION_TREE_DOCK_STORAGE_KEY } from '../../hooks/useOrganizationTreeDockPreference'

const vehicleRows = [
  {
    id: '1',
    code: 'VH-001',
    name: '沪A12345',
    plate_no: '沪A12345',
    model: 'Camry',
    org_id: 'f1',
    org_name: 'Fleet A',
    status: 'active',
    lifecycle_status: 'operating',
    online_status: 'online',
    motion_status: 'moving',
    bound_device_count: 1,
    open_alert_count: 0,
    last_telemetry_at: '2026-07-05T10:00:00Z',
  },
]
const fleetRows = [
  { id: 'f1', code: 'east', name: 'Fleet A', path: 'east', type: 'fleet' as const, status: 'active' },
]

describe('Vehicles', () => {
  beforeEach(() => {
    localStorage.removeItem('openfms.active_organization_scope')
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [
        { id: 'org-east', code: 'east', name: 'East Org', type: 'fleet', path: 'east', status: 'active' },
      ],
    })
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: vehicleRows,
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
    vi.mocked(getFleets).mockResolvedValue(fleetRows)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders vehicle title', async () => {
    renderWithProviders(<Vehicles />)
    expect(await screen.findByText('vehicle.title')).toBeInTheDocument()
  })

  it('renders create button', async () => {
    renderWithProviders(<Vehicles />)
    expect(await screen.findByText('vehicle.create')).toBeInTheDocument()
  })

  it('creates vehicles with the standardized asset form', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Vehicles />)

    await user.click(await screen.findByRole('button', { name: 'vehicle.create' }))

    expect(screen.getByText('vehicle.plate_help')).toBeInTheDocument()
    expect(screen.getByText('vehicle.code_help')).toBeInTheDocument()
    expect(screen.getByText('vehicle.fleet_help')).toBeInTheDocument()
    expect(screen.getByText('vehicle.brand_help')).toBeInTheDocument()
    expect(screen.getByText('vehicle.model_help')).toBeInTheDocument()
    expect(screen.getByText('vehicle.color_help')).toBeInTheDocument()
    expect(screen.getAllByText('*').length).toBeGreaterThan(0)
    expect(screen.getByLabelText('vehicle.plate')).toBeRequired()
    expect(screen.getByLabelText('vehicle.code')).toBeRequired()
    expect(screen.getByLabelText('vehicle.fleet')).toBeRequired()
    await user.type(screen.getByLabelText('vehicle.plate'), '沪A9009')
    await user.type(screen.getByLabelText('vehicle.name'), '机场保障车')
    await user.type(screen.getByLabelText('vehicle.code'), 'VEH-A9009')
    await user.selectOptions(screen.getByLabelText('vehicle.fleet'), 'org-east')
    await user.type(screen.getByLabelText('vehicle.vin'), 'LDC613P23A1300001')
    await user.selectOptions(screen.getByLabelText('vehicle.brand'), '东风')
    await user.selectOptions(screen.getByLabelText('vehicle.model'), '厢式货车')
    await user.selectOptions(screen.getByLabelText('vehicle.color'), '白色')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    await waitFor(() => {
      expect(createVehicle).toHaveBeenCalledWith(expect.objectContaining({
        plate_no: '沪A9009',
        plate: '沪A9009',
        name: '机场保障车',
        code: 'VEH-A9009',
        org_id: 'org-east',
        fleet_id: 'org-east',
        vin: 'LDC613P23A1300001',
        brand: '东风',
        model: '厢式货车',
        color: '白色',
        status: 'active',
        lifecycle_status: 'operating',
      }))
    })
  })

  it('renders vehicle table headers', async () => {
    renderWithProviders(<Vehicles />)
    expect(await screen.findByText('vehicle.name')).toBeInTheDocument()
    expect(screen.getByText('vehicle.name')).toBeInTheDocument()
    expect(screen.getAllByText('asset_workspace.online_status').length).toBeGreaterThan(0)
    expect(screen.getAllByText('asset_workspace.motion_status').length).toBeGreaterThan(0)
  })

  it('renders vehicle rows after loading', async () => {
    renderWithProviders(<Vehicles />)
    expect(await screen.findByText('沪A12345')).toBeInTheDocument()
    expect(screen.getByText('online')).toBeInTheDocument()
    expect(screen.getAllByText('moving').length).toBeGreaterThan(0)
  })

  it('renders fleet name in vehicle row', async () => {
    renderWithProviders(<Vehicles />)
    await screen.findAllByText('沪A12345')
    expect(screen.getByText('Fleet A')).toBeInTheDocument()
  })

  it('links vehicle rows to asset detail pages', async () => {
    renderWithProviders(<Vehicles />)
    const assetLinks = await screen.findAllByRole('link', { name: '沪A12345' })
    expect(assetLinks[0]).toHaveAttribute('href', '/assets/1')
  })

  it('does not render organization filter in the filter bar', async () => {
    renderWithProviders(<Vehicles />)

    await screen.findAllByText('沪A12345')
    expect(screen.queryByLabelText('scope.organization_filter')).not.toBeInTheDocument()
  })

  it('filters vehicles from the docked organization tree panel', async () => {
    const user = userEvent.setup()
    localStorage.setItem(ORGANIZATION_TREE_DOCK_STORAGE_KEY, 'left')
    renderWithProviders(<Vehicles />)

    expect(await screen.findByLabelText('scope.dock_panel')).toHaveClass('dock-left')
    await user.click(screen.getAllByText('East Org')[0])

    expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      organization_id: 'org-east',
    }))
  })

  it('hides the docked organization tree panel by default', async () => {
    renderWithProviders(<Vehicles />)

    await screen.findAllByText('沪A12345')
    expect(screen.queryByLabelText('scope.dock_panel')).not.toBeInTheDocument()
  })

  it('defaults asset queries to the active organization scope', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [{ scope_type: 'organization', scope_id: 'org-root' }],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'org-child'],
      organizations: [
        { id: 'org-root', parent_id: null, code: 'root', name: 'Root Org', type: 'company', path: '/org-root/', status: 'active' },
        { id: 'org-child', parent_id: 'org-root', code: 'child', name: 'Child Fleet', type: 'fleet', path: '/org-root/org-child/', status: 'active' },
      ],
    })

    localStorage.setItem(ORGANIZATION_TREE_DOCK_STORAGE_KEY, 'left')
    renderWithProviders(<Vehicles />)

    await screen.findAllByText('沪A12345')
    expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      organization_id: 'org-root',
    }))
    const panel = await screen.findByLabelText('scope.dock_panel')
    expect(screen.getByText('Root Org')).toBeInTheDocument()
    expect(within(panel).getByText('Child Fleet')).toBeInTheDocument()
  })

  it('shows an explicit error for an out-of-scope organization in the URL', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [{ scope_type: 'organization', scope_id: 'org-root' }],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'org-child'],
      organizations: [
        { id: 'org-root', parent_id: null, code: 'root', name: 'Root Org', type: 'company', path: '/org-root/', status: 'active' },
        { id: 'org-child', parent_id: 'org-root', code: 'child', name: 'Child Fleet', type: 'fleet', path: '/org-root/org-child/', status: 'active' },
      ],
    })

    renderWithProviders(<Vehicles />, { initialEntries: ['/?organization_id=org-outside'] })

    expect(await screen.findByRole('alert')).toHaveTextContent('scope.out_of_scope')
    expect(getAssetsPage).not.toHaveBeenCalled()
  })

  it('resets to page 1 when a filter changes', async () => {
    const user = userEvent.setup()
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: vehicleRows,
      pagination: { page: 1, page_size: 20, total: 21, total_pages: 2 },
    })
    renderWithProviders(<Vehicles />)

    await screen.findAllByText('沪A12345')
    await user.click(screen.getByRole('button', { name: /next page/i }))

    await waitFor(() => {
      expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }))
    })

    fireEvent.change(screen.getByLabelText('common.search'), { target: { value: '沪A' } })
    await user.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => {
      expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        keyword: '沪A',
      }))
    })
  })

  it('loads assets with standard workspace query params', async () => {
    renderWithProviders(<Vehicles />)

    await screen.findAllByText('沪A12345')

    expect(getAssetsPage).toHaveBeenCalledWith(expect.objectContaining({
      page: 1,
      page_size: 20,
      sort: 'last_seen_at:desc',
    }))
  })

  it('opens asset drawer from row action', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Vehicles />)

    await user.click(await screen.findByRole('button', { name: 'asset_workspace.inspect' }))

    expect(screen.getByText('asset_workspace.drawer_title')).toBeInTheDocument()
    expect(screen.getAllByText('resource.bound_devices').length).toBeGreaterThan(0)
  })

  it('closes asset drawer from the drawer close button', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Vehicles />)

    await user.click(await screen.findByRole('button', { name: 'asset_workspace.inspect' }))
    expect(screen.getByText('asset_workspace.drawer_title')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /close drawer/i }))

    expect(screen.queryByText('asset_workspace.drawer_title')).not.toBeInTheDocument()
  })

  it('shows selected count in bulk bar', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Vehicles />)

    await user.click(await screen.findByRole('checkbox', { name: /select row/i }))

    expect(screen.getByText(/selected/i)).toBeInTheDocument()
  })

  it('clears selected assets from the bulk bar', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Vehicles />)

    await user.click(await screen.findByRole('checkbox', { name: /select row/i }))

    expect(screen.getByText(/selected/i)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /clear selection/i }))

    expect(screen.queryByText(/selected/i)).not.toBeInTheDocument()
  })

  it('resets to page 1 when page size changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Vehicles />, { initialEntries: ['/?page=2&page_size=20'] })

    await screen.findAllByText('沪A12345')
    await user.selectOptions(screen.getByLabelText(/page size/i), '50')

    await waitFor(() => {
      expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 50,
      }))
    })
  })

  it('reloads the current query after deleting a filtered row', async () => {
    const user = userEvent.setup()
    const confirmSpy = vi.spyOn(window, 'confirm').mockReturnValue(true)
    try {
      renderWithProviders(<Vehicles />)

      await screen.findAllByText('沪A12345')
      fireEvent.change(screen.getByLabelText('common.search'), { target: { value: '沪A' } })
      await user.click(screen.getByRole('button', { name: 'common.filter' }))

      await waitFor(() => {
        expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({
          keyword: '沪A',
        }))
      })
      const callsAfterFilter = vi.mocked(getAssetsPage).mock.calls.length

      await user.click(screen.getByRole('button', { name: 'vehicle.delete' }))

      await waitFor(() => {
        expect(deleteVehicle).toHaveBeenCalledWith('1')
      })
      await waitFor(() => {
        expect(vi.mocked(getAssetsPage).mock.calls.length).toBeGreaterThan(callsAfterFilter)
      })
      expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({
        keyword: '沪A',
      }))
    } finally {
      confirmSpy.mockRestore()
    }
  })

  it('shows no-scope state when account has no visible business scope', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })

    renderWithProviders(<Vehicles />)

    expect(await screen.findByText('scope.no_scope')).toBeInTheDocument()
    expect(screen.queryByText('vehicle.create')).not.toBeInTheDocument()
    expect(getAssetsPage).not.toHaveBeenCalled()
  })
})
