import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { renderWithProviders } from '../utils'

const maplibreMocks = vi.hoisted(() => {
  let latestPositionsCallback: ((positions: any[]) => void) | null = null
  let currentMapContainer: HTMLElement | null = null
  const mapMock = {
    addControl: vi.fn(),
    remove: vi.fn(),
    on: vi.fn((_event: string, handler: () => void) => handler()),
    fitBounds: vi.fn(),
  }
  const markerElements: HTMLElement[] = []
  const createMarkerMock = (element: HTMLElement) => {
    const markerMock = {
      setLngLat: vi.fn(() => markerMock),
      addTo: vi.fn(() => {
        currentMapContainer?.appendChild(element)
        return markerMock
      }),
      setPopup: vi.fn(() => markerMock),
      togglePopup: vi.fn(() => markerMock),
      remove: vi.fn(),
      getElement: vi.fn(() => element),
    }
    return markerMock
  }
  const popupMock = {
    setLngLat: vi.fn(() => popupMock),
    setHTML: vi.fn(() => popupMock),
    addTo: vi.fn(() => popupMock),
    remove: vi.fn(),
  }
  const boundsMock = {
    extend: vi.fn(() => boundsMock),
    isEmpty: vi.fn(() => false),
  }

  return {
    mapMock,
    markerElements,
    popupMock,
    boundsMock,
    Map: vi.fn(({ container }: { container: HTMLElement }) => {
      currentMapContainer = container
      return mapMock
    }),
    NavigationControl: vi.fn(),
    Marker: vi.fn(({ element }: { element: HTMLElement }) => {
      markerElements.push(element)
      return createMarkerMock(element)
    }),
    Popup: vi.fn(() => popupMock),
    LngLatBounds: vi.fn(() => boundsMock),
    getLatestPositionsCallback: () => latestPositionsCallback,
    setLatestPositionsCallback: (callback: ((positions: any[]) => void) | null) => {
      latestPositionsCallback = callback
    },
  }
})

vi.mock('maplibre-gl', () => ({
  default: {
    Map: maplibreMocks.Map,
    NavigationControl: maplibreMocks.NavigationControl,
    Marker: maplibreMocks.Marker,
    Popup: maplibreMocks.Popup,
    LngLatBounds: maplibreMocks.LngLatBounds,
  },
  Map: maplibreMocks.Map,
  NavigationControl: maplibreMocks.NavigationControl,
  Marker: maplibreMocks.Marker,
  Popup: maplibreMocks.Popup,
  LngLatBounds: maplibreMocks.LngLatBounds,
}))

vi.mock('../../hooks/useWebSocket', () => ({
  useWebSocket: vi.fn(() => ({ connected: false })),
  useRealtimePositions: vi.fn((callback: (positions: any[]) => void) => {
    maplibreMocks.setLatestPositionsCallback(callback)
    // Mirror the real hook's parsing of `location` messages so tests can push raw telemetry through the page handler.
    return vi.fn((msg: { type: string; data?: any }) => {
      if (msg.type !== 'location' || !msg.data) return
      const raw = msg.data
      const latitude = raw.latitude ?? raw.Latitude
      const longitude = raw.longitude ?? raw.Longitude
      const deviceID = raw.device_id ?? raw.DeviceID
      if (!deviceID || latitude == null || longitude == null) return
      callback([{
        device_id: deviceID,
        asset_id: raw.asset_id ?? raw.AssetID,
        latitude,
        longitude,
        speed: raw.speed ?? raw.Speed ?? 0,
        heading: raw.heading ?? raw.Heading ?? 0,
        ts: raw.ts ?? raw.Ts ?? new Date().toISOString(),
        status: raw.status ?? 'online',
      }])
    })
  }),
}))

vi.mock('../../api/client', () => ({
  getAssetMarkerRules: vi.fn().mockResolvedValue([
    { id: 'rule-alert', asset_type: 'vehicle', state_key: 'alert_active', icon_key: 'vehicle', color: '#dc2626', priority: 10, label: 'Active alert', description: '', enabled: true },
    { id: 'rule-moving', asset_type: 'vehicle', state_key: 'online_moving', icon_key: 'vehicle', color: '#16a34a', priority: 40, label: 'Moving', description: '', enabled: true },
    { id: 'rule-stopped', asset_type: 'vehicle', state_key: 'online_stopped', icon_key: 'vehicle', color: '#2563eb', priority: 50, label: 'Stopped', description: '', enabled: true },
    { id: 'rule-offline', asset_type: 'vehicle', state_key: 'offline', icon_key: 'vehicle', color: '#64748b', priority: 30, label: 'Offline', description: '', enabled: true },
    { id: 'rule-stale', asset_type: 'vehicle', state_key: 'stale', icon_key: 'vehicle', color: '#f59e0b', priority: 20, label: 'Data stale', description: '', enabled: true },
    { id: 'rule-unknown', asset_type: 'vehicle', state_key: 'unknown', icon_key: 'vehicle', color: '#475569', priority: 60, label: 'Unknown', description: '', enabled: true },
  ]),
  getOrganizationScope: vi.fn().mockResolvedValue({
    tenant_id: 'tenant-1',
    has_tenant_scope: true,
    direct_scopes: [],
    root_organization_ids: [],
    organization_ids: [],
    organizations: [],
  }),
  getAssetsPage: vi.fn().mockResolvedValue({
    items: [],
    pagination: { page: 1, page_size: 200, total_items: 0, total_pages: 0 },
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
import { getAssetMarkerRules, getAssetsPage, getDeviceLocation, getDevices, getMapSettings, getOrganizationScope } from '../../api/client'
import { useWebSocket } from '../../hooks/useWebSocket'

describe('MapPage', () => {
  beforeEach(() => {
    maplibreMocks.markerElements.splice(0)
    maplibreMocks.popupMock.setHTML.mockClear()
    maplibreMocks.boundsMock.extend.mockClear()
    maplibreMocks.mapMock.fitBounds.mockClear()
    maplibreMocks.Marker.mockClear()
    maplibreMocks.setLatestPositionsCallback(null)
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
    vi.mocked(getAssetMarkerRules).mockResolvedValue([
      { id: 'rule-alert', asset_type: 'vehicle', state_key: 'alert_active', icon_key: 'vehicle', color: '#dc2626', priority: 10, label: 'Active alert', description: '', enabled: true },
      { id: 'rule-moving', asset_type: 'vehicle', state_key: 'online_moving', icon_key: 'vehicle', color: '#16a34a', priority: 40, label: 'Moving', description: '', enabled: true },
      { id: 'rule-stopped', asset_type: 'vehicle', state_key: 'online_stopped', icon_key: 'vehicle', color: '#2563eb', priority: 50, label: 'Stopped', description: '', enabled: true },
      { id: 'rule-offline', asset_type: 'vehicle', state_key: 'offline', icon_key: 'vehicle', color: '#64748b', priority: 30, label: 'Offline', description: '', enabled: true },
      { id: 'rule-stale', asset_type: 'vehicle', state_key: 'stale', icon_key: 'vehicle', color: '#f59e0b', priority: 20, label: 'Data stale', description: '', enabled: true },
      { id: 'rule-unknown', asset_type: 'vehicle', state_key: 'unknown', icon_key: 'vehicle', color: '#475569', priority: 60, label: 'Unknown', description: '', enabled: true },
    ] as any)
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [],
      pagination: { page: 1, page_size: 200, total_items: 0, total_pages: 0 },
    })
    vi.mocked(getDevices).mockResolvedValue([])
    vi.mocked(getDeviceLocation).mockResolvedValue({
      device_id: 'device-1',
      asset_id: 'asset-1',
      ts: '2026-07-07T08:30:00Z',
      latitude: 31.2304,
      longitude: 121.4737,
      speed: 48.5,
      heading: 180,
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

  it('does not show the legacy map status summary', () => {
    const { container } = renderWithProviders(<MapPage />)
    expect(container.querySelector('.map-status')).not.toBeInTheDocument()
    expect(container.querySelector('.ws-indicator')).not.toBeInTheDocument()
    expect(screen.queryByText('map.position_count')).not.toBeInTheDocument()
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

  it('renders asset list, keeps marker popups, and focuses requested asset bounds', async () => {
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [
        { id: 'asset-1', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002', open_alert_count: 1 },
        { id: 'asset-4', asset_type: 'vehicle', code: '沪A1004', name: '沪A1004' },
      ],
      pagination: { page: 1, page_size: 200, total_items: 2, total_pages: 1 },
    })
    vi.mocked(getDevices).mockResolvedValue([
      {
        id: 'device-1',
        name: 'MDVR-001',
        device_id: '013800001001',
        status: 'online',
        bound_asset: { id: 'asset-1', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      },
      { id: 'device-2', name: 'MDVR-002', device_id: '013800001002', status: 'online' },
      {
        id: 'device-3',
        name: 'Wireless GPS Backup',
        device_id: '013800001003',
        status: 'online',
        bound_asset: { id: 'asset-1', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      },
    ])
    vi.mocked(getDeviceLocation)
      .mockResolvedValueOnce({
        device_id: 'device-1',
        asset_id: 'asset-1',
        ts: '2026-07-07T08:30:00Z',
        latitude: 31.2304,
        longitude: 121.4737,
        speed: 48.5,
        heading: 180,
      })
      .mockResolvedValueOnce({
        device_id: 'device-2',
        asset_id: 'asset-2',
        ts: '2026-07-07T08:31:00Z',
        latitude: 30.2741,
        longitude: 120.1551,
        speed: 32,
        heading: 90,
      })
      .mockResolvedValueOnce({
        device_id: 'device-3',
        asset_id: 'asset-1',
        ts: '2026-07-07T08:32:00Z',
        latitude: 31.2305,
        longitude: 121.4738,
        speed: 47,
        heading: 181,
      })

    renderWithProviders(<MapPage />, { initialEntries: ['/map?asset_id=asset-1'] })

    await waitFor(() => expect(maplibreMocks.Marker).toHaveBeenCalledTimes(1))
    expect(maplibreMocks.markerElements[0]).toHaveClass('asset-marker')
    expect(maplibreMocks.markerElements[0].dataset.assetType).toBe('vehicle')
    expect(maplibreMocks.markerElements[0].dataset.status).toBe('alert_active')
    expect(maplibreMocks.markerElements[0].textContent).toBe('V')
    fireEvent.click(maplibreMocks.markerElements[0])

    expect(await screen.findByLabelText('map.asset_list')).toBeInTheDocument()
    expect(screen.queryByLabelText('map.asset_panel')).not.toBeInTheDocument()
    expect(screen.getAllByText('沪A1002').length).toBeGreaterThan(0)
    expect(screen.getAllByRole('button', { name: /沪A1002/ })).toHaveLength(1)
    expect(screen.queryByText('MDVR-001')).not.toBeInTheDocument()
    expect(screen.queryByText('Wireless GPS Backup')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: /沪A1004/ })).toBeInTheDocument()
    expect(screen.getAllByText('map.no_position').length).toBeGreaterThan(1)
    expect(screen.queryByText('map.device_summary')).not.toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'nav.alerts' })).not.toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'nav.devices' })).not.toBeInTheDocument()
    expect(maplibreMocks.popupMock.setHTML).toHaveBeenCalledWith(expect.stringContaining('/assets/asset-1'))
    expect(maplibreMocks.popupMock.setHTML).toHaveBeenCalledWith(expect.stringContaining('/tracks?asset_id=asset-1'))
    expect(maplibreMocks.popupMock.setHTML).toHaveBeenCalledWith(expect.stringContaining('/alerts?asset_id=asset-1'))
    expect(maplibreMocks.popupMock.setHTML).toHaveBeenCalledWith(expect.stringContaining('map.asset_info'))
    expect(maplibreMocks.popupMock.setHTML).toHaveBeenCalledWith(expect.stringContaining('沪A1002'))
    expect(maplibreMocks.popupMock.setHTML).toHaveBeenCalledWith(expect.stringContaining('Wireless GPS Backup'))
    expect(maplibreMocks.popupMock.setHTML).toHaveBeenCalledWith(expect.stringContaining('map.speed'))
    expect(maplibreMocks.popupMock.setHTML).toHaveBeenCalledWith(expect.stringContaining('map.status'))
    expect(maplibreMocks.boundsMock.extend).toHaveBeenCalledTimes(1)
    expect(maplibreMocks.boundsMock.extend).toHaveBeenCalledWith([121.4738, 31.2305])
    expect(maplibreMocks.mapMock.fitBounds).toHaveBeenCalled()

    maplibreMocks.mapMock.fitBounds.mockClear()
    fireEvent.click(screen.getByRole('button', { name: /沪A1002/ }))
    expect(maplibreMocks.mapMock.fitBounds).toHaveBeenCalled()
    expect(maplibreMocks.Marker.mock.results[0].value.togglePopup).toHaveBeenCalled()
    expect(screen.getAllByText(/map.last_seen/).length).toBeGreaterThan(0)

    fireEvent.change(screen.getByLabelText('map.search_assets'), { target: { value: 'not-found' } })
    expect(screen.getByText('map.no_assets')).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('map.search_assets'), { target: { value: 'MDVR-001' } })
    expect(screen.getByRole('button', { name: /沪A1002/ })).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('map.search_assets'), { target: { value: '沪A1002' } })
    expect(screen.getByRole('button', { name: /沪A1002/ })).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('map.status_filter'), { target: { value: 'offline' } })
    expect(screen.getByText('map.no_assets')).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('map.status_filter'), { target: { value: 'alert' } })
    expect(screen.getByRole('button', { name: /沪A1002/ })).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('map.search_assets'), { target: { value: '' } })
    fireEvent.change(screen.getByLabelText('map.status_filter'), { target: { value: 'no_position' } })
    expect(screen.getByRole('button', { name: /沪A1004/ })).toBeInTheDocument()
    maplibreMocks.mapMock.fitBounds.mockClear()
    fireEvent.click(screen.getByRole('button', { name: 'map.clear_focus' }))
    expect(maplibreMocks.mapMock.fitBounds).toHaveBeenCalled()
  })

  it('filters map devices from the organization tree side panel', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'fleet-1'],
      organizations: [
        { id: 'org-root', parent_id: null, code: 'ROOT', name: 'Root Org', type: 'company', path: '/root', status: 'active' },
        { id: 'fleet-1', parent_id: 'org-root', code: 'FLT-A', name: 'Fleet A', type: 'fleet', path: '/root/fleet-a', status: 'active' },
      ],
    })
    vi.mocked(getDevices).mockResolvedValue([])

    renderWithProviders(<MapPage />)

    expect(await screen.findByLabelText('scope.dock_panel')).toBeInTheDocument()
    fireEvent.click(await screen.findByText('Fleet A'))

    await waitFor(() => expect(getDevices).toHaveBeenLastCalledWith(expect.objectContaining({
      organization_id: 'fleet-1',
    })))
  })

  it('requests parent organization scope and keeps child assets unique in the map list', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'fleet-1'],
      organizations: [
        { id: 'org-root', parent_id: null, code: 'ROOT', name: 'Root Org', type: 'company', path: '/root', status: 'active' },
        { id: 'fleet-1', parent_id: 'org-root', code: 'FLT-A', name: 'Fleet A', type: 'fleet', path: '/root/fleet-a', status: 'active' },
      ],
    })
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [
        { id: 'asset-child', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002', organization_id: 'fleet-1' },
      ],
      pagination: { page: 1, page_size: 200, total_items: 1, total_pages: 1 },
    })
    vi.mocked(getDevices).mockResolvedValue([
      {
        id: 'device-child',
        name: 'Primary Tracker',
        device_id: '013800001002',
        status: 'online',
        bound_asset: { id: 'asset-child', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      },
      {
        id: 'device-child-backup',
        name: 'Backup Tracker',
        device_id: '013800001003',
        status: 'online',
        bound_asset: { id: 'asset-child', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      },
    ])
    vi.mocked(getDeviceLocation).mockResolvedValue({
      device_id: 'device-child',
      asset_id: 'asset-child',
      ts: '2026-07-07T08:31:00Z',
      latitude: 31.2304,
      longitude: 121.4737,
      speed: 32,
      heading: 90,
    })

    renderWithProviders(<MapPage />, { initialEntries: ['/map?organization_id=org-root'] })

    await waitFor(() => expect(getAssetsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      organization_id: 'org-root',
    })))
    expect(getDevices).toHaveBeenLastCalledWith(expect.objectContaining({
      organization_id: 'org-root',
    }))
    expect(await screen.findAllByRole('button', { name: /沪A1002/ })).toHaveLength(1)
    await waitFor(() => expect(maplibreMocks.Marker).toHaveBeenCalledTimes(1))
  })

  it('uses asset current state as map marker fallback when device location is unavailable', async () => {
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [
        {
          id: 'asset-e2e',
          asset_type: 'vehicle',
          code: 'VEH-0CDA81D19F4C',
          name: 'E2E-ASG-811459-2',
          online_status: 'online',
          motion_status: 'moving',
          last_telemetry_at: '2026-07-18T13:23:43Z',
          current_state: {
            asset_id: 'asset-e2e',
            last_telemetry_at: '2026-07-18T13:23:43Z',
            position: { type: 'Point', coordinates: [121.415, 31.2005], coord_system: 'wgs84' },
            display_position: null,
            speed: 28,
            heading: 90,
            online_status: 'online',
            motion_status: 'moving',
            current_device_id: null,
            updated_at: '2026-07-18T13:23:43Z',
          },
        },
      ],
      pagination: { page: 1, page_size: 200, total_items: 1, total_pages: 1 },
    })
    vi.mocked(getDevices).mockResolvedValue([])

    renderWithProviders(<MapPage />)

    await waitFor(() => expect(maplibreMocks.Marker).toHaveBeenCalledTimes(1))
    expect(screen.getByRole('button', { name: /E2E-ASG-811459-2/ })).toBeInTheDocument()
    expect(maplibreMocks.boundsMock.extend).toHaveBeenCalledWith([121.415, 31.2005])

    maplibreMocks.mapMock.fitBounds.mockClear()
    fireEvent.click(screen.getByRole('button', { name: /E2E-ASG-811459-2/ }))
    expect(maplibreMocks.mapMock.fitBounds).toHaveBeenCalled()
  })

  it('clears stale page organization filters after the global scope changes', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [{ scope_type: 'organization', scope_id: 'org-root' }],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'fleet-1'],
      organizations: [
        { id: 'org-root', parent_id: null, code: 'ROOT', name: 'Root Org', type: 'company', path: '/root', status: 'active' },
        { id: 'fleet-1', parent_id: 'org-root', code: 'FLT-A', name: 'Fleet A', type: 'fleet', path: '/root/fleet-a', status: 'active' },
      ],
    })
    vi.mocked(getDevices).mockResolvedValue([])

    const { container } = renderWithProviders(<MapPage />, { initialEntries: ['/map?organization_id=stale-org'] })

    expect(container.querySelector('.map-container')).toBeInTheDocument()
    await waitFor(() => expect(getDevices).toHaveBeenLastCalledWith(expect.objectContaining({
      organization_id: 'org-root',
    })))
    expect(screen.queryByText('scope.out_of_scope')).not.toBeInTheDocument()
  })

  it('refits to the focused asset when it appears after a temporary fallback fit', async () => {
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [
        { id: 'asset-1', asset_type: 'vehicle', code: '沪A1001', name: '沪A1001' },
        { id: 'asset-2', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      ],
      pagination: { page: 1, page_size: 200, total_items: 2, total_pages: 1 },
    })
    vi.mocked(getDevices).mockResolvedValue([
      {
        id: 'device-2',
        name: 'MDVR-002',
        device_id: '013800001002',
        status: 'online',
        bound_asset: { id: 'asset-2', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      },
    ])
    vi.mocked(getDeviceLocation).mockResolvedValue({
      device_id: 'device-2',
      asset_id: 'asset-2',
      ts: '2026-07-07T08:31:00Z',
      latitude: 30.2741,
      longitude: 120.1551,
      speed: 32,
      heading: 90,
    })

    renderWithProviders(<MapPage />, { initialEntries: ['/map?asset_id=asset-1'] })

    await waitFor(() => expect(maplibreMocks.mapMock.fitBounds).toHaveBeenCalledTimes(1))
    expect(maplibreMocks.boundsMock.extend).toHaveBeenLastCalledWith([120.1551, 30.2741])

    act(() => {
      maplibreMocks.getLatestPositionsCallback()?.([
        {
          device_id: 'device-1',
          asset_id: 'asset-1',
          latitude: 31.2304,
          longitude: 121.4737,
          position: { type: 'Point', coordinates: [121.4737, 31.2304], coord_system: 'wgs84' },
          speed: 48.5,
          heading: 180,
          ts: '2026-07-07T08:32:00Z',
          status: 'online',
        },
      ])
    })

    await waitFor(() => expect(maplibreMocks.mapMock.fitBounds).toHaveBeenCalledTimes(2))
    expect(maplibreMocks.boundsMock.extend).toHaveBeenLastCalledWith([121.4737, 31.2304])
  })

  it('does not draw or fit an out-of-range device location', async () => {
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [{ id: 'asset-1', asset_type: 'vehicle', code: 'VH-1', name: 'Vehicle 1' }],
      pagination: { page: 1, page_size: 200, total_items: 1, total_pages: 1 },
    })
    vi.mocked(getDevices).mockResolvedValue([{
      id: 'device-1', name: 'Device 1', device_id: '013800001001', status: 'online',
      bound_asset: { id: 'asset-1', asset_type: 'vehicle', code: 'VH-1', name: 'Vehicle 1' },
    }])
    vi.mocked(getDeviceLocation).mockResolvedValue({
      device_id: 'device-1', asset_id: 'asset-1', ts: '2026-07-07T08:30:00Z',
      latitude: 31.2304, longitude: 4220.98, speed: 48.5, heading: 180,
    })
    renderWithProviders(<MapPage />)
    await waitFor(() => expect(getDeviceLocation).toHaveBeenCalled())
    await waitFor(() => expect(maplibreMocks.Map).toHaveBeenCalled())
    expect(maplibreMocks.boundsMock.extend).not.toHaveBeenCalledWith([4220.98, 31.2304])
    expect(maplibreMocks.Marker).not.toHaveBeenCalled()
  })

  it('draws websocket telemetry that carries no asset_id and keeps REST-loaded markers', async () => {
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [
        { id: 'asset-1', asset_type: 'vehicle', code: '沪A1001', name: '沪A1001' },
        { id: 'asset-2', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      ],
      pagination: { page: 1, page_size: 200, total: 2, total_pages: 1 },
    })
    vi.mocked(getDevices).mockResolvedValue([
      {
        id: 'device-1',
        name: 'Terminal-1001',
        device_id: '013800001001',
        status: 'online',
        latest_telemetry_at: null,
        bound_asset: { id: 'asset-1', asset_type: 'vehicle', code: '沪A1001', name: '沪A1001' },
      },
      {
        id: 'device-2',
        name: 'Terminal-1002',
        device_id: '013800001002',
        status: 'online',
        latest_telemetry_at: '2026-07-07T08:31:00Z',
        bound_asset: { id: 'asset-2', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      },
    ])
    vi.mocked(getDeviceLocation).mockResolvedValue({
      device_id: 'device-2',
      asset_id: 'asset-2',
      ts: '2026-07-07T08:31:00Z',
      latitude: 30.2741,
      longitude: 120.1551,
      speed: 32,
      heading: 90,
    })

    renderWithProviders(<MapPage />)
    await waitFor(() => expect(maplibreMocks.Marker).toHaveBeenCalledTimes(1))

    // Gateway telemetry is raw NormalizedTelemetry keyed by the zero-padded protocol id, with no asset_id.
    const calls = vi.mocked(useWebSocket).mock.calls
    const onMessage = calls[calls.length - 1][0] as (msg: { type: string; data: any }) => void
    act(() => {
      onMessage({
        type: 'location',
        data: { device_id: '13800001001', latitude: 31.2304, longitude: 121.4737, speed: 20, heading: 10, ts: '2026-07-07T08:40:00Z' },
      })
    })

    await waitFor(() => expect(maplibreMocks.Marker).toHaveBeenCalledTimes(2))
    expect(maplibreMocks.markerElements.map(el => el.dataset.markerKey).sort()).toEqual(['asset-1', 'asset-2'])
  })

  it('skips /location for devices that never reported telemetry', async () => {
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [
        { id: 'asset-1', asset_type: 'vehicle', code: '沪A1001', name: '沪A1001' },
        { id: 'asset-2', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      ],
      pagination: { page: 1, page_size: 200, total_items: 2, total_pages: 1 },
    })
    vi.mocked(getDevices).mockResolvedValue([
      {
        id: 'device-1',
        name: 'MDVR-001',
        device_id: '013800001001',
        status: 'online',
        latest_telemetry_at: null,
        bound_asset: { id: 'asset-1', asset_type: 'vehicle', code: '沪A1001', name: '沪A1001' },
      },
      {
        id: 'device-2',
        name: 'MDVR-002',
        device_id: '013800001002',
        status: 'online',
        latest_telemetry_at: '2026-07-07T08:31:00Z',
        bound_asset: { id: 'asset-2', asset_type: 'vehicle', code: '沪A1002', name: '沪A1002' },
      },
    ])
    vi.mocked(getDeviceLocation).mockResolvedValue({
      device_id: 'device-2',
      asset_id: 'asset-2',
      ts: '2026-07-07T08:31:00Z',
      latitude: 30.2741,
      longitude: 120.1551,
      speed: 32,
      heading: 90,
    })

    renderWithProviders(<MapPage />)

    await waitFor(() => expect(getDeviceLocation).toHaveBeenCalledWith('device-2'))
    expect(getDeviceLocation).not.toHaveBeenCalledWith('device-1')
    expect(getDeviceLocation).toHaveBeenCalledTimes(1)
  })

  it('requests map settings but not marker rules without dictionary:read', async () => {
    renderWithProviders(<MapPage />)

    await waitFor(() => expect(getDevices).toHaveBeenCalled())
    await waitFor(() => expect(getMapSettings).toHaveBeenCalledTimes(1))
    expect(getAssetMarkerRules).not.toHaveBeenCalled()
  })

  it('keeps marker rules working when map settings fail', async () => {
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: ['dictionary:read'],
    }))
    vi.mocked(getMapSettings).mockRejectedValueOnce(new Error('boom'))

    renderWithProviders(<MapPage />)

    await waitFor(() => expect(getMapSettings).toHaveBeenCalledTimes(1))
    await waitFor(() => expect(getAssetMarkerRules).toHaveBeenCalledTimes(1))
  })

  it('requests map settings and marker rules when dictionary:read is granted', async () => {
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: ['dictionary:read'],
    }))

    renderWithProviders(<MapPage />)

    await waitFor(() => expect(getMapSettings).toHaveBeenCalledTimes(1))
    expect(getAssetMarkerRules).toHaveBeenCalledTimes(1)
  })
})
