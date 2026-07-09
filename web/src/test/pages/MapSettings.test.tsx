import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getMapProviders: vi.fn(),
  getMapSettings: vi.fn(),
  setDefaultMapProvider: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import MapSettings from '../../pages/MapSettings'
import { getMapProviders, getMapSettings, setDefaultMapProvider } from '../../api/client'

const mapSettings = {
  provider: 'osm',
  style_url: null,
  tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
  display_coord_system: 'wgs84',
  attribution: 'OpenStreetMap contributors',
  requires_coordinate_correction: false,
}

const providers = [
  {
    id: 'provider-osm',
    code: 'osm',
    name: 'OpenStreetMap',
    provider_type: 'tile',
    enabled: true,
    is_default: true,
    style_url: null,
    tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
    display_coord_system: 'wgs84',
    attribution: 'OpenStreetMap contributors',
    requires_coordinate_correction: false,
    metadata: {},
  },
  {
    id: 'provider-amap',
    code: 'amap',
    name: 'Amap',
    provider_type: 'sdk',
    enabled: false,
    is_default: false,
    style_url: null,
    tile_url_template: '',
    display_coord_system: 'gcj02',
    attribution: '',
    requires_coordinate_correction: true,
    metadata: {},
  },
]

describe('MapSettings', () => {
  beforeEach(() => {
    vi.mocked(getMapSettings).mockResolvedValue(mapSettings)
    vi.mocked(getMapProviders).mockResolvedValue(providers)
    vi.mocked(setDefaultMapProvider).mockResolvedValue(mapSettings)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads current settings and provider list', async () => {
    renderWithProviders(<MapSettings />)

    expect(screen.getByText('map_settings.title')).toBeInTheDocument()
    await waitFor(() => expect(getMapSettings).toHaveBeenCalled())
    await waitFor(() => expect(getMapProviders).toHaveBeenCalled())
    expect(screen.getAllByText('OpenStreetMap').length).toBeGreaterThan(0)
    expect(screen.getByText('Amap')).toBeInTheDocument()
    expect(screen.getByText('map_settings.current_provider')).toBeInTheDocument()
    expect(screen.getAllByText('wgs84').length).toBeGreaterThan(0)
  })

  it('disables default and unrenderable provider actions', async () => {
    renderWithProviders(<MapSettings />)

    await waitFor(() => expect(screen.getAllByText('OpenStreetMap').length).toBeGreaterThan(0))
    const buttons = screen.getAllByRole('button', { name: 'map_settings.set_default' })

    expect(buttons[0]).toBeDisabled()
    expect(buttons[1]).toBeDisabled()
    expect(screen.getByText('map_settings.coordinate_warning')).toBeInTheDocument()
  })

  it('sets a renderable provider as default and refreshes data', async () => {
    const user = userEvent.setup()
    vi.mocked(getMapProviders).mockResolvedValue([
      providers[0],
      {
        ...providers[1],
        enabled: true,
        tile_url_template: 'https://example.test/{z}/{x}/{y}.png',
      },
    ])

    renderWithProviders(<MapSettings />)

    await screen.findByText('Amap')
    const buttons = screen.getAllByRole('button', { name: 'map_settings.set_default' })
    await user.click(buttons[1])

    expect(setDefaultMapProvider).toHaveBeenCalledWith('provider-amap')
    await waitFor(() => expect(getMapProviders).toHaveBeenCalledTimes(2))
  })
})
