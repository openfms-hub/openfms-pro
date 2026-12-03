import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { AxiosError } from 'axios'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getMapProviders: vi.fn(),
  getMapSettings: vi.fn(),
  setDefaultMapProvider: vi.fn(),
  updateMapProviderConfig: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import MapSettings from '../../pages/MapSettings'
import { getMapProviders, getMapSettings, setDefaultMapProvider, updateMapProviderConfig } from '../../api/client'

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
    renderable: true,
    adapter_kind: 'maplibre_raster',
    render_mode: 'native',
    credential_required: false,
    credential_status: 'configured',
    credential_mask: {},
    public_config: {},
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
    renderable: false,
    adapter_kind: 'maplibre_raster',
    render_mode: 'native',
    credential_required: true,
    credential_status: 'not_configured',
    credential_mask: {},
    public_config: {},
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
    vi.mocked(updateMapProviderConfig).mockResolvedValue({ ...providers[1], enabled: true, credential_status: 'configured' })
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
        renderable: true,
        render_mode: 'placeholder',
        credential_status: 'configured',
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

  it.each([
    ['map_provider.credential_required', 'set_default_credential_required'],
    ['map_provider.default_layer_missing', 'set_default_layer_missing'],
    ['map_provider.disabled', 'set_default_disabled'],
    ['map_provider.not_renderable', 'set_default_not_renderable'],
    ['common.not_found', 'set_default_provider_not_found'],
    ['unexpected', 'set_default_failed'],
  ])('shows a safe message for %s', async (code, message) => {
    const user = userEvent.setup()
    vi.mocked(getMapProviders).mockResolvedValue([
      providers[0], { ...providers[1], enabled: true, renderable: true, credential_status: 'configured' },
    ])
    vi.mocked(setDefaultMapProvider).mockRejectedValueOnce(new AxiosError('secret must not appear', 'ERR_BAD_REQUEST', undefined, undefined, {
      data: { error: { code, message: 'secret must not appear' } },
      status: 400,
      statusText: 'Bad Request',
      headers: {},
      config: { headers: {} } as never,
    }))
    renderWithProviders(<MapSettings />)
    await screen.findByText('Amap')
    await user.click(screen.getAllByRole('button', { name: 'map_settings.set_default' })[1])
    expect(await screen.findByText(`map_settings.${message}`)).toBeInTheDocument()
    expect(screen.queryByText('secret must not appear')).not.toBeInTheDocument()
  })

  it('updates provider credentials without displaying raw secret values', async () => {
    const user = userEvent.setup()
    renderWithProviders(<MapSettings />)

    await screen.findByText('Amap')
    const buttons = screen.getAllByRole('button', { name: 'map_settings.configure' })
    await user.click(buttons[1])
    await user.type(screen.getByLabelText('map_settings.api_key'), 'raw-secret-key')
    await user.type(screen.getByLabelText('map_settings.security_js_code'), 'raw-js-code')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    expect(updateMapProviderConfig).toHaveBeenCalledWith('provider-amap', expect.objectContaining({
      enabled: false,
      secret_config: expect.objectContaining({ api_key: 'raw-secret-key', security_js_code: 'raw-js-code' }),
    }))
    expect(screen.queryByText('raw-secret-key')).not.toBeInTheDocument()
  })

  it('keeps current settings and shows a permission hint when the provider list is forbidden', async () => {
    vi.mocked(getMapProviders).mockRejectedValueOnce(new AxiosError('forbidden', 'ERR_BAD_REQUEST', undefined, undefined, {
      data: { error: { code: 'auth.permission_denied', message: 'Insufficient permissions' } },
      status: 403,
      statusText: 'Forbidden',
      headers: {},
      config: { headers: {} } as never,
    }))
    renderWithProviders(<MapSettings />)

    expect(await screen.findByText('map_settings.providers_forbidden')).toBeInTheDocument()
    expect(screen.getByText('map_settings.current_provider')).toBeInTheDocument()
    expect(screen.getAllByText('wgs84').length).toBeGreaterThan(0)
    expect(screen.queryByText('common.error')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'map_settings.set_default' })).not.toBeInTheDocument()
  })

  it('still shows a generic error when the provider list fails for another reason', async () => {
    vi.mocked(getMapProviders).mockRejectedValueOnce(new Error('boom'))
    renderWithProviders(<MapSettings />)

    expect(await screen.findByText('common.error')).toBeInTheDocument()
    expect(screen.queryByText('map_settings.providers_forbidden')).not.toBeInTheDocument()
  })
})
