import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Route, Routes } from 'react-router-dom'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getAssetDetail: vi.fn(),
  getDevicesPage: vi.fn(),
  bindDeviceAsset: vi.fn(),
  unbindDeviceAsset: vi.fn(),
  getOrganizationScope: vi.fn(),
  getMapSettings: vi.fn(),
	getDriverAssignmentsPage: vi.fn(),
  getAssetAvailableCommands: vi.fn(),
  getCommandsPage: vi.fn(),
  createAssetCommand: vi.fn(),
  updateVehicle: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import AssetDetail from '../../pages/AssetDetail'
import { bindDeviceAsset, createAssetCommand, getAssetAvailableCommands, getAssetDetail, getCommandsPage, getDevicesPage, getDriverAssignmentsPage, getMapSettings, getOrganizationScope, unbindDeviceAsset, updateVehicle } from '../../api/client'

const assetDetail = {
  asset: {
    id: 'asset-1',
    code: 'VH-001',
    name: 'Shanghai Delivery Van',
    plate_no: '沪A12345',
    org_id: 'org-east',
    org_name: 'East Fleet',
    asset_type: 'vehicle',
    status: 'active',
    lifecycle_status: 'in_service',
    brand: 'Toyota',
    model: 'Hiace',
    color: 'white',
  },
  current_state: {
    asset_id: 'asset-1',
    online_status: 'online',
    motion_status: 'moving',
    last_telemetry_at: '2026-07-07T08:30:00Z',
    position: { type: 'Point', coordinates: [121.4737, 31.2304], coord_system: 'wgs84' },
    display_position: { type: 'Point', coordinates: [121.478, 31.229], coord_system: 'gcj02' },
    speed: 48.5,
    heading: 180,
    ignition: true,
    fuel_level: 72,
    odometer: 12880,
    runtime: {
      freshness_status: 'fresh',
      freshness_reason: 'recent_telemetry',
      latest_telemetry_at: '2026-07-07T08:30:00Z',
      last_received_at: '2026-07-07T08:30:05Z',
      data_age_seconds: 35,
      data_delay_seconds: 5,
      source_device_id: 'device-1',
      source_device_name: 'MDVR-001',
    },
  },
  bound_devices: [
    {
      binding_role: 'primary_tracker',
      status: 'active',
      device: {
        id: 'device-1',
        name: 'MDVR-001',
        device_id: '013800001001',
        model_code: 'demo-mdvr',
        protocol_hint: 'jtt808',
        status: 'online',
        runtime: {
          freshness_status: 'fresh',
          freshness_reason: 'bound_device_current',
          source_device_id: 'device-1',
          source_device_name: 'MDVR-001',
        },
      },
    },
    {
      binding_role: 'video_device',
      status: 'active',
      device: {
        id: 'device-2',
        name: 'Dashcam-002',
        device_id: '013800001002',
        model_code: 'demo-dashcam',
        protocol_hint: 'jtt808',
        status: 'online',
        media_channels: [
          { id: 'channel-1', channel_no: 'CH1', name: 'Front Camera', channel_type: 'front_camera', status: 'active' },
          { id: 'channel-2', channel_no: 'CH2', name: 'Cabin Camera', channel_type: 'cabin_camera', status: 'active' },
        ],
        runtime: {
          freshness_status: 'fresh',
          freshness_reason: 'bound_device_video_context',
          source_device_id: 'device-2',
          source_device_name: 'Dashcam-002',
        },
      },
    },
  ],
  open_alerts: [
    {
      id: 'alert-1',
      type: 'speeding',
      severity: 'warning',
      title: 'Speeding',
      detail: 'Speed over threshold',
      acknowledged: false,
      created_at: '2026-07-07T08:31:00Z',
    },
  ],
}

describe('AssetDetail', () => {
  beforeEach(() => {
    vi.mocked(getAssetDetail).mockResolvedValue(assetDetail)
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: ['org-root'],
      organization_ids: ['org-root', 'org-east'],
      organizations: [
        { id: 'org-root', parent_id: null, code: 'ROOT', name: 'Root Org', type: 'company', path: '/root', status: 'active' },
        { id: 'org-east', parent_id: 'org-root', code: 'EAST', name: 'East Fleet', type: 'fleet', path: '/root/east', status: 'active' },
      ],
    })
    vi.mocked(getMapSettings).mockResolvedValue({
      provider: 'amap',
      tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
      display_coord_system: 'gcj02',
      attribution: 'OpenStreetMap contributors',
      requires_coordinate_correction: true,
    })
    vi.mocked(getDevicesPage).mockResolvedValue({
      items: [{
        id: 'device-3',
        name: 'Spare Tracker',
        device_id: '013800001003',
        model_code: 'demo-jtt808-tracker',
        protocol_hint: 'jtt808',
        status: 'active',
        lifecycle_status: 'installed',
      }],
      pagination: { page: 1, page_size: 100, total: 1, total_pages: 1 },
    })
    vi.mocked(bindDeviceAsset).mockResolvedValue({ id: 'device-3', name: 'Spare Tracker', device_id: '013800001003', status: 'active', bound_asset: { id: 'asset-1', asset_type: 'vehicle', code: 'VH-001', name: 'Shanghai Delivery Van' } })
    vi.mocked(unbindDeviceAsset).mockResolvedValue({ id: 'device-1', name: 'MDVR-001', device_id: '013800001001', status: 'active', bound_asset: null })
	vi.mocked(getDriverAssignmentsPage).mockResolvedValue({ items: [], pagination: { page: 1, page_size: 20, total: 0, total_pages: 0 } })
    vi.mocked(getAssetAvailableCommands).mockResolvedValue([
      { label: 'Request location once', device_id: 'device-1', device_name: 'MDVR-001', device_protocol: 'jtt808', command_type: 'request_location_once' },
      { label: 'Start live video', device_id: 'device-2', device_name: 'Dashcam-002', device_protocol: 'jtt1078', command_type: 'start_live_video' },
      { label: 'Stop live video', device_id: 'device-2', device_name: 'Dashcam-002', device_protocol: 'jtt1078', command_type: 'stop_live_video' },
    ])
    vi.mocked(getCommandsPage).mockResolvedValue({
      items: [],
      pagination: { page: 1, page_size: 5, total: 0, total_pages: 0 },
    })
    vi.mocked(createAssetCommand).mockResolvedValue({ id: 'command-1', command_type: 'start_live_video', asset_id: 'asset-1', device_id: 'device-2', status: 'queued', params: {}, queued_at: '2026-07-07T08:30:00Z', created_at: '2026-07-07T08:30:00Z', updated_at: '2026-07-07T08:30:00Z' })
    vi.mocked(updateVehicle).mockResolvedValue({ id: 'asset-1' })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders asset profile, runtime context, devices, alerts, and quick links', async () => {
    const user = userEvent.setup()
    renderWithProviders(
      <Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>,
      { initialEntries: ['/assets/asset-1'] },
    )

    expect((await screen.findAllByText('Shanghai Delivery Van')).length).toBeGreaterThan(0)
    expect(screen.getAllByText('VH-001').length).toBeGreaterThan(0)
    expect(screen.getByText('East Fleet')).toBeInTheDocument()
    expect(screen.getAllByText('沪A12345').length).toBeGreaterThan(0)
    expect(screen.getAllByText('online').length).toBeGreaterThan(0)
    expect(screen.getByText('48.5 km/h')).toBeInTheDocument()
    // Pages use WGS84 now; the adapter converts for the basemap, so the raw position is shown.
    expect(screen.getByText('121.473700, 31.230400')).toBeInTheDocument()
    expect(screen.getAllByText('fresh').length).toBeGreaterThan(0)
    expect(screen.getByText('recent_telemetry')).toBeInTheDocument()
    expect(screen.getAllByText('MDVR-001').length).toBeGreaterThan(0)
    expect(screen.getByText('35s')).toBeInTheDocument()
    expect(screen.getAllByText('5s').length).toBeGreaterThan(0)
    expect(screen.getAllByText('MDVR-001').length).toBeGreaterThan(0)
    expect(screen.getByText('asset_detail.bound_devices_help')).toBeInTheDocument()
    expect(screen.getByText('primary_tracker')).toBeInTheDocument()
    expect(screen.getByText('video_device')).toBeInTheDocument()
    expect(screen.getAllByText('Dashcam-002').length).toBeGreaterThan(0)
    expect(screen.getByText(/bound_device_current/)).toBeInTheDocument()
    expect(screen.getByText(/bound_device_video_context/)).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'asset_detail.operations' })).toBeInTheDocument()
    expect(screen.getByLabelText('asset_detail.operations_summary')).toBeInTheDocument()
    expect(screen.getByText('asset_detail.multi_device_fusion_principle')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'asset_detail.view_audit_logs' })).toHaveAttribute('href', '/audit-logs?resource_type=asset&resource_id=asset-1')
    expect(screen.getByText('asset_detail.recommend_review_alerts')).toBeInTheDocument()
    expect(screen.getByText('Speeding')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'asset_detail.view_map' })).toHaveAttribute('href', '/map?asset_id=asset-1&organization_id=org-east')
    expect(screen.getByRole('link', { name: 'asset_detail.view_alerts' })).toHaveAttribute('href', '/alerts?asset_id=asset-1')
    expect(screen.getByRole('link', { name: 'asset_detail.view_track' })).toHaveAttribute('href', '/tracks?asset_id=asset-1')
    // location-capable device is selected by default; switch to the live-video device to see its channels
    await user.selectOptions(await screen.findByLabelText('asset_detail.command_device'), 'device-2')
    expect(await screen.findByLabelText('asset_detail.live_video_channel')).toBeInTheDocument()
    expect(screen.getByText('CH2 · Cabin Camera · cabin_camera')).toBeInTheDocument()
  })

  it('shows asset operations recommendations and opens quick actions for incomplete assets', async () => {
    const user = userEvent.setup()
    vi.mocked(getAssetDetail).mockResolvedValue({
      ...assetDetail,
      asset: { ...assetDetail.asset, name: '', plate_no: '' },
      current_state: null,
      bound_devices: [],
      open_alerts: [],
    })

    renderWithProviders(
      <Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>,
      { initialEntries: ['/assets/asset-1'] },
    )

    expect(await screen.findByText('asset_detail.recommend_complete_profile')).toBeInTheDocument()
    expect(screen.getByText('asset_detail.recommend_bind_device')).toBeInTheDocument()
    expect(screen.getByText('asset_detail.recommend_check_telemetry')).toBeInTheDocument()

    await user.click(screen.getAllByRole('button', { name: 'asset_detail.fix_now' })[0])
    expect(screen.getByRole('heading', { name: 'asset_detail.edit_profile' })).toBeInTheDocument()
  })

  it('updates the asset profile from the detail workspace', async () => {
    const user = userEvent.setup()
    renderWithProviders(
      <Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>,
      { initialEntries: ['/assets/asset-1'] },
    )

    await screen.findAllByText('Shanghai Delivery Van')
    await user.click(screen.getAllByRole('button', { name: 'asset_detail.edit_profile' })[0])

    expect(screen.getByText('vehicle.plate_help')).toBeInTheDocument()
    expect(screen.getByText('vehicle.brand_help')).toBeInTheDocument()
    expect(screen.getByText('vehicle.model_help')).toBeInTheDocument()
    expect(screen.getByText('vehicle.color_help')).toBeInTheDocument()
    await user.clear(screen.getByLabelText('vehicle.plate'))
    await user.type(screen.getByLabelText('vehicle.plate'), '沪A9009')
    await user.clear(screen.getByLabelText('vehicle.name'))
    await user.type(screen.getByLabelText('vehicle.name'), 'Airport Van')
    await user.selectOptions(screen.getByLabelText('vehicle.fleet'), 'org-east')
    await user.clear(screen.getByLabelText('vehicle.vin'))
    await user.type(screen.getByLabelText('vehicle.vin'), 'VIN9009')
    await user.selectOptions(screen.getByLabelText('vehicle.brand'), '东风')
    await user.selectOptions(screen.getByLabelText('vehicle.model'), '厢式货车')
    await user.selectOptions(screen.getByLabelText('vehicle.color'), '白色')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    await waitFor(() => expect(updateVehicle).toHaveBeenCalledWith('asset-1', expect.objectContaining({
      plate_no: '沪A9009',
      plate: '沪A9009',
      name: 'Airport Van',
      org_id: 'org-east',
      fleet_id: 'org-east',
      vin: 'VIN9009',
      brand: '东风',
      model: '厢式货车',
      color: '白色',
      status: 'active',
    })))
    await waitFor(() => expect(getAssetDetail).toHaveBeenCalledTimes(2))
  })

  it('binds an unbound device from the asset detail workspace', async () => {
    const user = userEvent.setup()
    renderWithProviders(
      <Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>,
      { initialEntries: ['/assets/asset-1'] },
    )

    await screen.findAllByText('Shanghai Delivery Van')
    await user.click(screen.getByRole('button', { name: 'asset_detail.bind_device' }))

    expect(getDevicesPage).toHaveBeenCalledWith(expect.objectContaining({ binding_state: 'unbound' }))
    await user.selectOptions(screen.getByLabelText('device.name'), 'device-3')
    await user.selectOptions(screen.getByLabelText('asset_detail.binding_role'), 'video_device')
    await user.type(screen.getByLabelText('asset_detail.binding_notes'), 'front camera source')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    await waitFor(() => expect(bindDeviceAsset).toHaveBeenCalledWith('device-3', {
      asset_id: 'asset-1',
      binding_role: 'video_device',
      notes: 'front camera source',
    }))
    await waitFor(() => expect(getAssetDetail).toHaveBeenCalledTimes(2))
  })

  it('unbinds a device from the asset detail workspace', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    renderWithProviders(
      <Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>,
      { initialEntries: ['/assets/asset-1'] },
    )

    await screen.findAllByText('Shanghai Delivery Van')
    await user.click(screen.getAllByRole('button', { name: 'device.unbind' })[0])

    await waitFor(() => expect(unbindDeviceAsset).toHaveBeenCalledWith('device-1'))
    await waitFor(() => expect(getAssetDetail).toHaveBeenCalledTimes(2))
  })

	it('shows current and historical driver context when permissions allow it', async () => {
		localStorage.setItem('user', JSON.stringify({ id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: ['person:read', 'vehicle:read'] }))
		vi.mocked(getDriverAssignmentsPage).mockResolvedValue({ items: [{
			id: 'assignment-1', tenant_id: 'tenant-1', driver_id: 'driver-1', person_id: 'person-1',
			driver_name: 'Zhang Ming', employee_no: 'DRV-001', asset_id: 'asset-1', asset_code: 'VH-001', asset_name: 'Shanghai Delivery Van',
			assignment_type: 'primary', status: 'current', effective_from: '2026-07-05T00:00:00Z', effective_to: null,
			created_at: '2026-07-05T00:00:00Z', updated_at: '2026-07-05T00:00:00Z',
		}], pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 } })
		renderWithProviders(<Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>, { initialEntries: ['/assets/asset-1'] })

		expect(await screen.findByText('assignment.current_driver')).toBeInTheDocument()
		expect(screen.getAllByRole('link', { name: 'Zhang Ming' })[0]).toHaveAttribute('href', '/drivers?driver_id=driver-1')
		expect(screen.getAllByText('Zhang Ming').length).toBeGreaterThan(0)
		expect(getDriverAssignmentsPage).toHaveBeenCalledWith(expect.objectContaining({ asset_id: 'asset-1' }))
	})

	it('does not request driver context without person read permission', async () => {
		renderWithProviders(<Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>, { initialEntries: ['/assets/asset-1'] })
		await screen.findAllByText('Shanghai Delivery Van')
		expect(getDriverAssignmentsPage).not.toHaveBeenCalled()
		expect(screen.queryByText('assignment.current_driver')).not.toBeInTheDocument()
	})

  it('defaults the command device to the one that supports location commands and hints where live video lives', async () => {
    const user = userEvent.setup()
    renderWithProviders(
      <Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>,
      { initialEntries: ['/assets/asset-1'] },
    )

    await screen.findAllByText('Shanghai Delivery Van')
    const deviceSelect = await screen.findByLabelText('asset_detail.command_device')
    await waitFor(() => expect(deviceSelect).toHaveValue('device-1'))
    expect(screen.getByRole('button', { name: 'asset_detail.request_location_once' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'asset_detail.start_live_video' })).toBeDisabled()
    // start + stop live video are both unavailable on the selected device and point to the other device
    expect(screen.getAllByText('asset_detail.command_unavailable_other_device')).toHaveLength(2)

    await user.click(screen.getByRole('button', { name: 'asset_detail.request_location_once' }))
    await waitFor(() => expect(createAssetCommand).toHaveBeenCalledWith('asset-1', expect.objectContaining({
      command_type: 'request_location_once',
      device_id: 'device-1',
    })))
  })

  it('sends live video commands with the selected registered media channel', async () => {
    const user = userEvent.setup()
    renderWithProviders(
      <Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>,
      { initialEntries: ['/assets/asset-1'] },
    )

    await screen.findAllByText('Shanghai Delivery Van')
    await user.selectOptions(await screen.findByLabelText('asset_detail.command_device'), 'device-2')
    await screen.findByText('CH2 · Cabin Camera · cabin_camera')
    await user.selectOptions(screen.getByLabelText('asset_detail.live_video_channel'), 'CH2')
    await user.click(screen.getByRole('button', { name: 'asset_detail.start_live_video' }))

    await waitFor(() => expect(createAssetCommand).toHaveBeenCalledWith('asset-1', {
      command_type: 'start_live_video',
      device_id: 'device-2',
      params: { channel_id: 2, channel_no: 'CH2', av_type: 2, stream_type: 0 },
    }))
  })
})
