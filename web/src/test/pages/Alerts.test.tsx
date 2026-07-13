import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAlertsPage: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Alerts from '../../pages/Alerts'
import { getAlertsPage, getOrganizationScope } from '../../api/client'

const alertRows = [
  {
    id: '1',
    type: 'overspeed',
    severity: 'warning',
    status: 'active',
    title: 'Overspeed',
    detail: 'Speed 150km/h',
    acknowledged: false,
    ts: '2026-01-01T00:00:00Z',
    triggered_at: '2026-01-01T00:00:00Z',
    last_seen_at: '2026-01-01T00:01:00Z',
    created_at: '2026-01-01T00:00:00Z',
    asset_name: '沪A1002',
    device_name: 'MDVR-1002',
  },
]

describe('Alerts', () => {
  beforeEach(() => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: ['org-1'],
      organizations: [
        { id: 'org-1', code: 'sh', name: 'Shanghai Fleet', type: 'fleet', path: '/sh', status: 'active' },
      ],
    })
    vi.mocked(getAlertsPage).mockResolvedValue({
      items: alertRows,
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders alert resource workspace filters and pagination', async () => {
    renderWithProviders(<Alerts />)

    expect(await screen.findByText('alert.workspace_title')).toBeInTheDocument()
    expect(screen.getByLabelText('common.search')).toBeInTheDocument()
    expect(screen.getByLabelText('scope.organization_filter')).toBeInTheDocument()
    expect(screen.getByLabelText('alert.status_filter')).toBeInTheDocument()
    expect(screen.getByLabelText('alert.severity_filter')).toBeInTheDocument()
    expect(screen.getByLabelText('alert.type_filter')).toBeInTheDocument()
    expect(await screen.findByText('Overspeed')).toBeInTheDocument()
    expect(screen.getByRole('navigation', { name: 'Resource pagination' })).toBeInTheDocument()
  })

  it('resets page when status filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Alerts />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getAlertsPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))
    await user.selectOptions(screen.getByLabelText('alert.status_filter'), 'active')

    await waitFor(() => expect(getAlertsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 1,
      status: 'active',
    })))
  })

  it('does not load alert rows when account has no business scope', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })

    renderWithProviders(<Alerts />)

    expect(await screen.findByText('scope.no_scope')).toBeInTheDocument()
    expect(getAlertsPage).not.toHaveBeenCalled()
  })
})
