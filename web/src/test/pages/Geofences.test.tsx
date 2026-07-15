import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getGeofences: vi.fn(),
  getGeofencesPage: vi.fn(),
  createGeofence: vi.fn().mockResolvedValue(undefined),
  updateGeofence: vi.fn().mockResolvedValue(undefined),
  deleteGeofence: vi.fn().mockResolvedValue(undefined),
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

import Geofences from '../../pages/Geofences'
import { deleteGeofence, getGeofences, getGeofencesPage, getOrganizationScope } from '../../api/client'

const geofenceRows = [
  {
    id: '1',
    name: 'Test Zone',
    type: 'polygon',
    status: 'active',
    scopes: [{ id: 's1', scope_type: 'organization', scope_id: 'org1', include_descendants: true }],
  },
]

describe('Geofences', () => {
  beforeEach(() => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })
    vi.mocked(getGeofences).mockResolvedValue(geofenceRows)
    vi.mocked(getGeofencesPage).mockResolvedValue({
      items: geofenceRows,
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders geofence title', () => {
    renderWithProviders(<Geofences />)
    expect(screen.getByText('geofence.title')).toBeInTheDocument()
  })

  it('renders create button', async () => {
    renderWithProviders(<Geofences />)
    expect(await screen.findByText('geofence.create')).toBeInTheDocument()
  })

  it('renders geofence table headers', async () => {
    renderWithProviders(<Geofences />)
    expect(await screen.findByText('geofence.name')).toBeInTheDocument()
    expect(screen.getAllByText('geofence.type').length).toBeGreaterThan(0)
    expect(screen.getAllByText('geofence.status').length).toBeGreaterThan(0)
    expect(screen.getByText('geofence.scope')).toBeInTheDocument()
    expect(screen.getByText('common.action')).toBeInTheDocument()
  })

  it('renders geofence rows after loading', async () => {
    renderWithProviders(<Geofences />)
    expect(await screen.findByText('Test Zone')).toBeInTheDocument()
  })

  it('renders geofence type status and scope', async () => {
    renderWithProviders(<Geofences />)
    await screen.findByText('Test Zone')
    expect(screen.getByText('polygon')).toBeInTheDocument()
    expect(screen.getByText('active')).toBeInTheDocument()
    expect(screen.getByText('organization')).toBeInTheDocument()
  })

  it('loads geofences with standard workspace query params', async () => {
    renderWithProviders(<Geofences />, { initialEntries: ['/?page=2&page_size=50'] })

    await screen.findByText('Test Zone')

    expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 2,
      page_size: 50,
      sort: 'created_at:desc',
    }))
    expect(screen.getByText('1 / 1')).toBeInTheDocument()
  })

  it('resets to page 1 when keyword filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Geofences />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))

    fireEvent.change(screen.getByLabelText('common.search'), { target: { value: 'Zone' } })
    await user.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => {
      expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        keyword: 'Zone',
      }))
    })
  })

  it('resets to page 1 when status filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Geofences />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))

    await user.selectOptions(screen.getByLabelText('geofence.status'), 'inactive')

    await waitFor(() => {
      expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        status: 'inactive',
      }))
    })
  })

  it('resets to page 1 when page size changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Geofences />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))

    await user.selectOptions(screen.getByLabelText(/page size/i), '50')

    await waitFor(() => {
      expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 50,
      }))
    })
  })

  it('offers 10 rows as a standard page size', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Geofences />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))
    await user.selectOptions(screen.getByLabelText(/page size/i), '10')

    await waitFor(() => {
      expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 10,
      }))
    })
  })

  it('shows concrete filter labels', async () => {
    renderWithProviders(<Geofences />)

    await screen.findByText('Test Zone')

    expect(screen.getAllByText('geofence.status').length).toBeGreaterThan(0)
    expect(screen.getAllByText('geofence.type').length).toBeGreaterThan(0)
  })

  it('renders resource empty state when there are no geofences', async () => {
    vi.mocked(getGeofencesPage).mockResolvedValue({
      items: [],
      pagination: { page: 1, page_size: 20, total: 0, total_pages: 0 },
    })

    renderWithProviders(<Geofences />)

    expect(await screen.findByText('geofence.no_data')).toBeInTheDocument()
  })

  it('shows and clears the resource bulk bar when a row is selected', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Geofences />)

    await user.click(await screen.findByRole('checkbox', { name: /select row/i }))

    expect(screen.getByText(/selected/i)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /clear selection/i }))

    expect(screen.queryByText(/selected/i)).not.toBeInTheDocument()
  })

  it('reloads the current query after deleting a filtered geofence', async () => {
    const user = userEvent.setup()
    const confirmSpy = vi.spyOn(window, 'confirm').mockReturnValue(true)
    try {
      renderWithProviders(<Geofences />, { initialEntries: ['/?page=2&page_size=20'] })

      await waitFor(() => expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))
      fireEvent.change(screen.getByLabelText('common.search'), { target: { value: 'Zone' } })
      await user.click(screen.getByRole('button', { name: 'common.filter' }))

      await waitFor(() => {
        expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({
          page: 1,
          keyword: 'Zone',
        }))
      })
      const callsAfterFilter = vi.mocked(getGeofencesPage).mock.calls.length

      await user.click(screen.getByRole('button', { name: 'geofence.delete' }))

      await waitFor(() => {
        expect(deleteGeofence).toHaveBeenCalledWith('1')
      })
      await waitFor(() => {
        expect(vi.mocked(getGeofencesPage).mock.calls.length).toBeGreaterThan(callsAfterFilter)
      })
      expect(getGeofencesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        keyword: 'Zone',
      }))
    } finally {
      confirmSpy.mockRestore()
    }
  })

  it('opens the edit modal from a geofence row action', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Geofences />)

    await user.click(await screen.findByRole('button', { name: 'geofence.edit' }))

    expect(screen.getByRole('heading', { name: 'geofence.edit' })).toBeInTheDocument()
    expect(screen.getByDisplayValue('Test Zone')).toBeInTheDocument()
  })

  it('shows permission state for non-tenant scope accounts', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })

    renderWithProviders(<Geofences />)

    expect(await screen.findByText('scope.permission_denied')).toBeInTheDocument()
    expect(getGeofencesPage).not.toHaveBeenCalled()
  })
})
