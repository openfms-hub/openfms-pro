import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getVehicles: vi.fn(),
  getFleets: vi.fn(),
  createVehicle: vi.fn().mockResolvedValue(undefined),
  updateVehicle: vi.fn().mockResolvedValue(undefined),
  deleteVehicle: vi.fn().mockResolvedValue(undefined),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Vehicles from '../../pages/Vehicles'
import { getFleets, getVehicles } from '../../api/client'

const vehicleRows = [
  { id: '1', code: 'VH-001', name: '沪A12345', plate_no: '沪A12345', model: 'Camry', fleet_id: 'f1', status: 'active', lifecycle_status: 'in_service' },
]
const fleetRows = [
  { id: 'f1', code: 'east', name: 'Fleet A', path: 'east', type: 'fleet' as const, status: 'active' },
]

describe('Vehicles', () => {
  beforeEach(() => {
    vi.mocked(getVehicles).mockResolvedValue(vehicleRows)
    vi.mocked(getFleets).mockResolvedValue(fleetRows)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders vehicle title', () => {
    renderWithProviders(<Vehicles />)
    expect(screen.getByText('vehicle.title')).toBeInTheDocument()
  })

  it('renders create button', () => {
    renderWithProviders(<Vehicles />)
    expect(screen.getByText('vehicle.create')).toBeInTheDocument()
  })

  it('renders vehicle table headers', async () => {
    renderWithProviders(<Vehicles />)
    expect(await screen.findByText('vehicle.plate')).toBeInTheDocument()
    expect(screen.getByText('vehicle.name')).toBeInTheDocument()
    expect(screen.getByText('vehicle.model')).toBeInTheDocument()
    expect(screen.getByText('vehicle.status')).toBeInTheDocument()
  })

  it('renders vehicle rows after loading', async () => {
    renderWithProviders(<Vehicles />)
    expect(await screen.findAllByText('沪A12345')).toHaveLength(2)
    expect(screen.getByText('Camry')).toBeInTheDocument()
    expect(screen.getByText('active')).toBeInTheDocument()
  })

  it('renders fleet name in vehicle row', async () => {
    renderWithProviders(<Vehicles />)
    await screen.findAllByText('沪A12345')
    expect(screen.getByText('Fleet A')).toBeInTheDocument()
  })

  it('links vehicle rows to asset detail pages', async () => {
    renderWithProviders(<Vehicles />)
    const assetLinks = await screen.findAllByRole('link', { name: '沪A12345' })
    expect(assetLinks[0]).toHaveAttribute('href', '/assets/1')
  })
})
