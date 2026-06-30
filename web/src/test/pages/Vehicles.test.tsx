import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getVehicles: vi.fn().mockResolvedValue([
    { id: '1', plate: 'ABC-123', brand: 'Toyota', model: 'Camry', color: 'White', fleet_id: 'f1' },
  ]),
  getFleets: vi.fn().mockResolvedValue([
    { id: 'f1', name: 'Fleet A', description: 'Test fleet' },
  ]),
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

describe('Vehicles', () => {
  beforeEach(() => {
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.restoreAllMocks()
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
    expect(screen.getByText('vehicle.brand')).toBeInTheDocument()
    expect(screen.getByText('vehicle.model')).toBeInTheDocument()
  })

  it('renders vehicle rows after loading', async () => {
    renderWithProviders(<Vehicles />)
    expect(await screen.findByText('ABC-123')).toBeInTheDocument()
  })

  it('renders fleet name in vehicle row', async () => {
    renderWithProviders(<Vehicles />)
    await screen.findByText('ABC-123')
    expect(screen.getByText('Fleet A')).toBeInTheDocument()
  })
})