import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getFleets: vi.fn(),
  createFleet: vi.fn().mockResolvedValue(undefined),
  updateFleet: vi.fn().mockResolvedValue(undefined),
  deleteFleet: vi.fn().mockResolvedValue(undefined),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Fleets from '../../pages/Fleets'
import { getFleets } from '../../api/client'

const fleetRows = [
  { id: '1', name: 'Fleet A', description: 'Test fleet' },
]

describe('Fleets', () => {
  beforeEach(() => {
    vi.mocked(getFleets).mockResolvedValue(fleetRows)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders fleet title', () => {
    renderWithProviders(<Fleets />)
    expect(screen.getByText('fleet.title')).toBeInTheDocument()
  })

  it('renders create button', () => {
    renderWithProviders(<Fleets />)
    expect(screen.getByText('fleet.create')).toBeInTheDocument()
  })

  it('renders fleet table headers', async () => {
    renderWithProviders(<Fleets />)
    expect(await screen.findByText('fleet.name')).toBeInTheDocument()
    expect(screen.getByText('fleet.description')).toBeInTheDocument()
  })

  it('renders fleet rows after loading', async () => {
    renderWithProviders(<Fleets />)
    expect(await screen.findByText('Fleet A')).toBeInTheDocument()
  })

  it('renders fleet description', async () => {
    renderWithProviders(<Fleets />)
    await screen.findByText('Fleet A')
    expect(screen.getByText('Test fleet')).toBeInTheDocument()
  })
})
