import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getDeviceVendors: vi.fn(),
  getDeviceModels: vi.fn(),
  getMapProviders: vi.fn(),
  getMapSettings: vi.fn(),
  getOrganizationScope: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import SystemSettings from '../../pages/SystemSettings'
import { getDeviceModels, getDeviceVendors, getMapProviders, getMapSettings, getOrganizationScope } from '../../api/client'

const vendors = [
  { id: 'vendor-1', code: 'openfms-demo', name: 'OpenFMS Demo', status: 'active', metadata: {} },
]

const models = [
  {
    id: 'model-1',
    vendor: vendors[0],
    model_code: 'OFMS-MDVR-4CH',
    name: 'OpenFMS 4CH MDVR',
    device_type: 'mdvr',
    supported_protocols: ['jtt808', 'jtt1078'],
    capabilities: { position: true, video_live: true, remote_command: true, sensor_io: true },
    status: 'active',
    metadata: {},
  },
  {
    id: 'model-2',
    vendor: vendors[0],
    model_code: 'OFMS-GPS',
    name: 'OpenFMS GPS Tracker',
    device_type: 'gps_tracker',
    supported_protocols: ['jtt808'],
    capabilities: { position: true },
    status: 'active',
    metadata: {},
  },
]

const mapSettings = {
  provider: 'osm',
  style_url: null,
  tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
  display_coord_system: 'wgs84',
  attribution: 'OpenStreetMap contributors',
  requires_coordinate_correction: false,
}

const mapProviders = [
  {
    id: 'provider-osm',
    code: 'osm',
    name: 'OpenStreetMap',
    provider_type: 'raster',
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
]

describe('SystemSettings', () => {
  beforeEach(() => {
    localStorage.clear()
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1',
      username: 'admin',
      display_name: 'Admin',
      roles: ['admin'],
      permissions: ['dictionary:read', 'dictionary:write'],
    }))
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root'],
      organizations: [{ id: 'org-root', name: 'OpenFMS Demo', code: 'ROOT', type: 'company', path: '/ROOT', status: 'active' }],
    })
    vi.mocked(getDeviceVendors).mockResolvedValue(vendors)
    vi.mocked(getDeviceModels).mockResolvedValue(models)
    vi.mocked(getMapSettings).mockResolvedValue(mapSettings)
    vi.mocked(getMapProviders).mockResolvedValue(mapProviders)
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders the system settings workspace sections', async () => {
    renderWithProviders(<SystemSettings />)

    expect(await screen.findByText('system_settings.title')).toBeInTheDocument()
    expect(screen.getByText('system_settings.device_catalog')).toBeInTheDocument()
    expect(screen.getByText('system_settings.map_providers')).toBeInTheDocument()
    expect(screen.getByText('system_settings.marker_rules')).toBeInTheDocument()
    expect(screen.getByText('system_settings.dictionary_overview')).toBeInTheDocument()
    expect(screen.getByText('OpenFMS 4CH MDVR')).toBeInTheDocument()
    expect(screen.getAllByText('OpenStreetMap').length).toBeGreaterThan(0)
  })

  it('filters device catalog by protocol and opens model details', async () => {
    const user = userEvent.setup()
    renderWithProviders(<SystemSettings />)

    await screen.findByText('OpenFMS 4CH MDVR')
    await user.selectOptions(screen.getByLabelText('system_settings.protocol'), 'jtt1078')
    expect(screen.getByText('OpenFMS 4CH MDVR')).toBeInTheDocument()
    expect(screen.queryByText('OpenFMS GPS Tracker')).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'common.view' }))
    expect(await screen.findByText('system_settings.device_catalog_impact')).toBeInTheDocument()
    expect(screen.getByText('OFMS-MDVR-4CH')).toBeInTheDocument()
  })

  it('shows read-only mode when account lacks tenant scope', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [{ scope_type: 'organization', scope_id: 'org-root' }],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root'],
      organizations: [{ id: 'org-root', name: 'OpenFMS Demo', code: 'ROOT', type: 'company', path: '/ROOT', status: 'active' }],
    })

    renderWithProviders(<SystemSettings />)

    expect(await screen.findByText('system_settings.tenant_scope_required')).toBeInTheDocument()
    expect(screen.getByText('system_settings.readonly')).toBeInTheDocument()
  })

  it('blocks users without dictionary read permission', async () => {
    localStorage.setItem('user', JSON.stringify({
      id: '2',
      username: 'limited',
      display_name: 'Limited',
      roles: [],
      permissions: [],
    }))

    renderWithProviders(<SystemSettings />)

    expect(await screen.findByText('scope.permission_denied')).toBeInTheDocument()
    await waitFor(() => expect(getDeviceModels).not.toHaveBeenCalled())
  })
})
