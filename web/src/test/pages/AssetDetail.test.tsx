import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { Route, Routes } from 'react-router-dom'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getAssetDetail: vi.fn(),
  getMapSettings: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import AssetDetail from '../../pages/AssetDetail'
import { getAssetDetail, getMapSettings } from '../../api/client'

const assetDetail = {
  asset: {
    id: 'asset-1',
    code: 'VH-001',
    name: 'Shanghai Delivery Van',
    plate_no: '沪A12345',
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
    vi.clearAllMocks()
  })

  it('renders asset profile, runtime context, devices, alerts, and quick links', async () => {
    renderWithProviders(
      <Routes><Route path="/assets/:id" element={<AssetDetail />} /></Routes>,
      { initialEntries: ['/assets/asset-1'] },
    )

    expect(await screen.findByText('Shanghai Delivery Van')).toBeInTheDocument()
    expect(screen.getByText('VH-001')).toBeInTheDocument()
    expect(screen.getAllByText('沪A12345').length).toBeGreaterThan(0)
    expect(screen.getAllByText('online').length).toBeGreaterThan(0)
    expect(screen.getByText('48.5 km/h')).toBeInTheDocument()
    expect(screen.getByText('121.478000, 31.229000')).toBeInTheDocument()
    expect(screen.getAllByText('fresh').length).toBeGreaterThan(0)
    expect(screen.getByText('recent_telemetry')).toBeInTheDocument()
    expect(screen.getAllByText('MDVR-001').length).toBeGreaterThan(0)
    expect(screen.getByText('35s')).toBeInTheDocument()
    expect(screen.getByText('5s')).toBeInTheDocument()
    expect(screen.getAllByText('MDVR-001').length).toBeGreaterThan(0)
    expect(screen.getByText('primary_tracker')).toBeInTheDocument()
    expect(screen.getByText(/bound_device_current/)).toBeInTheDocument()
    expect(screen.getByText('Speeding')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'asset_detail.view_map' })).toHaveAttribute('href', '/?asset_id=asset-1')
    expect(screen.getByRole('link', { name: 'asset_detail.view_alerts' })).toHaveAttribute('href', '/alerts?asset_id=asset-1')
    expect(screen.getByRole('link', { name: 'asset_detail.view_track' })).toHaveAttribute('href', '/tracks?asset_id=asset-1')
  })
})
