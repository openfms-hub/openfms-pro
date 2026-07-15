import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getDriversPage: vi.fn(),
  getDriver: vi.fn(),
  createDriver: vi.fn(),
  updateDriver: vi.fn(),
  disableDriver: vi.fn(),
  enableDriver: vi.fn(),
  suspendDriver: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Drivers from '../../pages/Drivers'
import { createDriver, getDriver, getDriversPage, getOrganizationScope } from '../../api/client'

const driver = {
  id: 'driver-1', person_id: 'person-1', tenant_id: 'tenant-1', org_id: 'org-east', org_name: 'East Fleet',
  name: 'Zhang Ming', phone: '13900001001', email: 'zhang@example.com', employee_no: 'DRV-001',
  person_status: 'active' as const, driver_status: 'active' as const, license_no: 'LIC-001', license_class: 'b2',
  license_expiry: '2030-12-31', license_status: 'valid' as const, active_assignment_count: 1,
  current_assets: [{ assignment_id: 'assignment-1', asset_id: 'asset-1', asset_code: 'VEH-001', asset_name: '沪A1001', assignment_type: 'primary' as const, effective_from: '2026-07-05T00:00:00Z', effective_to: null }],
  created_at: '2026-07-01T00:00:00Z', updated_at: '2026-07-15T00:00:00Z',
}

const tenantScope = {
  tenant_id: 'tenant-1', has_tenant_scope: true, direct_scopes: [], root_organization_ids: ['org-root'],
  organization_ids: ['org-root', 'org-east'], organizations: [
    { id: 'org-root', parent_id: null, code: 'ROOT', name: 'Root', type: 'company', path: '/root', status: 'active' },
    { id: 'org-east', parent_id: 'org-root', code: 'EAST', name: 'East Fleet', type: 'fleet', path: '/root/east', status: 'active' },
  ],
}

describe('Drivers', () => {
  beforeEach(() => {
    localStorage.removeItem('openfms.active_organization_scope')
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({ id: 'account-1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: ['person:read', 'person:write'] }))
    vi.mocked(getOrganizationScope).mockResolvedValue(tenantScope)
    vi.mocked(getDriversPage).mockResolvedValue({ items: [driver], pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 } })
    vi.mocked(getDriver).mockResolvedValue(driver)
    vi.mocked(createDriver).mockResolvedValue(driver)
  })

  afterEach(() => vi.clearAllMocks())

  it('renders the standard workspace and sends list filters', async () => {
    renderWithProviders(<Drivers />)
    expect(await screen.findByText('Zhang Ming')).toBeInTheDocument()
    expect(screen.getByText('driver.title')).toBeInTheDocument()
    expect(screen.getByText('DRV-001')).toBeInTheDocument()
    expect(getDriversPage).toHaveBeenCalledWith(expect.objectContaining({ page: 1, page_size: 20, sort: 'name:asc' }))

    fireEvent.change(screen.getByLabelText('driver.license_status'), { target: { value: 'expired' } })
    await waitFor(() => expect(getDriversPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, license_status: 'expired' })))
  })

  it('keeps the page organization filter within the active global scope', async () => {
    localStorage.setItem('openfms.active_organization_scope', JSON.stringify({ kind: 'organization', organization_id: 'org-east' }))
    renderWithProviders(<Drivers />)
    await screen.findByText('Zhang Ming')
    expect(getDriversPage).toHaveBeenLastCalledWith(expect.objectContaining({ organization_id: 'org-east' }))
  })

  it('opens the detail drawer with current asset assignment', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Drivers />)
    await user.click(await screen.findByRole('button', { name: 'driver.inspect' }))
    expect(await screen.findByText('沪A1001')).toBeInTheDocument()
    expect(screen.getByText(/driver.assignment_types.primary/)).toBeInTheDocument()
    expect(getDriver).toHaveBeenCalledWith('driver-1')
  })

  it('creates a driver with the editable aggregate fields', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Drivers />)
    await user.click(await screen.findByRole('button', { name: 'driver.create' }))
    await user.type(screen.getByLabelText('driver.name'), 'New Driver')
    await user.type(screen.getByLabelText('driver.employee_no'), 'DRV-002')
    await user.selectOptions(screen.getByLabelText('driver.organization'), 'org-east')
    await user.type(screen.getByLabelText('driver.license_no'), 'LIC-002')
    fireEvent.change(screen.getByLabelText('driver.license_expiry'), { target: { value: '2031-06-30' } })
    await user.click(screen.getByRole('button', { name: 'common.save' }))
    await waitFor(() => expect(createDriver).toHaveBeenCalledWith(expect.objectContaining({ name: 'New Driver', employee_no: 'DRV-002', org_id: 'org-east', license_no: 'LIC-002', license_expiry: '2031-06-30' })))
  })

  it('shows organization-scoped read access without write controls', async () => {
    localStorage.setItem('user', JSON.stringify({ id: 'account-1', username: 'operator', display_name: 'Operator', roles: ['operator'], permissions: ['person:read'] }))
    vi.mocked(getOrganizationScope).mockResolvedValue({ ...tenantScope, has_tenant_scope: false, direct_scopes: [{ scope_type: 'organization', scope_id: 'org-east' }], root_organization_ids: ['org-east'], organization_ids: ['org-east'], organizations: [tenantScope.organizations[1]] })
    renderWithProviders(<Drivers />)
    expect(await screen.findByText('Zhang Ming')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'driver.create' })).not.toBeInTheDocument()
    expect(getDriversPage).toHaveBeenCalledWith(expect.objectContaining({ organization_id: 'org-east' }))
  })
})
