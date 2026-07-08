import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getUnknownDevices: vi.fn(),
  ignoreUnknownDevice: vi.fn().mockResolvedValue(undefined),
  blockUnknownDevice: vi.fn().mockResolvedValue(undefined),
  claimUnknownDevice: vi.fn().mockResolvedValue(undefined),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import UnknownDevices from '../../pages/UnknownDevices'
import {
  blockUnknownDevice,
  claimUnknownDevice,
  getOrganizationScope,
  getUnknownDevices,
  ignoreUnknownDevice,
} from '../../api/client'

const unknownRows = [
  {
    id: 'unknown-1',
    protocol: 'jtt808',
    identity_type: 'terminal_phone',
    raw_value: '013800009999',
    normalized_value: '013800009999',
    status: 'new',
    first_seen_at: '2026-07-07T08:00:00Z',
    last_seen_at: '2026-07-07T08:30:00Z',
    seen_count: 12,
    latest_gateway_id: 'gateway-1',
  },
]

describe('UnknownDevices', () => {
  beforeEach(() => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })
    vi.mocked(getUnknownDevices).mockResolvedValue(unknownRows)
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders unknown device table and status filter', async () => {
    renderWithProviders(<UnknownDevices />)

    expect(screen.getByText('unknown_device.title')).toBeInTheDocument()
    expect(screen.getByLabelText('unknown_device.status_filter')).toBeInTheDocument()
    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    expect(screen.getByText('jtt808')).toBeInTheDocument()
    expect(screen.getByText('terminal_phone')).toBeInTheDocument()
    expect(screen.getByText('12')).toBeInTheDocument()
  })

  it('reloads when status filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />)

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    await user.selectOptions(screen.getByLabelText('unknown_device.status_filter'), 'ignored')

    await waitFor(() => {
      expect(getUnknownDevices).toHaveBeenLastCalledWith({ status: 'ignored' })
    })
  })

  it('can ignore and block an unknown device', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />)

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    await user.click(screen.getByRole('button', { name: 'unknown_device.ignore' }))
    await user.click(screen.getByRole('button', { name: 'unknown_device.block' }))

    expect(ignoreUnknownDevice).toHaveBeenCalledWith('unknown-1')
    expect(blockUnknownDevice).toHaveBeenCalledWith('unknown-1')
  })

  it('can claim an unknown device with a device identity', async () => {
    const user = userEvent.setup()
    renderWithProviders(<UnknownDevices />)

    await waitFor(() => expect(screen.getAllByText('013800009999').length).toBeGreaterThan(0))
    await user.click(screen.getByRole('button', { name: 'unknown_device.claim' }))
    await user.type(screen.getByPlaceholderText('unknown_device.device_id'), 'device-1')
    await user.type(screen.getByPlaceholderText('unknown_device.identity_id'), 'identity-1')
    await user.click(screen.getByRole('button', { name: 'common.save' }))

    expect(claimUnknownDevice).toHaveBeenCalledWith('unknown-1', {
      device_id: 'device-1',
      identity_id: 'identity-1',
    })
  })

  it('shows permission state for non-tenant scope accounts', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [{ scope_type: 'organization', scope_id: 'org-east' }],
      root_organization_ids: ['org-east'],
      organization_ids: ['org-east'],
      organizations: [],
    })

    renderWithProviders(<UnknownDevices />)

    expect(await screen.findByText('scope.permission_denied')).toBeInTheDocument()
    expect(getUnknownDevices).not.toHaveBeenCalled()
  })
})
