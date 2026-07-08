import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAssets: vi.fn(),
  getAssetTrack: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import TrackHistory from '../../pages/TrackHistory'
import { getAssets, getAssetTrack, getOrganizationScope } from '../../api/client'

const assets = [
  {
    id: 'asset-1',
    code: 'VH-001',
    name: 'Shanghai Delivery Van',
    plate_no: '沪A12345',
    asset_type: 'vehicle',
  },
  {
    id: 'asset-2',
    code: 'VH-002',
    name: 'Hangzhou Service Van',
    plate_no: '浙A67890',
    asset_type: 'vehicle',
  },
]

const trackPoints = [
  {
    ts: '2026-07-07T08:10:00Z',
    device_id: 'device-1',
    position: { type: 'Point' as const, coordinates: [121.4737, 31.2304], coord_system: 'wgs84' },
    speed: 48.5,
    heading: 180,
  },
  {
    ts: '2026-07-07T08:20:00Z',
    device_id: 'device-1',
    position: { type: 'Point' as const, coordinates: [121.481, 31.236], coord_system: 'wgs84' },
    speed: 32,
    heading: 90,
  },
]

function localInputToIso(value: string) {
  return new Date(value).toISOString()
}

function displayDate(value: string) {
  return new Date(value).toLocaleString('sv-SE', { hour12: false })
}

describe('TrackHistory', () => {
  beforeEach(() => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })
    vi.mocked(getAssets).mockResolvedValue(assets)
    vi.mocked(getAssetTrack).mockResolvedValue(trackPoints)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads selected asset from query string and renders track points after search', async () => {
    const user = userEvent.setup()

    renderWithProviders(<TrackHistory />, { initialEntries: ['/tracks?asset_id=asset-1'] })

    await waitFor(() => expect(getAssets).toHaveBeenCalled())
    expect(screen.getByLabelText('track_history.asset')).toHaveValue('asset-1')

    await user.clear(screen.getByLabelText('track_history.from'))
    await user.type(screen.getByLabelText('track_history.from'), '2026-07-07T08:00')
    await user.clear(screen.getByLabelText('track_history.to'))
    await user.type(screen.getByLabelText('track_history.to'), '2026-07-07T09:00')
    await user.click(screen.getByRole('button', { name: 'track_history.query' }))

    await waitFor(() => {
      expect(getAssetTrack).toHaveBeenCalledWith('asset-1', {
        from: localInputToIso('2026-07-07T08:00'),
        to: localInputToIso('2026-07-07T09:00'),
      })
    })
    expect(screen.getByText('track_history.point_count: 2')).toBeInTheDocument()
    expect(screen.getByText(displayDate('2026-07-07T08:10:00Z'))).toBeInTheDocument()
    expect(screen.getByText('48.5 km/h')).toBeInTheDocument()
    expect(screen.getByText('180°')).toBeInTheDocument()
    expect(screen.getByText('121.473700')).toBeInTheDocument()
    expect(screen.getByText('31.230400')).toBeInTheDocument()
    expect(screen.getAllByText('wgs84').length).toBeGreaterThan(0)
    expect(screen.getByRole('link', { name: 'track_history.view_asset' })).toHaveAttribute('href', '/assets/asset-1')
  })

  it('allows changing the asset before querying', async () => {
    const user = userEvent.setup()

    renderWithProviders(<TrackHistory />)

    await waitFor(() => expect(screen.getByLabelText('track_history.asset')).toBeInTheDocument())
    await user.selectOptions(screen.getByLabelText('track_history.asset'), 'asset-2')
    await user.click(screen.getByRole('button', { name: 'track_history.query' }))

    await waitFor(() => {
      expect(getAssetTrack).toHaveBeenCalledWith('asset-2', expect.objectContaining({
        from: expect.any(String),
        to: expect.any(String),
      }))
    })
  })
})
