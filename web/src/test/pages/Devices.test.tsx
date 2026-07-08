import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getDevices: vi.fn(),
  deleteDevice: vi.fn().mockResolvedValue(undefined),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Devices from '../../pages/Devices'
import { getDevices, getOrganizationScope } from '../../api/client'

const deviceRows = [
  {
    id: '1',
    name: 'MDVR-001',
    device_id: 'DEV001',
    model_code: 'demo-mdvr',
    device_type: 'mdvr',
    protocol_hint: 'jtt808',
    status: 'active',
    bound_asset: { id: 'a1', asset_type: 'vehicle', code: 'VH-001', name: '沪A12345' },
  },
]

describe('Devices', () => {
  beforeEach(() => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })
    vi.mocked(getDevices).mockResolvedValue(deviceRows)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders device title', () => {
    renderWithProviders(<Devices />)
    expect(screen.getByText('device.title')).toBeInTheDocument()
  })

  it('renders search input', () => {
    renderWithProviders(<Devices />)
    expect(screen.getByPlaceholderText('device.search')).toBeInTheDocument()
  })

  it('renders device table headers', async () => {
    renderWithProviders(<Devices />)
    expect(await screen.findByText('device.name')).toBeInTheDocument()
    expect(screen.getByText('device.model')).toBeInTheDocument()
    expect(screen.getByText('device.type')).toBeInTheDocument()
    expect(screen.getByText('device.protocol')).toBeInTheDocument()
    expect(screen.getByText('device.status')).toBeInTheDocument()
  })

  it('renders device rows after loading', async () => {
    renderWithProviders(<Devices />)
    expect(await screen.findByText('MDVR-001')).toBeInTheDocument()
    expect(screen.getByText('demo-mdvr')).toBeInTheDocument()
    expect(screen.getByText('mdvr')).toBeInTheDocument()
    expect(screen.getByText('jtt808')).toBeInTheDocument()
    expect(screen.getByText('沪A12345')).toBeInTheDocument()
  })

  it('renders pagination controls', async () => {
    renderWithProviders(<Devices />)
    await screen.findByText('device.name')
    expect(screen.getAllByText(/common.page/).length).toBeGreaterThan(0)
  })

  it('links device rows to device detail pages', async () => {
    renderWithProviders(<Devices />)
    const deviceLink = await screen.findByRole('link', { name: 'MDVR-001' })
    expect(deviceLink).toHaveAttribute('href', '/devices/1')
  })
})
