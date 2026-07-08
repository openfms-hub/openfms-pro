import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAlerts: vi.fn(),
  acknowledgeAlert: vi.fn().mockResolvedValue(undefined),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Alerts from '../../pages/Alerts'
import { getAlerts, getOrganizationScope } from '../../api/client'

const alertRows = [
  { id: '1', type: 'overspeed', severity: 'warning', status: 'active', title: 'Overspeed', detail: 'Speed 150km/h', acknowledged: false, ts: '2026-01-01T00:00:00Z', created_at: '2026-01-01T00:00:00Z' },
]

describe('Alerts', () => {
  beforeEach(() => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })
    vi.mocked(getAlerts).mockResolvedValue(alertRows)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders alert title', () => {
    renderWithProviders(<Alerts />)
    expect(screen.getByText('alert.title')).toBeInTheDocument()
  })

  it('renders filter dropdown', () => {
    renderWithProviders(<Alerts />)
    expect(screen.getByText('common.filter')).toBeInTheDocument()
  })

  it('renders alert table headers', async () => {
    renderWithProviders(<Alerts />)
    expect(await screen.findByText('alert.type')).toBeInTheDocument()
    expect(screen.getByText('alert.status')).toBeInTheDocument()
    expect(screen.getByText('alert.severity')).toBeInTheDocument()
    expect(screen.getByText('alert.title_text')).toBeInTheDocument()
  })

  it('renders alert rows with details', async () => {
    renderWithProviders(<Alerts />)
    expect(await screen.findByText('Overspeed')).toBeInTheDocument()
    expect(screen.getByText('active')).toBeInTheDocument()
  })

  it('renders acknowledge button for unacknowledged alerts', async () => {
    renderWithProviders(<Alerts />)
    await screen.findByText('alert.type')
    expect(screen.getAllByText('alert.acknowledge')).toHaveLength(2)
  })
})
