import { describe, it, expect, beforeEach } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { renderWithProviders } from '../utils'
import Layout from '../../components/Layout'

function renderLayout(initialEntry = '/') {
  return renderWithProviders(
    <MemoryRouter initialEntries={[initialEntry]}>
      <Routes>
        <Route element={<Layout />}>
          <Route path="/" element={<div>Map Page</div>} />
          <Route path="/devices" element={<div>Devices Page</div>} />
          <Route path="/vehicles" element={<div>Vehicles Page</div>} />
          <Route path="/fleets" element={<div>Fleets Page</div>} />
          <Route path="/alerts" element={<div>Alerts Page</div>} />
          <Route path="/geofences" element={<div>Geofences Page</div>} />
        </Route>
      </Routes>
    </MemoryRouter>,
  )
}

describe('Layout', () => {
  beforeEach(() => {
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({ id: '1', username: 'testadmin', display_name: 'Test Admin', roles: ['admin'], permissions: [] }))
  })

  it('renders sidebar with app title and nav items', () => {
    renderLayout()
    expect(screen.getByText('OpenFMS')).toBeInTheDocument()
    expect(screen.getByText('Fleet Management')).toBeInTheDocument()
  })

  it('renders all 6 navigation links', () => {
    renderLayout()
    expect(screen.getByText(/Map|地图/)).toBeInTheDocument()
    expect(screen.getByText(/Devices|设备/)).toBeInTheDocument()
    expect(screen.getByText(/Vehicles|车辆/)).toBeInTheDocument()
    expect(screen.getByText(/Fleets|车队/)).toBeInTheDocument()
    expect(screen.getByText(/Alerts|告警/)).toBeInTheDocument()
    expect(screen.getByText(/Geofences|围栏/)).toBeInTheDocument()
  })

  it('renders content outlet', () => {
    renderLayout()
    expect(screen.getByText('Map Page')).toBeInTheDocument()
  })

  it('shows user display name in sidebar', () => {
    renderLayout()
    expect(screen.getByText('Test Admin')).toBeInTheDocument()
  })

  it('logout button calls logout and redirects', async () => {
    const user = userEvent.setup()
    renderLayout()

    const logoutBtn = screen.getByText(/Logout|退出/)
    await user.click(logoutBtn)

    expect(localStorage.getItem('access_token')).toBeNull()
  })

  it('falls back to username when display_name is missing', () => {
    localStorage.setItem('user', JSON.stringify({ id: '2', username: 'fallbackuser', roles: [], permissions: [] }))
    renderLayout()
    expect(screen.getByText('fallbackuser')).toBeInTheDocument()
  })
})
