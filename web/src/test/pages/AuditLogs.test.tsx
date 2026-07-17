import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getOrganizationScope: vi.fn(),
  getAuditLogsPage: vi.fn(),
  getAuditLog: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import AuditLogs from '../../pages/AuditLogs'
import { getAuditLog, getAuditLogsPage, getOrganizationScope } from '../../api/client'
import type { AuditLogRecord } from '../../types'

const auditLog: AuditLogRecord = {
  id: 'audit-1',
  tenant_id: 'tenant-1',
  actor_account_id: 'account-1',
  actor_username: 'admin',
  actor_display_name: 'System Admin',
  action: 'account.create',
  resource_type: 'account',
  resource_id: 'account-2',
  occurred_at: '2026-07-15T08:00:00Z',
  ip_address: '127.0.0.1',
  user_agent: 'vitest',
  before_data: null,
  after_data: { username: 'cyh', status: 'active' },
  metadata: { request_id: 'request-1' },
}

function setUser(permissions: string[] = ['audit:read']) {
  localStorage.setItem('access_token', 'token')
  localStorage.setItem('user', JSON.stringify({
    id: 'account-1',
    username: 'admin',
    roles: ['admin'],
    permissions,
  }))
}

function mockTenantScope() {
  vi.mocked(getOrganizationScope).mockResolvedValue({
    tenant_id: 'tenant-1',
    has_tenant_scope: true,
    direct_scopes: [{ scope_type: 'tenant' }],
    root_organization_ids: [],
    organization_ids: [],
    organizations: [],
  })
}

describe('AuditLogs', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    setUser()
    mockTenantScope()
    vi.mocked(getAuditLogsPage).mockResolvedValue({
      items: [auditLog],
      pagination: { page: 1, page_size: 20, total: 1, total_pages: 1 },
    })
    vi.mocked(getAuditLog).mockResolvedValue(auditLog)
  })

  it('renders audit logs for tenant scoped users with audit read permission', async () => {
    renderWithProviders(<AuditLogs />)

    expect(await screen.findByText('System Admin')).toBeInTheDocument()
    expect(screen.getByText('audit.title')).toBeInTheDocument()
    expect(screen.getByText('account.create')).toBeInTheDocument()
    expect(getAuditLogsPage).toHaveBeenCalledWith(expect.objectContaining({
      page: 1,
      page_size: 20,
      sort: 'occurred_at:desc',
    }))
  })

  it('applies standard filters to the audit list request', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AuditLogs />)
    await screen.findByText('System Admin')

    fireEvent.change(screen.getByLabelText('audit.action'), { target: { value: 'account.created' } })
    await user.click(screen.getByRole('button', { name: 'common.filter' }))

    await waitFor(() => expect(getAuditLogsPage).toHaveBeenLastCalledWith(expect.objectContaining({
      action: 'account.created',
      page: 1,
    })))
  })

  it('does not submit audit filters before applying them', async () => {
    renderWithProviders(<AuditLogs />)
    await screen.findByText('System Admin')
    const callsBeforeTyping = vi.mocked(getAuditLogsPage).mock.calls.length

    fireEvent.change(screen.getByLabelText('audit.action'), { target: { value: 'device.created' } })
    fireEvent.change(screen.getByLabelText('audit.resource_type'), { target: { value: 'device' } })

    expect(vi.mocked(getAuditLogsPage).mock.calls.length).toBe(callsBeforeTyping)
  })

  it('renders v1.37 audit action presets', async () => {
    renderWithProviders(<AuditLogs />)
    await screen.findByText('System Admin')

    expect(screen.getByRole('option', { name: 'device.created' })).toBeInTheDocument()
    expect(screen.getByRole('option', { name: 'unknown_device.claimed' })).toBeInTheDocument()
    expect(screen.getByRole('option', { name: 'asset_device_binding.created' })).toBeInTheDocument()
    expect(screen.getByRole('option', { name: 'device_identity' })).toBeInTheDocument()
  })

  it('opens the audit detail drawer', async () => {
    const user = userEvent.setup()
    renderWithProviders(<AuditLogs />)

    await user.click(await screen.findByRole('button', { name: 'common.view' }))

    expect(getAuditLog).toHaveBeenCalledWith('audit-1')
    expect(await screen.findByText('audit.change_summary')).toBeInTheDocument()
    expect(screen.getByText('username')).toBeInTheDocument()
    expect(screen.getByText('cyh')).toBeInTheDocument()
    expect(await screen.findByText(/"username": "cyh"/)).toBeInTheDocument()
    expect(screen.getByText(/"request_id": "request-1"/)).toBeInTheDocument()
  })

  it('does not load audit logs without tenant scope', async () => {
    vi.mocked(getOrganizationScope).mockResolvedValue({
      tenant_id: 'tenant-1',
      has_tenant_scope: false,
      direct_scopes: [{ scope_type: 'organization', scope_id: 'org-1' }],
      root_organization_ids: ['org-1'],
      organization_ids: ['org-1'],
      organizations: [{ id: 'org-1', name: 'Shanghai Fleet', code: 'SH', type: 'fleet', path: '/SH', status: 'active' }],
    })

    renderWithProviders(<AuditLogs />)

    expect(await screen.findByText('audit.tenant_scope_required')).toBeInTheDocument()
    expect(getAuditLogsPage).not.toHaveBeenCalled()
  })

  it('does not load audit logs without audit read permission', async () => {
    localStorage.clear()
    setUser([])

    renderWithProviders(<AuditLogs />)

    expect(await screen.findByText('scope.permission_denied')).toBeInTheDocument()
    expect(getAuditLogsPage).not.toHaveBeenCalled()
  })
})
