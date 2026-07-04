import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('maplibre-gl', () => ({
  default: {
    Map: vi.fn(() => ({
      addControl: vi.fn(),
      remove: vi.fn(),
      on: vi.fn(),
    })),
    NavigationControl: vi.fn(),
  },
  Map: vi.fn(() => ({
    addControl: vi.fn(),
    remove: vi.fn(),
    on: vi.fn(),
  })),
  NavigationControl: vi.fn(),
}))

vi.mock('../../hooks/useWebSocket', () => ({
  useWebSocket: vi.fn(() => ({ connected: false })),
  useRealtimePositions: vi.fn(() => vi.fn()),
}))

vi.mock('../../api/client', () => ({
  getDevices: vi.fn().mockResolvedValue([]),
  getDeviceLocation: vi.fn(),
}))

vi.mock('maplibre-gl/dist/maplibre-gl.css', () => ({}))

import MapPage from '../../pages/MapPage'

describe('MapPage', () => {
  beforeEach(() => {
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('renders map page container', () => {
    renderWithProviders(<MapPage />)
    expect(screen.getByText('nav.map')).toBeInTheDocument()
  })

  it('renders map container div', () => {
    const { container } = renderWithProviders(<MapPage />)
    expect(container.querySelector('.map-container')).toBeInTheDocument()
  })

  it('shows websocket connection indicator', () => {
    const { container } = renderWithProviders(<MapPage />)
    expect(container.querySelector('.ws-indicator')).toBeTruthy()
  })

  it('displays device count text', () => {
    renderWithProviders(<MapPage />)
    expect(screen.getByText(/devices/)).toBeInTheDocument()
  })
})
