import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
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
import { getDevices } from '../../api/client'

const deviceRows = [
  { id: '1', name: 'Test Device', device_id: 'DEV001', phone: '123456789', protocol: 'JT/T808', status: 'online', vehicle_id: null },
]

describe('Devices', () => {
  beforeEach(() => {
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
    expect(screen.getByText('device.device_id')).toBeInTheDocument()
    expect(screen.getByText('device.status')).toBeInTheDocument()
  })

  it('renders device rows after loading', async () => {
    renderWithProviders(<Devices />)
    expect(await screen.findByText('DEV001')).toBeInTheDocument()
  })

  it('renders pagination controls', async () => {
    renderWithProviders(<Devices />)
    await screen.findByText('device.name')
    expect(screen.getAllByText(/common.page/).length).toBeGreaterThan(0)
  })
})
