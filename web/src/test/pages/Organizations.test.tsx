import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getOrganizationsPage: vi.fn(),
  getOrganizationDetail: vi.fn(),
  createOrganization: vi.fn(),
  updateOrganization: vi.fn(),
  archiveOrganization: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Organizations from '../../pages/Organizations'
import {
  archiveOrganization,
  createOrganization,
  getOrganizationDetail,
  getOrganizationsPage,
  getOrganizationScope,
  updateOrganization,
} from '../../api/client'
import type { OrganizationDetail, OrganizationListItem } from '../../types'

const root: OrganizationListItem = {
  id: 'org-root', tenant_id: 'tenant-1', parent_id: null, name: 'OpenFMS Demo', code: 'root',
  type: 'company', status: 'active', path: '/root', depth: 0,
  created_at: '2026-07-14T08:00:00Z', updated_at: '2026-07-14T08:00:00Z',
}
const child: OrganizationListItem = {
  id: 'org-child', tenant_id: 'tenant-1', parent_id: 'org-root', name: 'Shanghai Fleet', code: 'FLEET-SH',
  type: 'fleet', status: 'active', path: '/root/FLEET-SH', depth: 1,
  created_at: '2026-07-14T08:00:00Z', updated_at: '2026-07-14T09:00:00Z',
}

function detailFor(organization: OrganizationListItem): OrganizationDetail {
  return {
    ...organization,
    parent_name: organization.parent_id ? 'OpenFMS Demo' : '',
    direct_child_count: organization.id === root.id ? 1 : 0,
    descendant_count: organization.id === root.id ? 1 : 0,
    direct_asset_count: organization.id === child.id ? 2 : 0,
    account_scope_count: 0,
  }
}

async function waitForDetailHeading(name: string) {
  await waitFor(() => {
    expect(screen.getByText('organization.path')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name })).toBeInTheDocument()
  })
}

describe('Organizations', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    vi.clearAllMocks()
    localStorage.clear()
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'],
      permissions: ['organization:read', 'organization:write'],
    }))
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1', has_tenant_scope: true,
      direct_scopes: [{ scope_type: 'tenant', scope_id: 'tenant-1' }],
      root_organization_ids: ['org-root'], organization_ids: ['org-root', 'org-child'],
      organizations: [root, child],
    })
    vi.mocked(getOrganizationsPage).mockResolvedValue({
      items: [root, child], pagination: { page: 1, page_size: 100, total: 2, total_pages: 1 },
    })
    vi.mocked(getOrganizationDetail).mockImplementation(async id => detailFor(id === child.id ? child : root))
    vi.mocked(createOrganization).mockResolvedValue({ ...child, id: 'org-created', name: 'Pudong Team', code: 'PD-OPS', type: 'department' })
    vi.mocked(updateOrganization).mockImplementation(async (id, input) => ({
      ...(id === child.id ? child : root), ...input,
    }))
    vi.mocked(archiveOrganization).mockResolvedValue({} as never)
  })

  it('renders a URL-selected organization with tree, detail, children, and quick links', async () => {
    renderWithProviders(<Organizations />, { initialEntries: ['/?organization_id=org-root'] })

    await waitForDetailHeading('OpenFMS Demo')
    expect(screen.getByRole('tree')).toBeInTheDocument()
    expect(screen.getByText('organization.direct_children')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: /Shanghai Fleet/ }).length).toBeGreaterThan(0)
    expect(screen.getByRole('link', { name: 'organization.view_assets' })).toHaveAttribute('href', '/vehicles?organization_id=org-root')
    expect(screen.getByRole('link', { name: 'organization.view_devices' })).toHaveAttribute('href', '/devices?organization_id=org-root')
    expect(screen.getByRole('link', { name: 'organization.view_drivers' })).toHaveAttribute('href', '/drivers?organization_id=org-root')
    expect(screen.getByRole('link', { name: 'organization.view_map' })).toHaveAttribute('href', '/map?organization_id=org-root')
  })

  it('selects a child in the URL and exposes fleet shortcuts', async () => {
    renderWithProviders(<Organizations />, { initialEntries: ['/?organization_id=org-child'] })

    await waitForDetailHeading('Shanghai Fleet')
    expect(screen.getByRole('link', { name: 'organization.view_fleet' })).toHaveAttribute('href', '/fleets?organization_id=org-child')
    await waitFor(() => expect(getOrganizationDetail).toHaveBeenCalledWith('org-child'))
  })

  it('creates a child and reloads both organization data and global scope', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Organizations />, { initialEntries: ['/?organization_id=org-root'] })
    await waitForDetailHeading('OpenFMS Demo')

    await user.click(screen.getByRole('button', { name: 'organization.create_child' }))
    const dialog = screen.getByRole('dialog', { name: 'organization.create_child' })
    await user.type(within(dialog).getByLabelText('organization.name'), 'Pudong Team')
    await user.type(within(dialog).getByLabelText('organization.code'), 'PD-OPS')
    await user.selectOptions(within(dialog).getByLabelText('organization.type'), 'department')
    await user.click(within(dialog).getByRole('button', { name: 'common.save' }))

    await waitFor(() => expect(createOrganization).toHaveBeenCalledWith({
      parent_id: 'org-root', name: 'Pudong Team', code: 'PD-OPS', type: 'department',
    }))
    await waitFor(() => expect(getOrganizationScope).toHaveBeenCalledTimes(2))
    expect(vi.mocked(getOrganizationsPage).mock.calls.length).toBeGreaterThan(1)
  })

  it('edits and deactivates a non-root organization', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    renderWithProviders(<Organizations />, { initialEntries: ['/?organization_id=org-child'] })
    await waitForDetailHeading('Shanghai Fleet')

    await user.click(screen.getByRole('button', { name: 'organization.edit' }))
    const dialog = screen.getByRole('dialog', { name: 'organization.edit' })
    const name = within(dialog).getByLabelText('organization.name')
    await user.clear(name)
    await user.type(name, 'Shanghai Operations')
    await user.click(within(dialog).getByRole('button', { name: 'common.save' }))
    await waitFor(() => expect(updateOrganization).toHaveBeenCalledWith('org-child', expect.objectContaining({
      name: 'Shanghai Operations', type: 'fleet', status: 'active',
    })))

    await user.click(screen.getByRole('button', { name: 'organization.deactivate' }))
    await waitFor(() => expect(updateOrganization).toHaveBeenLastCalledWith('org-child', {
      name: 'Shanghai Fleet', type: 'fleet', status: 'inactive',
    }))
  })

  it('archives a non-root organization after confirmation', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    renderWithProviders(<Organizations />, { initialEntries: ['/?organization_id=org-child'] })
    await waitForDetailHeading('Shanghai Fleet')

    await user.click(screen.getByRole('button', { name: 'organization.archive' }))

    await waitFor(() => expect(archiveOrganization).toHaveBeenCalledWith('org-child'))
    expect(window.confirm).toHaveBeenCalledWith('organization.confirm_archive')
  })

  it('protects the root and shows organization-scope accounts a read-only workspace', async () => {
    const { unmount } = renderWithProviders(<Organizations />, { initialEntries: ['/?organization_id=org-root'] })
    await waitForDetailHeading('OpenFMS Demo')
    expect(screen.queryByRole('button', { name: 'organization.edit' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'organization.archive' })).not.toBeInTheDocument()
    unmount()

    localStorage.setItem('user', JSON.stringify({
      id: '2', username: 'reader', display_name: 'Reader', roles: ['user'], permissions: ['organization:read'],
    }))
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1', has_tenant_scope: false,
      direct_scopes: [{ scope_type: 'organization', scope_id: 'org-root' }],
      root_organization_ids: ['org-root'], organization_ids: ['org-root', 'org-child'], organizations: [root, child],
    })
    renderWithProviders(<Organizations />, { initialEntries: ['/?organization_id=org-child'] })

    expect(await screen.findByText('organization.readonly')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'organization.create_child' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'organization.edit' })).not.toBeInTheDocument()
  })

  it('maps API lifecycle errors to a stable user-facing message', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    vi.mocked(archiveOrganization).mockRejectedValue({
      response: { data: { error: { code: 'organization.in_use' } } },
    })
    renderWithProviders(<Organizations />, { initialEntries: ['/?organization_id=org-child'] })
    await waitForDetailHeading('Shanghai Fleet')

    await user.click(screen.getByRole('button', { name: 'organization.archive' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('organization.errors.in_use')
  })

  it('shows permission and no-scope states without loading management data', async () => {
    localStorage.setItem('user', JSON.stringify({
      id: '3', username: 'none', display_name: 'None', roles: ['user'], permissions: [],
    }))
    const { unmount } = renderWithProviders(<Organizations />)
    expect(await screen.findByText('scope.permission_denied')).toBeInTheDocument()
    expect(getOrganizationsPage).not.toHaveBeenCalled()
    unmount()

    vi.clearAllMocks()
    localStorage.setItem('user', JSON.stringify({
      id: '4', username: 'reader', display_name: 'Reader', roles: ['user'], permissions: ['organization:read'],
    }))
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1', has_tenant_scope: false, direct_scopes: [],
      root_organization_ids: [], organization_ids: [], organizations: [],
    })
    renderWithProviders(<Organizations />)
    expect(await screen.findByText('scope.no_scope')).toBeInTheDocument()
    expect(getOrganizationsPage).not.toHaveBeenCalled()
  })

  it('filters the tree while preserving matching ancestor context', async () => {
    renderWithProviders(<Organizations />, { initialEntries: ['/?organization_id=org-root'] })
    await waitForDetailHeading('OpenFMS Demo')

    fireEvent.change(screen.getByLabelText('organization.search_tree'), { target: { value: 'Shanghai' } })

    expect(screen.getAllByText('OpenFMS Demo').length).toBeGreaterThan(0)
    expect(screen.getAllByText('Shanghai Fleet').length).toBeGreaterThan(0)
  })
})
