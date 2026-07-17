import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getOrganizationsPage: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Fleets from '../../pages/Fleets'
import { getOrganizationsPage, getOrganizationScope } from '../../api/client'
import { ORGANIZATION_TREE_DOCK_STORAGE_KEY } from '../../hooks/useOrganizationTreeDockPreference'

const fleetRows = [{
  id: 'fleet-1', parent_id: 'org-root', name: 'Fleet A', code: 'FLT-A',
  path: '/root/fleet-a', type: 'fleet' as const, status: 'active', updated_at: '2026-07-14T10:00:00Z',
}]

describe('Fleets', () => {
  beforeEach(() => {
    localStorage.removeItem('openfms.active_organization_scope')
    localStorage.removeItem(ORGANIZATION_TREE_DOCK_STORAGE_KEY)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'fleet-1'],
      organizations: [
        { id: 'org-root', parent_id: null, code: 'root', name: 'Root Org', type: 'company', path: '/root', status: 'active' },
        { id: 'fleet-1', parent_id: 'org-root', code: 'FLT-A', name: 'Fleet A', type: 'fleet', path: '/root/fleet-a', status: 'active' },
      ],
    })
    vi.mocked(getOrganizationsPage).mockResolvedValue({
      items: fleetRows,
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders fleet resource workspace and standard columns', async () => {
    renderWithProviders(<Fleets />)

    expect(await screen.findByText('Fleet A')).toBeInTheDocument()
    expect(screen.getByText('fleet.title')).toBeInTheDocument()
	expect(await screen.findByText('fleet.parent')).toBeInTheDocument()
    expect(screen.getByText('fleet.path')).toBeInTheDocument()
    expect(screen.getByText('fleet.updated_at')).toBeInTheDocument()
    expect(screen.getAllByText('Root Org').length).toBeGreaterThan(0)
  })

  it('loads fleet organizations with the standard list contract', async () => {
    renderWithProviders(<Fleets />)
    await screen.findByText('Fleet A')

    expect(getOrganizationsPage).toHaveBeenCalledWith(expect.objectContaining({
      page: 1,
      page_size: 20,
      type: 'fleet',
      sort: 'updated_at:desc',
    }))
  })

  it('filters fleets from the docked organization tree panel', async () => {
    const user = userEvent.setup()
    localStorage.setItem(ORGANIZATION_TREE_DOCK_STORAGE_KEY, 'left')
    renderWithProviders(<Fleets />)

    expect(await screen.findByLabelText('scope.dock_panel')).toHaveClass('dock-left')
    await user.click(screen.getAllByText('Fleet A')[0])

    await waitFor(() => {
      expect(getOrganizationsPage).toHaveBeenLastCalledWith(expect.objectContaining({
        organization_id: 'fleet-1',
      }))
    })
  })

  it('does not render organization filter when the page uses the docked organization tree', async () => {
    localStorage.setItem(ORGANIZATION_TREE_DOCK_STORAGE_KEY, 'left')
    renderWithProviders(<Fleets />)

    expect(await screen.findByLabelText('scope.dock_panel')).toBeInTheDocument()
    expect(screen.queryByLabelText('scope.organization_filter')).not.toBeInTheDocument()
  })

  it('hides the docked organization tree panel by default', async () => {
    renderWithProviders(<Fleets />)

    await screen.findByText('Fleet A')
    expect(screen.queryByLabelText('scope.dock_panel')).not.toBeInTheDocument()
  })

  it('keeps keyword filtering in URL-backed query state', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Fleets />)
    await screen.findByText('Fleet A')

    fireEvent.change(screen.getByLabelText('common.search'), { target: { value: 'east' } })
    await user.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => {
      expect(getOrganizationsPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        keyword: 'east',
      }))
    })
  })

  it('supports page size 10 and resets to page one', async () => {
    const user = userEvent.setup()
    vi.mocked(getOrganizationsPage).mockResolvedValue({
      items: fleetRows,
      pagination: { page: 2, page_size: 20, total: 21, total_pages: 2 },
    })
    renderWithProviders(<Fleets />, { initialEntries: ['/?page=2&page_size=20'] })
    await screen.findByText('Fleet A')

    await user.selectOptions(screen.getByLabelText(/page size/i), '10')

    await waitFor(() => {
      expect(getOrganizationsPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 10,
      }))
    })
  })

  it('opens a fleet drawer without losing the asset quick link', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Fleets />)
    await screen.findByText('Fleet A')

    await user.click(screen.getByRole('button', { name: 'fleet.inspect' }))

    expect(screen.getByText('fleet.drawer_title')).toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: 'fleet.view_assets' }).at(-1)).toHaveAttribute('href', '/vehicles?organization_id=fleet-1')
    expect(screen.getByRole('link', { name: 'fleet.view_devices' })).toHaveAttribute('href', '/devices?organization_id=fleet-1')
    expect(screen.getByRole('link', { name: 'fleet.view_drivers' })).toHaveAttribute('href', '/drivers?organization_id=fleet-1')
    expect(screen.getByRole('link', { name: 'fleet.view_map' })).toHaveAttribute('href', '/map?organization_id=fleet-1')
  })

  it('defaults organization-only accounts to their organization subtree', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [{ scope_type: 'organization', scope_id: 'org-root' }],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'fleet-1'],
      organizations: [
        { id: 'org-root', parent_id: null, code: 'root', name: 'Root Org', type: 'company', path: '/root', status: 'active' },
        { id: 'fleet-1', parent_id: 'org-root', code: 'FLT-A', name: 'Fleet A', type: 'fleet', path: '/root/fleet-a', status: 'active' },
      ],
    })

    renderWithProviders(<Fleets />)
    await screen.findByText('Fleet A')

    expect(getOrganizationsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      organization_id: 'org-root',
    }))
  })

  it('shows no-scope state without loading organizations', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1', has_tenant_scope: false, direct_scopes: [],
      root_organization_ids: [], organization_ids: [], organizations: [],
    })

    renderWithProviders(<Fleets />)

    expect(await screen.findByText('scope.no_scope')).toBeInTheDocument()
    expect(getOrganizationsPage).not.toHaveBeenCalled()
  })
})
