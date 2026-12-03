import { describe, it, expect, beforeEach, vi } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { renderWithProviders } from '../utils'
import Layout from '../../components/Layout'
import { productRuntimeVersion } from '../../version'
import { getOrganizationScope, getUnreadNotificationCount } from '../../api/client'
import { ORGANIZATION_TREE_DOCK_STORAGE_KEY } from '../../hooks/useOrganizationTreeDockPreference'

vi.mock('../../api/client', () => ({
  getUnreadNotificationCount: vi.fn().mockResolvedValue({ unread_count: 2 }),
  getOrganizationScope: vi.fn(),
  searchGlobal: vi.fn().mockResolvedValue({ query: '', items: [] }),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string, options?: { version?: string }) => (
      key === 'app.subtitle' && options?.version ? `${key}:${options.version}` : key
    ),
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

function renderLayout(initialEntry = '/') {
  return renderWithProviders(
    <MemoryRouter initialEntries={[initialEntry]}>
      <Routes>
        <Route element={<Layout />}>
          <Route path="/" element={<div>Dashboard Page</div>} />
          <Route path="/map" element={<div>Map Page</div>} />
          <Route path="/devices" element={<div>Devices Page</div>} />
          <Route path="/vehicles" element={<div>Vehicles Page</div>} />
          <Route path="/fleets" element={<div>Fleets Page</div>} />
          <Route path="/organizations" element={<div>Organizations Page</div>} />
          <Route path="/alerts" element={<div>Alerts Page</div>} />
          <Route path="/geofences" element={<div>Geofences Page</div>} />
          <Route path="/unknown-devices" element={<div>Unknown Devices Page</div>} />
          <Route path="/map-settings" element={<div>Map Settings Page</div>} />
          <Route path="/notifications" element={<div>Notifications Page</div>} />
        </Route>
      </Routes>
    </MemoryRouter>,
    { withRouter: false },
  )
}

describe('Layout', () => {
  beforeEach(() => {
    localStorage.clear()
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({ id: '1', username: 'testadmin', display_name: 'Test Admin', roles: ['admin'], permissions: ['alert:read', 'dictionary:read'] }))
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [{ scope_type: 'tenant', scope_id: 'tenant-1' }],
      root_organization_ids: ['org-1'],
      organization_ids: ['org-1', 'org-2'],
      organizations: [{
        id: 'org-1', parent_id: null, code: 'ORG-001', name: 'Shanghai Fleet',
        type: 'fleet', path: '/org-1/', status: 'active',
      }, {
        id: 'org-2', parent_id: 'org-1', code: 'PD-001', name: 'Pudong Team',
        type: 'fleet', path: '/org-1/org-2/', status: 'active',
      }],
    })
  })

  it('renders sidebar with app title and nav items', async () => {
    renderLayout()
    await screen.findByText('2')
    expect(screen.getByText('app.title')).toBeInTheDocument()
    expect(screen.getByText((_, element) => element?.classList.contains('sidebar-subtitle') && element.textContent?.includes(`app.subtitle:${productRuntimeVersion()}`) === true)).toBeInTheDocument()
  })

  it('shows the active tenant-wide organization scope in the shell', async () => {
    renderLayout()
    expect(await screen.findByRole('button', { name: 'scope.global_scope' })).toHaveTextContent('scope.tenant_wide')
  })

  it('changes the active organization scope from the tree picker', async () => {
    const user = userEvent.setup()
    renderLayout()

    await user.click(await screen.findByRole('button', { name: 'scope.global_scope' }))
    expect(screen.getByRole('tree', { name: 'scope.organization_tree' })).toBeInTheDocument()
    await user.click(screen.getByText('Pudong Team'))

    await waitFor(() => {
      expect(JSON.parse(localStorage.getItem('openfms.active_organization_scope') || 'null'))
        .toEqual({ kind: 'organization', organization_id: 'org-2' })
    })
    expect(screen.queryByRole('tree', { name: 'scope.organization_tree' })).not.toBeInTheDocument()
  })

  it('persists the organization tree dock preference from the shell controls', async () => {
    const user = userEvent.setup()
    renderLayout()

    expect(await screen.findByRole('button', { name: 'scope.dock_hidden' })).toHaveAttribute('aria-pressed', 'true')
    await user.click(screen.getByRole('button', { name: 'scope.dock_left' }))

    expect(localStorage.getItem(ORGANIZATION_TREE_DOCK_STORAGE_KEY)).toBe('left')
    expect(screen.getByRole('button', { name: 'scope.dock_left' })).toHaveAttribute('aria-pressed', 'true')

    await user.click(screen.getByRole('button', { name: 'scope.dock_right' }))
    expect(localStorage.getItem(ORGANIZATION_TREE_DOCK_STORAGE_KEY)).toBe('right')
  })

  it('renders all navigation links', async () => {
    renderLayout()
    await screen.findByText('2')
    expect(screen.getByText('nav.dashboard')).toBeInTheDocument()
    expect(screen.getByText('nav.map')).toBeInTheDocument()
    expect(screen.getByText('nav.devices')).toBeInTheDocument()
    expect(screen.getByText('nav.vehicles')).toBeInTheDocument()
    expect(screen.getByText('nav.fleets')).toBeInTheDocument()
    expect(screen.getByText('nav.organizations')).toBeInTheDocument()
    expect(screen.getByText('nav.alerts')).toBeInTheDocument()
    expect(screen.getByText('nav.geofences')).toBeInTheDocument()
    expect(screen.getByText('nav.unknown_devices')).toBeInTheDocument()
    expect(screen.getByText('nav.map_settings')).toBeInTheDocument()
    expect(screen.getByText('nav.notifications')).toBeInTheDocument()
  })

  it('renders unread notification badge', async () => {
    renderLayout()
    expect(await screen.findByText('2')).toBeInTheDocument()
  })

  it('does not request unread notifications without alert:read', async () => {
    localStorage.setItem('user', JSON.stringify({ id: '3', username: 'noscope', display_name: 'No Scope', roles: ['user'], permissions: [] }))
    vi.mocked(getUnreadNotificationCount).mockClear()
    renderLayout()
    expect(await screen.findByText('No Scope')).toBeInTheDocument()
    expect(getUnreadNotificationCount).not.toHaveBeenCalled()
  })

  it('hides the map settings entry without dictionary:read', async () => {
    localStorage.setItem('user', JSON.stringify({ id: '3', username: 'noscope', display_name: 'No Scope', roles: ['user'], permissions: [] }))
    renderLayout()
    expect(await screen.findByText('No Scope')).toBeInTheDocument()
    expect(screen.queryByText('nav.map_settings')).not.toBeInTheDocument()
    expect(screen.getByText('nav.map')).toBeInTheDocument()
  })

  it('renders content outlet', async () => {
    renderLayout()
    await screen.findByText('2')
    expect(screen.getByText('Dashboard Page')).toBeInTheDocument()
  })

  it('shows user display name in sidebar', async () => {
    renderLayout()
    await screen.findByText('2')
    expect(screen.getByText('Test Admin')).toBeInTheDocument()
  })

  it('logout button calls logout and redirects', async () => {
    const user = userEvent.setup()
    renderLayout()

    const logoutBtn = screen.getByText('auth.logout')
    await user.click(logoutBtn)

    expect(localStorage.getItem('access_token')).toBeNull()
  })

  it('falls back to username when display_name is missing', async () => {
    localStorage.setItem('user', JSON.stringify({ id: '2', username: 'fallbackuser', roles: [], permissions: ['alert:read'] }))
    renderLayout()
    await screen.findByText('2')
    expect(screen.getByText('fallbackuser')).toBeInTheDocument()
  })
})
