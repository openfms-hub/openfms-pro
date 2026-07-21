import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import { Route, Routes } from 'react-router-dom'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  bindDeviceAsset: vi.fn(),
  createDeviceComponent: vi.fn(),
  createDeviceIdentity: vi.fn(),
  createDeviceMediaChannel: vi.fn(),
  getDevice: vi.fn(),
  getDeviceModels: vi.fn(),
  getAssetsPage: vi.fn(),
  getDeviceLocation: vi.fn(),
  updateDevice: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import DeviceDetail from '../../pages/DeviceDetail'
import { createDeviceComponent, createDeviceMediaChannel, getAssetsPage, getDevice, getDeviceLocation, getDeviceModels } from '../../api/client'

const deviceModels = [
  {
    id: 'model-mdvr',
    vendor: { id: 'vendor-demo', code: 'demo', name: 'Demo Devices', status: 'active' },
    model_code: 'demo-mdvr',
    name: 'Demo MDVR',
    device_type: 'mdvr',
    supported_protocols: ['jtt808', 'jtt1078'],
    capabilities: { media: { video: true, channels: 4 }, sensors: ['fuel'], commands: ['position_query', 'start_video_stream'] },
    status: 'active',
  },
]

const device = {
  id: 'device-1',
  name: 'MDVR-001',
  device_id: '013800001001',
  model_code: 'demo-mdvr',
  device_type: 'mdvr',
  protocol_hint: 'jtt808',
  status: 'online',
  lifecycle_status: 'in_service',
  identities: [
    {
      id: 'identity-1',
      protocol: 'jtt808',
      identity_type: 'terminal_phone',
      raw_value: '013800001001',
      normalized_value: '013800001001',
      status: 'active',
    },
  ],
  components: [
    {
      id: 'component-1',
      component_type: 'camera',
      channel_no: '1',
      name: 'Front Camera',
      semantic_type: 'front_view',
      status: 'active',
    },
    {
      id: 'component-2',
      component_type: 'sensor',
      name: 'Fuel Sensor',
      semantic_type: 'fuel_level',
      unit: '%',
      status: 'active',
    },
  ],
  media_channels: [
    {
      id: 'channel-1',
      channel_no: 'CH1',
      name: 'Front Camera',
      channel_type: 'front_camera',
      status: 'active',
      component_id: 'component-1',
      component_name: 'Front Camera Component',
    },
    {
      id: 'channel-2',
      channel_no: 'CH2',
      name: 'Cabin Camera',
      channel_type: 'cabin_camera',
      status: 'inactive',
      component_id: 'component-2',
      component_name: 'Cabin Camera Component',
    },
  ],
  bound_asset: {
    id: 'asset-1',
    asset_type: 'vehicle',
    code: 'VH-001',
    name: '沪A12345',
  },
  latest_telemetry: {
    device_id: 'device-1',
    asset_id: 'asset-1',
    ts: '2026-07-07T08:30:00Z',
    latitude: 31.2304,
    longitude: 121.4737,
    speed: 36.2,
    heading: 90,
    ignition: true,
    fuel_level: 65,
  },
  runtime: {
    freshness_status: 'fresh',
    freshness_reason: 'latest_device_telemetry',
    latest_telemetry_at: '2026-07-07T08:30:00Z',
    last_received_at: '2026-07-07T08:30:03Z',
    data_age_seconds: 42,
    data_delay_seconds: 3,
    source_device_id: 'device-1',
    source_device_name: 'MDVR-001',
  },
}

const latestTelemetry = {
  device_id: 'device-1',
  asset_id: 'asset-1',
  ts: '2026-07-07T08:30:00Z',
  latitude: 31.2304,
  longitude: 121.4737,
  speed: 36.2,
  heading: 90,
  ignition: true,
  fuel_level: 65,
}

describe('DeviceDetail', () => {
  beforeEach(() => {
    vi.mocked(getDevice).mockResolvedValue(device)
    vi.mocked(getDeviceLocation).mockResolvedValue(latestTelemetry)
    vi.mocked(getDeviceModels).mockResolvedValue(deviceModels)
    vi.mocked(getAssetsPage).mockResolvedValue({
      items: [],
      pagination: { page: 1, page_size: 100, total: 0, total_pages: 0 },
    })
    vi.mocked(createDeviceComponent).mockResolvedValue({
      id: 'component-new',
      component_type: 'media_channel',
      channel_no: 'CH3',
      name: 'Rear Camera',
      semantic_type: 'rear_camera',
      status: 'active',
    })
    vi.mocked(createDeviceMediaChannel).mockResolvedValue({
      id: 'channel-new',
      channel_no: 'CH3',
      name: 'Rear Camera',
      channel_type: 'rear_camera',
      status: 'active',
    })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('uses embedded latest telemetry and renders runtime plus bound asset quick links', async () => {
    renderWithProviders(
      <Routes><Route path="/devices/:id" element={<DeviceDetail />} /></Routes>,
      { initialEntries: ['/devices/device-1'] },
    )

    expect((await screen.findAllByText('MDVR-001')).length).toBeGreaterThan(0)
    expect(screen.getAllByText('demo-mdvr').length).toBeGreaterThan(0)
    expect(screen.getAllByText('jtt808').length).toBeGreaterThan(0)
    expect(screen.getAllByText('013800001001').length).toBeGreaterThan(0)
    expect(screen.getByText('terminal_phone')).toBeInTheDocument()
    expect(screen.getAllByText('Front Camera').length).toBeGreaterThan(0)
    expect(screen.getByText('Fuel Sensor')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '沪A12345' })).toHaveAttribute('href', '/assets/asset-1')
    expect(screen.getAllByRole('link', { name: 'device_detail.view_map' })[0]).toHaveAttribute('href', '/map?asset_id=asset-1')
    expect(screen.getAllByRole('link', { name: 'device_detail.view_track' })[0]).toHaveAttribute('href', '/tracks?asset_id=asset-1')
    expect(screen.getByRole('heading', { name: 'device_detail.operations' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'device_detail.model_capabilities' })).toBeInTheDocument()
    expect(screen.getAllByText('device.capabilities.video_live').length).toBeGreaterThan(0)
    expect(screen.getAllByText('device.capabilities.media_channels').length).toBeGreaterThan(0)
    expect(screen.getAllByText('capability_readiness.ready').length).toBeGreaterThan(0)
    expect(screen.getByRole('link', { name: 'device_detail.view_audit_logs' })).toHaveAttribute('href', '/audit-logs?resource_type=device&resource_id=device-1')
    expect(screen.getByText('device_detail.recommend_ready')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'device_detail.ingestion_governance' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'device_detail.review_ingestion_diagnostics' })).toHaveAttribute('href', '/ingestion-diagnostics?keyword=013800001001')
    expect(screen.getByText('36.2 km/h')).toBeInTheDocument()
    expect(screen.getByText('121.473700, 31.230400')).toBeInTheDocument()
    expect(screen.getByText('fresh')).toBeInTheDocument()
    expect(screen.getByText('latest_device_telemetry')).toBeInTheDocument()
    expect(screen.getByText('42s')).toBeInTheDocument()
    expect(screen.getByText('3s')).toBeInTheDocument()
    expect(getDeviceLocation).not.toHaveBeenCalled()
  })

  it('falls back to device location when embedded latest telemetry is absent', async () => {
    vi.mocked(getDevice).mockResolvedValue({
      ...device,
      latest_telemetry: null,
    })
    vi.mocked(getDeviceLocation).mockResolvedValue({
      ...latestTelemetry,
      speed: 27.4,
      longitude: 121.5001,
      latitude: 31.2002,
    })

    renderWithProviders(
      <Routes><Route path="/devices/:id" element={<DeviceDetail />} /></Routes>,
      { initialEntries: ['/devices/device-1'] },
    )

    expect(await screen.findByText('27.4 km/h')).toBeInTheDocument()
    expect(screen.getByText('121.500100, 31.200200')).toBeInTheDocument()
    expect(getDeviceLocation).toHaveBeenCalledWith('device-1')
  })

  it('renders media channels as dedicated device context', async () => {
    renderWithProviders(
      <Routes><Route path="/devices/:id" element={<DeviceDetail />} /></Routes>,
      { initialEntries: ['/devices/device-1'] },
    )

    expect(await screen.findByRole('heading', { name: 'device_detail.media_channels' })).toBeInTheDocument()
    expect(screen.getByText('CH1')).toBeInTheDocument()
    expect(screen.getByText('CH2')).toBeInTheDocument()
    expect(screen.getByText('front_camera')).toBeInTheDocument()
    expect(screen.getByText('cabin_camera')).toBeInTheDocument()
    expect(screen.getByText('Cabin Camera')).toBeInTheDocument()
    expect(screen.getByText('inactive')).toBeInTheDocument()
  })

  it('renders an explicit empty state when the device has no media channels', async () => {
    vi.mocked(getDevice).mockResolvedValue({ ...device, media_channels: [] })

    renderWithProviders(
      <Routes><Route path="/devices/:id" element={<DeviceDetail />} /></Routes>,
      { initialEntries: ['/devices/device-1'] },
    )

    expect(await screen.findByRole('heading', { name: 'device_detail.media_channels' })).toBeInTheDocument()
    expect(screen.getByText('device_detail.no_media_channels')).toBeInTheDocument()
  })

  it('shows operations recommendations for incomplete device governance context', async () => {
    const user = userEvent.setup()
    vi.mocked(getDevice).mockResolvedValue({
      ...device,
      bound_asset: null,
      identities: [],
      components: [],
      latest_telemetry: null,
      runtime: null,
    })
    vi.mocked(getDeviceLocation).mockResolvedValue(null)

    renderWithProviders(
      <Routes><Route path="/devices/:id" element={<DeviceDetail />} /></Routes>,
      { initialEntries: ['/devices/device-1'] },
    )

    expect(await screen.findByText('device_detail.recommend_bind_asset')).toBeInTheDocument()
    expect(screen.getByText('device_detail.recommend_add_identity')).toBeInTheDocument()
    expect(screen.getByText('device_detail.recommend_add_component')).toBeInTheDocument()
    expect(screen.getByText('device_detail.recommend_check_telemetry')).toBeInTheDocument()

    await user.click(screen.getAllByRole('button', { name: 'device_detail.fix_now' })[1])
    expect(screen.getByRole('heading', { name: 'device_detail.add_identity' })).toBeInTheDocument()
  })

  it('creates a device component from the detail page', async () => {
    const user = userEvent.setup()
    renderWithProviders(
      <Routes><Route path="/devices/:id" element={<DeviceDetail />} /></Routes>,
      { initialEntries: ['/devices/device-1'] },
    )

    await user.click(await screen.findByRole('button', { name: 'device_detail.add_component' }))
    await user.clear(screen.getByLabelText('device_detail.channel'))
    await user.type(screen.getByLabelText('device_detail.channel'), 'CH3')
    await user.clear(screen.getByLabelText('device_detail.component_name'))
    await user.type(screen.getByLabelText('device_detail.component_name'), 'Rear Camera')
    await user.clear(screen.getByLabelText('device_detail.semantic_type'))
    await user.type(screen.getByLabelText('device_detail.semantic_type'), 'rear_camera')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    await waitFor(() => expect(createDeviceComponent).toHaveBeenCalledWith('device-1', expect.objectContaining({
      component_type: 'media_channel',
      channel_no: 'CH3',
      name: 'Rear Camera',
      semantic_type: 'rear_camera',
    })))
    expect(getDevice).toHaveBeenCalledTimes(2)
  })

  it('creates a media channel from the detail page', async () => {
    const user = userEvent.setup()
    renderWithProviders(
      <Routes><Route path="/devices/:id" element={<DeviceDetail />} /></Routes>,
      { initialEntries: ['/devices/device-1'] },
    )

    await user.click(await screen.findByRole('button', { name: 'device_detail.add_media_channel' }))
    await user.clear(screen.getByLabelText('device_detail.channel'))
    await user.type(screen.getByLabelText('device_detail.channel'), 'CH3')
    await user.clear(screen.getByLabelText('device_detail.channel_name'))
    await user.type(screen.getByLabelText('device_detail.channel_name'), 'Rear Camera')
    await user.selectOptions(screen.getByLabelText('device_detail.channel_type'), 'rear_camera')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    await waitFor(() => expect(createDeviceMediaChannel).toHaveBeenCalledWith('device-1', expect.objectContaining({
      channel_no: 'CH3',
      name: 'Rear Camera',
      channel_type: 'rear_camera',
      status: 'active',
    })))
    expect(getDevice).toHaveBeenCalledTimes(2)
  })
})
