import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getGeofences: vi.fn(),
  getGeofencesPage: vi.fn(),
  createGeofence: vi.fn().mockResolvedValue(undefined),
  updateGeofence: vi.fn().mockResolvedValue(undefined),
  deleteGeofence: vi.fn().mockResolvedValue(undefined),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Geofences from '../../pages/Geofences'
import { getGeofences, getGeofencesPage, getOrganizationScope } from '../../api/client'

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
    expect(screen.getByText('geofence.type')).toBeInTheDocument()
    expect(screen.getByText('geofence.status')).toBeInTheDocument()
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
    renderWithProviders(<Geofences />)

    await screen.findByText('Test Zone')

    expect(getGeofencesPage).toHaveBeenCalledWith(expect.objectContaining({
      page: 1,
      page_size: 20,
      sort: 'created_at:desc',
    }))
    expect(screen.getByText('1 / 1')).toBeInTheDocument()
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
