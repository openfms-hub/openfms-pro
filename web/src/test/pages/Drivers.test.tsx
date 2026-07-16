import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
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
	getDriverAssignmentsPage: vi.fn(),
	getAssetsPage: vi.fn(),
	createDriverAssignment: vi.fn(),
	endDriverAssignment: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Drivers from '../../pages/Drivers'
import { createDriver, createDriverAssignment, endDriverAssignment, getAssetsPage, getDriver, getDriverAssignmentsPage, getDriversPage, getOrganizationScope } from '../../api/client'

const driver = {
  id: 'driver-1', person_id: 'person-1', tenant_id: 'tenant-1', org_id: 'org-east', org_name: 'East Fleet',
  name: 'Zhang Ming', phone: '13900001001', email: 'zhang@example.com', employee_no: 'DRV-001',
  person_status: 'active' as const, driver_status: 'active' as const, license_no: 'LIC-001', license_class: 'b2',
  license_expiry: '2030-12-31', license_status: 'valid' as const, active_assignment_count: 1,
  current_assets: [{ assignment_id: 'assignment-1', asset_id: 'asset-1', asset_code: 'VEH-001', asset_name: '沪A1001', assignment_type: 'primary' as const, effective_from: '2026-07-05T00:00:00Z', effective_to: null }],
  created_at: '2026-07-01T00:00:00Z', updated_at: '2026-07-15T00:00:00Z',
}

const assignment = {
  id: 'assignment-1', tenant_id: 'tenant-1', driver_id: 'driver-1', person_id: 'person-1',
  driver_name: 'Zhang Ming', employee_no: 'DRV-001', driver_org_id: 'org-east', driver_org_name: 'East Fleet',
  asset_id: 'asset-1', asset_code: 'VEH-001', asset_name: '沪A1001', asset_org_id: 'org-east', asset_org_name: 'East Fleet',
  assignment_type: 'primary' as const, status: 'current' as const, effective_from: '2026-07-05T00:00:00Z', effective_to: null,
  created_at: '2026-07-05T00:00:00Z', updated_at: '2026-07-05T00:00:00Z',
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
    localStorage.removeItem('openfms.organization_tree_dock')
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({ id: 'account-1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: ['person:read', 'person:write', 'vehicle:read', 'vehicle:write'] }))
    vi.mocked(getOrganizationScope).mockResolvedValue(tenantScope)
    vi.mocked(getDriversPage).mockResolvedValue({ items: [driver], pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 } })
    vi.mocked(getDriver).mockResolvedValue(driver)
    vi.mocked(createDriver).mockResolvedValue(driver)
	vi.mocked(getDriverAssignmentsPage).mockResolvedValue({ items: [assignment], pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 } })
	vi.mocked(getAssetsPage).mockResolvedValue({ items: [
		{ id: 'asset-1', code: 'VEH-001', name: '沪A1001', status: 'active', lifecycle_status: 'operating' },
		{ id: 'asset-2', code: 'VEH-002', name: '沪A1002', status: 'active', lifecycle_status: 'operating' },
	], pagination: { page: 1, page_size: 100, total: 2, total_pages: 1 } })
	vi.mocked(createDriverAssignment).mockResolvedValue(assignment)
	vi.mocked(endDriverAssignment).mockResolvedValue({ ...assignment, status: 'ended', effective_to: '2026-07-15T00:00:00Z' })
  })

  afterEach(() => { vi.clearAllMocks(); vi.restoreAllMocks() })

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

  it('filters drivers from the page organization tree filter', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Drivers />)

    await screen.findByText('Zhang Ming')
    await user.click(screen.getByRole('button', { name: 'scope.organization_filter' }))
    await user.click(within(screen.getByRole('dialog', { name: 'scope.organization_filter' })).getByText('East Fleet'))

    await waitFor(() => expect(getDriversPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 1,
      organization_id: 'org-east',
    })))
  })

  it('filters drivers from the docked organization tree panel', async () => {
    const user = userEvent.setup()
    localStorage.setItem('openfms.organization_tree_dock', 'left')

    renderWithProviders(<Drivers />)

    const panel = await screen.findByLabelText('scope.dock_panel')
    expect(panel).toHaveClass('dock-left')
    await user.click(within(panel).getByText('East Fleet'))

    await waitFor(() => expect(getDriversPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 1,
      organization_id: 'org-east',
    })))
  })

  it('opens the detail drawer with current asset assignment', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Drivers />)
    await user.click(await screen.findByRole('button', { name: 'driver.inspect' }))
    expect((await screen.findAllByText('沪A1001')).length).toBeGreaterThanOrEqual(2)
    expect(screen.getAllByText(/assignment.types.primary/).length).toBeGreaterThan(0)
    expect(getDriver).toHaveBeenCalledWith('driver-1')
    expect(getDriverAssignmentsPage).toHaveBeenCalledWith(expect.objectContaining({ driver_id: 'driver-1' }))
    expect(screen.getAllByRole('link', { name: '沪A1001' })[0]).toHaveAttribute('href', '/assets/asset-1')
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

	it('opens an exact driver URL context automatically', async () => {
		renderWithProviders(<Drivers />, { initialEntries: ['/drivers?driver_id=driver-1'] })
		expect(await screen.findByText('assignment.history')).toBeInTheDocument()
		expect(getDriversPage).toHaveBeenCalledWith(expect.objectContaining({ driver_id: 'driver-1' }))
		expect(getDriver).toHaveBeenCalledWith('driver-1')
	})

	it('creates and ends an assignment with both write permissions', async () => {
		const user = userEvent.setup()
		renderWithProviders(<Drivers />)
		await user.click(await screen.findByRole('button', { name: 'driver.inspect' }))
		await user.click(await screen.findByRole('button', { name: 'assignment.create' }))
		const dialog = screen.getByRole('dialog', { name: 'assignment.create' })
		expect(screen.getByLabelText('assignment.asset')).toHaveValue('asset-2')
		await user.selectOptions(screen.getByLabelText('assignment.type'), 'temporary')
		fireEvent.change(screen.getByLabelText('assignment.effective_from'), { target: { value: '2030-01-01T08:00' } })
		fireEvent.change(screen.getByLabelText('assignment.effective_to'), { target: { value: '2030-01-01T18:00' } })
		await user.click(dialog.querySelector('button[type="submit"]')!)
		await waitFor(() => expect(createDriverAssignment).toHaveBeenCalledWith(expect.objectContaining({ driver_id: 'driver-1', asset_id: 'asset-2', assignment_type: 'temporary' })))

		vi.spyOn(window, 'confirm').mockReturnValue(true)
		await user.click(await screen.findByRole('button', { name: 'assignment.end' }))
		await waitFor(() => expect(endDriverAssignment).toHaveBeenCalledWith('assignment-1'))
	})
})
