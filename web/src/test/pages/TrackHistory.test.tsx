import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

const maplibreMocks = vi.hoisted(() => {
  const sourceMock = { setData: vi.fn() }
  const mapMock = {
    addControl: vi.fn(),
    remove: vi.fn(),
    on: vi.fn((_event: string, handler: () => void) => handler()),
    getSource: vi.fn(),
    getLayer: vi.fn(),
    addSource: vi.fn((_id: string, source: { data?: unknown }) => {
      sourceMock.setData(source.data)
      mapMock.getSource.mockReturnValue(sourceMock)
      mapMock.getLayer.mockReturnValue({})
    }),
    addLayer: vi.fn(() => {
      mapMock.getLayer.mockReturnValue({})
    }),
    removeLayer: vi.fn(),
    removeSource: vi.fn(() => {
      mapMock.getSource.mockReturnValue(undefined)
      mapMock.getLayer.mockReturnValue(undefined)
    }),
    fitBounds: vi.fn(),
  }
  const markerInstances: Array<{
    setLngLat: ReturnType<typeof vi.fn>
    addTo: ReturnType<typeof vi.fn>
    remove: ReturnType<typeof vi.fn>
    getElement: ReturnType<typeof vi.fn>
  }> = []
  const createMarkerMock = () => {
    const markerMock = {
      setLngLat: vi.fn(() => markerMock),
      addTo: vi.fn(() => markerMock),
      remove: vi.fn(),
      getElement: vi.fn(() => document.createElement('div')),
    }
    markerInstances.push(markerMock)
    return markerMock
  }
  const boundsMock = {
    extend: vi.fn(() => boundsMock),
    isEmpty: vi.fn(() => false),
  }

  return {
    sourceMock,
    mapMock,
    markerInstances,
    boundsMock,
    Map: vi.fn(() => mapMock),
    NavigationControl: vi.fn(),
    Marker: vi.fn(() => createMarkerMock()),
    LngLatBounds: vi.fn(() => boundsMock),
  }
})

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAssets: vi.fn(),
  getAssetTrack: vi.fn(),
  getMapSettings: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

vi.mock('maplibre-gl', () => ({
  default: {
    Map: maplibreMocks.Map,
    NavigationControl: maplibreMocks.NavigationControl,
    Marker: maplibreMocks.Marker,
    LngLatBounds: maplibreMocks.LngLatBounds,
  },
  Map: maplibreMocks.Map,
  NavigationControl: maplibreMocks.NavigationControl,
  Marker: maplibreMocks.Marker,
  LngLatBounds: maplibreMocks.LngLatBounds,
}))

vi.mock('maplibre-gl/dist/maplibre-gl.css', () => ({}))

import TrackHistory from '../../pages/TrackHistory'
import { getAssets, getAssetTrack, getMapSettings, getOrganizationScope } from '../../api/client'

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
    display_position: { type: 'Point' as const, coordinates: [121.478, 31.229], coord_system: 'gcj02' },
    speed: 48.5,
    heading: 180,
  },
  {
    ts: '2026-07-07T08:20:00Z',
    device_id: 'device-1',
    position: { type: 'Point' as const, coordinates: [121.481, 31.236], coord_system: 'wgs84' },
    display_position: { type: 'Point' as const, coordinates: [121.485, 31.238], coord_system: 'gcj02' },
    speed: 32,
    heading: 90,
  },
]

function localInputToIso(value: string) {
  return new Date(value).toISOString()
}

// datetime-local inputs show the runner's local time, so derive the expectation instead of hardcoding a UTC offset.
function localInputValue(value: string) {
  return new Date(value).toLocaleString('sv-SE', { hour12: false }).slice(0, 16).replace(' ', 'T')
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
    vi.mocked(getMapSettings).mockResolvedValue({
      provider: 'amap',
      tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
      display_coord_system: 'gcj02',
      attribution: 'OpenStreetMap contributors',
      requires_coordinate_correction: true,
    })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.clearAllMocks()
    maplibreMocks.markerInstances.splice(0)
    maplibreMocks.mapMock.getSource.mockReturnValue(undefined)
    maplibreMocks.mapMock.getLayer.mockReturnValue(undefined)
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
    expect(screen.getAllByText('track_history.point_count: 2')).toHaveLength(2)
    expect(screen.getAllByText(displayDate('2026-07-07T08:10:00Z')).length).toBeGreaterThan(0)
    expect(screen.getAllByText('48.5 km/h').length).toBeGreaterThan(0)
    expect(screen.getAllByText('180°').length).toBeGreaterThan(0)
    // Pages hand WGS84 to the map adapters, so the raw position is shown, not display_position.
    expect(screen.getByText('121.473700')).toBeInTheDocument()
    expect(screen.getByText('31.230400')).toBeInTheDocument()
    expect(screen.getAllByText('wgs84').length).toBeGreaterThan(0)
    expect(screen.queryByText('121.478000')).not.toBeInTheDocument()
    expect(screen.getByTestId('track-map')).toBeInTheDocument()
    expect(screen.getByText('track_history.playback')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'track_history.play' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'track_history.reset' })).toBeEnabled()
    expect(screen.getByLabelText('track_history.timeline')).toHaveValue('0')
    expect(screen.getByText('track_history.current_point')).toBeInTheDocument()
    expect(screen.getByTestId('playback-index')).toHaveTextContent('track_history.point_index: 1 / 2')
    await waitFor(() => expect(maplibreMocks.Map).toHaveBeenCalled())
    await waitFor(() => expect(maplibreMocks.mapMock.addSource).toHaveBeenCalled())
    expect(maplibreMocks.sourceMock.setData).toHaveBeenLastCalledWith(expect.objectContaining({
      geometry: expect.objectContaining({
        type: 'LineString',
        // WGS84 raw positions: the adapter converts for its own basemap, and OSM needs WGS84.
        coordinates: expect.arrayContaining([
          [121.4737, 31.2304],
          [121.481, 31.236],
        ]),
      }),
    }))
    expect(screen.getByRole('link', { name: 'track_history.view_asset' })).toHaveAttribute('href', '/assets/asset-1')
  })

  it('supports playback speed, play completion, reset, and timeline interaction after querying', async () => {
    const user = userEvent.setup()

    renderWithProviders(<TrackHistory />, { initialEntries: ['/tracks?asset_id=asset-1'] })

    await waitFor(() => expect(getAssets).toHaveBeenCalled())
    await user.click(screen.getByRole('button', { name: 'track_history.query' }))

    await waitFor(() => {
      expect(screen.getByTestId('playback-index')).toHaveTextContent('track_history.point_index: 1 / 2')
    })

    await user.selectOptions(screen.getByLabelText('track_history.playback_speed'), '4')
    expect(screen.getByLabelText('track_history.playback_speed')).toHaveValue('4')

    vi.useFakeTimers()
    try {
      fireEvent.click(screen.getByRole('button', { name: 'track_history.play' }))
      expect(screen.getByRole('button', { name: 'track_history.play' })).toBeDisabled()

      await act(async () => {
        vi.advanceTimersByTime(250)
      })
    } finally {
      vi.useRealTimers()
    }

    await waitFor(() => {
      expect(screen.getByTestId('playback-index')).toHaveTextContent('track_history.point_index: 2 / 2')
    })
    expect(screen.getByRole('button', { name: 'track_history.play' })).toBeEnabled()

    await user.click(screen.getByRole('button', { name: 'track_history.reset' }))
    expect(screen.getByTestId('playback-index')).toHaveTextContent('track_history.point_index: 1 / 2')

    fireEvent.change(screen.getByLabelText('track_history.timeline'), { target: { value: '1' } })
    expect(screen.getByTestId('playback-index')).toHaveTextContent('track_history.point_index: 2 / 2')
  })

  it('does not create a route line for a single drawable point', async () => {
    const user = userEvent.setup()
    vi.mocked(getAssetTrack).mockResolvedValue([trackPoints[0]])

    renderWithProviders(<TrackHistory />, { initialEntries: ['/tracks?asset_id=asset-1'] })

    await waitFor(() => expect(getAssets).toHaveBeenCalled())
    await user.click(screen.getByRole('button', { name: 'track_history.query' }))

    await waitFor(() => expect(screen.getByTestId('playback-index')).toHaveTextContent('1 / 1'))
    expect(maplibreMocks.mapMock.addSource).not.toHaveBeenCalled()
    expect(maplibreMocks.sourceMock.setData).not.toHaveBeenCalled()
    expect(maplibreMocks.Marker).toHaveBeenCalled()
  })

  it('clears route layers and markers when a later query has no points', async () => {
    const user = userEvent.setup()
    vi.mocked(getAssetTrack)
      .mockResolvedValueOnce(trackPoints)
      .mockResolvedValueOnce([])

    renderWithProviders(<TrackHistory />, { initialEntries: ['/tracks?asset_id=asset-1'] })

    await waitFor(() => expect(getAssets).toHaveBeenCalled())
    await user.click(screen.getByRole('button', { name: 'track_history.query' }))
    await waitFor(() => expect(maplibreMocks.mapMock.addSource).toHaveBeenCalled())

    await user.click(screen.getByRole('button', { name: 'track_history.query' }))

    await waitFor(() => expect(screen.getByText('track_history.no_playback_points')).toBeInTheDocument())
    expect(maplibreMocks.mapMock.removeLayer).toHaveBeenCalledWith('track-route-line')
    expect(maplibreMocks.mapMock.removeSource).toHaveBeenCalledWith('track-route')
    expect(maplibreMocks.markerInstances.some(marker => marker.remove.mock.calls.length > 0)).toBe(true)
  })

  it('keeps invalid points out of route, fitBounds and markers, with an empty state when all are invalid', async () => {
    const user = userEvent.setup()
    const dirty = { ...trackPoints[0], ts: '2026-07-07T08:15:00Z', position: { ...trackPoints[0].position, coordinates: [4220.98, 31.23] as [number, number] }, display_position: null }
    vi.mocked(getAssetTrack)
      .mockResolvedValueOnce([trackPoints[0], dirty, trackPoints[1]])
      .mockResolvedValueOnce([dirty])

    renderWithProviders(<TrackHistory />, { initialEntries: ['/tracks?asset_id=asset-1'] })
    await waitFor(() => expect(getAssets).toHaveBeenCalled())
    await user.click(screen.getByRole('button', { name: 'track_history.query' }))
    await waitFor(() => expect(screen.getAllByText('track_history.point_count: 2')).toHaveLength(1))
    expect(maplibreMocks.boundsMock.extend).not.toHaveBeenCalledWith([4220.98, 31.23])
    expect(maplibreMocks.sourceMock.setData).toHaveBeenLastCalledWith(expect.objectContaining({
      geometry: expect.objectContaining({ coordinates: [[121.4737, 31.2304], [121.481, 31.236]] }),
    }))
    expect(maplibreMocks.markerInstances.every(marker => !marker.setLngLat.mock.calls.some(([coordinates]) =>
      JSON.stringify(coordinates).includes('4220.98')))).toBe(true)

    await user.click(screen.getByRole('button', { name: 'track_history.query' }))
    await waitFor(() => expect(screen.getByText('track_history.no_playback_points')).toBeInTheDocument())
    expect(screen.getByText('track_history.point_count: 0')).toBeInTheDocument()
    expect(maplibreMocks.mapMock.removeLayer).toHaveBeenCalledWith('track-route-line')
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

  it('auto queries alert review window from query string and links back to alert', async () => {
    renderWithProviders(<TrackHistory />, {
      initialEntries: ['/tracks?asset_id=asset-1&alert_id=alert-1&alert_time=2026-07-07T08:20:00Z&alert_type=overspeed'],
    })

    await waitFor(() => expect(getAssetTrack).toHaveBeenCalledWith('asset-1', {
      from: '2026-07-07T08:10:00.000Z',
      to: '2026-07-07T08:30:00.000Z',
    }))
    expect(screen.getByText('track_history.alert_review')).toBeInTheDocument()
    expect(screen.getByText(/alert.types.overspeed/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'track_history.back_to_alert' })).toHaveAttribute('href', '/alerts?alert_id=alert-1')
    expect(screen.getByLabelText('track_history.from')).toHaveValue(localInputValue('2026-07-07T08:10:00Z'))
    expect(screen.getByLabelText('track_history.to')).toHaveValue(localInputValue('2026-07-07T08:30:00Z'))
  })
})
