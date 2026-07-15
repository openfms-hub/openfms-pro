import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAlertRules: vi.fn(),
  getAlertRulesPage: vi.fn(),
  createAlertRule: vi.fn(),
  updateAlertRule: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import AlertRules from '../../pages/AlertRules'
import { createAlertRule, getAlertRules, getAlertRulesPage, getOrganizationScope, updateAlertRule } from '../../api/client'

const rules = [
  {
    id: 'rule-1',
    code: 'overspeed_default',
    name: 'Default Overspeed',
    type: 'overspeed',
    severity: 'warning',
    enabled: true,
    condition: { speed_kph_gt: 120 },
    dedup_window_seconds: 300,
    created_at: '2026-07-07T08:00:00Z',
    updated_at: '2026-07-07T08:00:00Z',
  },
]

describe('AlertRules', () => {
  beforeEach(() => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: true,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })
    vi.mocked(getAlertRules).mockResolvedValue(rules)
    vi.mocked(getAlertRulesPage).mockResolvedValue({
      items: rules,
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
    vi.mocked(createAlertRule).mockResolvedValue({ ...rules[0], id: 'rule-2', name: 'Door Open Rule', enabled: false })
    vi.mocked(updateAlertRule).mockResolvedValue({ ...rules[0], name: 'Updated Overspeed', enabled: false })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders alert rule table and can toggle enabled state', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AlertRules />)

    expect(screen.getByText('alert_rule.title')).toBeInTheDocument()
    await waitFor(() => expect(screen.getByText('Default Overspeed')).toBeInTheDocument())
    expect(screen.getByText('overspeed')).toBeInTheDocument()
    expect(screen.getByText('warning')).toBeInTheDocument()
    expect(screen.getByText(/"speed_kph_gt": 120/)).toBeInTheDocument()

    await user.click(screen.getByRole('checkbox', { name: 'alert_rule.enabled' }))

    expect(updateAlertRule).toHaveBeenCalledWith('rule-1', expect.objectContaining({
      name: 'Default Overspeed',
      type: 'overspeed',
      severity: 'warning',
      enabled: false,
      condition: { speed_kph_gt: 120 },
    }))
  })

  it('loads alert rules with standard workspace query params', async () => {
    renderWithProviders(<AlertRules />, { initialEntries: ['/?page=2&page_size=50'] })

    await waitFor(() => expect(screen.getByText('Default Overspeed')).toBeInTheDocument())

    expect(getAlertRulesPage).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 2,
      page_size: 50,
      sort: 'created_at:desc',
    }))
    expect(screen.getByText('1 / 1')).toBeInTheDocument()
  })

  it('resets to page 1 when keyword filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AlertRules />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getAlertRulesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))

    fireEvent.change(screen.getByLabelText('common.search'), { target: { value: 'Default' } })
    await user.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => {
      expect(getAlertRulesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        keyword: 'Default',
      }))
    })
  })

  it('resets to page 1 when enabled status filter changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AlertRules />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getAlertRulesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))

    await user.selectOptions(screen.getByLabelText('alert_rule.enabled_filter'), 'false')

    await waitFor(() => {
      expect(getAlertRulesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        enabled: 'false',
      }))
    })
  })

  it('resets to page 1 when page size changes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AlertRules />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getAlertRulesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))

    await user.selectOptions(screen.getByLabelText(/page size/i), '50')

    await waitFor(() => {
      expect(getAlertRulesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 50,
      }))
    })
  })

  it('offers 10 rows as a standard page size', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AlertRules />, { initialEntries: ['/?page=2&page_size=20'] })

    await waitFor(() => expect(getAlertRulesPage).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })))
    await user.selectOptions(screen.getByLabelText(/page size/i), '10')

    await waitFor(() => {
      expect(getAlertRulesPage).toHaveBeenLastCalledWith(expect.objectContaining({
        page: 1,
        page_size: 10,
      }))
    })
  })

  it('shows concrete filter labels', async () => {
    renderWithProviders(<AlertRules />)

    await waitFor(() => expect(screen.getByText('Default Overspeed')).toBeInTheDocument())

    expect(screen.getAllByText('alert_rule.type').length).toBeGreaterThan(0)
    expect(screen.getAllByText('alert_rule.severity').length).toBeGreaterThan(0)
    expect(screen.getByText('alert_rule.enabled_filter')).toBeInTheDocument()
  })

  it('renders resource empty state when there are no alert rules', async () => {
    vi.mocked(getAlertRulesPage).mockResolvedValue({
      items: [],
      pagination: { page: 1, page_size: 20, total: 0, total_pages: 0 },
    })

    renderWithProviders(<AlertRules />)

    expect(await screen.findByText('alert_rule.no_data')).toBeInTheDocument()
  })

  it('shows and clears the resource bulk bar when a row is selected', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AlertRules />)

    await user.click(await screen.findByRole('checkbox', { name: /select row/i }))

    expect(screen.getByText(/selected/i)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /clear selection/i }))

    expect(screen.queryByText(/selected/i)).not.toBeInTheDocument()
  })

  it('can create an alert policy with typed condition and notifications', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AlertRules />)

    await user.click(await screen.findByRole('button', { name: 'alert_rule.create' }))
    const dialog = within(screen.getByRole('dialog', { name: 'alert_rule.create' }))
    await user.type(dialog.getByLabelText('alert_rule.name'), 'Overspeed Rule')
    await user.selectOptions(dialog.getByLabelText('alert_rule.type'), 'overspeed')
    await user.selectOptions(dialog.getByLabelText('alert_rule.severity'), 'warning')
    await user.clear(dialog.getByLabelText('alert_rule.threshold'))
    await user.type(dialog.getByLabelText('alert_rule.threshold'), '80')
    await user.clear(dialog.getByLabelText('alert_rule.duration_seconds'))
    await user.type(dialog.getByLabelText('alert_rule.duration_seconds'), '30')
    await user.clear(dialog.getByLabelText('alert_rule.dedup_window'))
    await user.type(dialog.getByLabelText('alert_rule.dedup_window'), '300')
    await user.click(dialog.getByLabelText('alert_rule.email'))
    await user.click(dialog.getByRole('button', { name: 'common.save' }))

    expect(createAlertRule).toHaveBeenCalledWith(expect.objectContaining({
      name: 'Overspeed Rule',
      type: 'overspeed',
      severity: 'warning',
      enabled: true,
      condition: { metric: 'speed', operator: '>', threshold: 80, duration_seconds: 30 },
      dedup_window_seconds: 300,
      metadata: {
        notifications: { web_sound: true, email: true, sms: false },
      },
    }))
  })

  it('opens the alert rule builder in a large scrollable modal', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AlertRules />)

    await user.click(await screen.findByRole('button', { name: 'alert_rule.create' }))

    const dialog = screen.getByRole('dialog', { name: 'alert_rule.create' })
    expect(dialog).toHaveClass('modal-large')
    expect(dialog).toHaveClass('modal-scrollable')
    expect(screen.getByRole('button', { name: 'common.cancel' })).toBeInTheDocument()
  })

  it('can edit an existing alert rule', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AlertRules />)

    await waitFor(() => expect(screen.getByText('Default Overspeed')).toBeInTheDocument())
    await user.click(screen.getByRole('button', { name: 'alert_rule.edit' }))
    const dialog = within(screen.getByRole('dialog', { name: 'alert_rule.edit' }))
    await user.clear(dialog.getByLabelText('alert_rule.name'))
    await user.type(dialog.getByLabelText('alert_rule.name'), 'Updated Overspeed')
    await user.click(dialog.getByText('alert_rule.advanced_json'))
    fireEvent.change(dialog.getByLabelText('alert_rule.condition'), { target: { value: '{"speed_kph_gt":100}' } })
    await user.click(dialog.getByRole('button', { name: 'common.save' }))

    expect(updateAlertRule).toHaveBeenCalledWith('rule-1', expect.objectContaining({
      name: 'Updated Overspeed',
      condition: { speed_kph_gt: 100 },
    }))
  })

  it('shows permission state for non-tenant scope accounts', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [],
      root_organization_ids: [],
      organization_ids: [],
      organizations: [],
    })

    renderWithProviders(<AlertRules />)

    expect(await screen.findByText('scope.permission_denied')).toBeInTheDocument()
    expect(getAlertRulesPage).not.toHaveBeenCalled()
  })
})
