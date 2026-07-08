import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('maplibre-gl', () => ({
  default: {
    Map: vi.fn(() => ({
      addControl: vi.fn(),
      remove: vi.fn(),
      on: vi.fn(),
    })),
    NavigationControl: vi.fn(),
  },
  Map: vi.fn(() => ({
    addControl: vi.fn(),
    remove: vi.fn(),
    on: vi.fn(),
  })),
  NavigationControl: vi.fn(),
}))

vi.mock('../../hooks/useWebSocket', () => ({
  useWebSocket: vi.fn(() => ({ connected: false })),
  useRealtimePositions: vi.fn(() => vi.fn()),
}))

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn().mockResolvedValue({
    tenant_id: 'tenant-1',
    has_tenant_scope: true,
    direct_scopes: [],
    root_organization_ids: [],
    organization_ids: [],
    organizations: [],
  }),
  getDevices: vi.fn().mockResolvedValue([]),
  getDeviceLocation: vi.fn(),
  getMapSettings: vi.fn().mockResolvedValue({
    provider: 'osm',
    tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
    display_coord_system: 'wgs84',
    attribution: 'OpenStreetMap contributors',
    requires_coordinate_correction: false,
  }),
}))

vi.mock('maplibre-gl/dist/maplibre-gl.css', () => ({}))

import MapPage from '../../pages/MapPage'
import { getMapSettings, getOrganizationScope } from '../../api/client'
import { useWebSocket } from '../../hooks/useWebSocket'

describe('MapPage', () => {
  beforeEach(() => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })
    vi.mocked(getMapSettings).mockResolvedValue({
      provider: 'osm',
      tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
      display_coord_system: 'wgs84',
      attribution: 'OpenStreetMap contributors',
      requires_coordinate_correction: false,
    })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders map page container', () => {
    renderWithProviders(<MapPage />)
    expect(screen.getByText('nav.map')).toBeInTheDocument()
  })

  it('renders map container div', () => {
    const { container } = renderWithProviders(<MapPage />)
    expect(container.querySelector('.map-container')).toBeInTheDocument()
  })

  it('shows websocket connection indicator', () => {
    const { container } = renderWithProviders(<MapPage />)
    expect(container.querySelector('.ws-indicator')).toBeTruthy()
  })

  it('displays device count text', () => {
    renderWithProviders(<MapPage />)
    expect(screen.getByText(/devices/)).toBeInTheDocument()
  })

  it('does not enable websocket subscription without business scope', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })

    renderWithProviders(<MapPage />)

    expect(await screen.findByText('scope.no_scope')).toBeInTheDocument()
    expect(useWebSocket).toHaveBeenLastCalledWith(expect.any(Function), expect.objectContaining({
      enabled: false,
      subscribeAll: false,
      subscriptions: [],
    }))
  })
})
