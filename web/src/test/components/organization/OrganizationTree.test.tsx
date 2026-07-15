import { describe, expect, it, vi } from 'vitest'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { OrganizationTree } from '../../../components/organization'
import type { OrganizationScopeNode } from '../../../types'

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

const organizations: OrganizationScopeNode[] = [
  { id: 'org-root', parent_id: null, code: 'ROOT', name: 'OpenFMS Demo', type: 'company', path: '/root/', status: 'active' },
  { id: 'org-east', parent_id: 'org-root', code: 'EAST', name: 'Shanghai Fleet', type: 'fleet', path: '/root/east/', status: 'active' },
  { id: 'org-airport', parent_id: 'org-east', code: 'PVG', name: 'Pudong Airport Team', type: 'department', path: '/root/east/pvg/', status: 'active' },
  { id: 'org-west', parent_id: 'org-root', code: 'WEST', name: 'Minhang Fleet', type: 'fleet', path: '/root/west/', status: 'inactive' },
]

describe('OrganizationTree', () => {
  it('renders hierarchy with tenant-wide option and selected organization', () => {
    render(
      <OrganizationTree
        organizations={organizations}
        selectedId="org-east"
        includeTenantOption
        onSelectTenant={vi.fn()}
        onSelectOrganization={vi.fn()}
      />,
    )

    expect(screen.getByRole('tree', { name: 'scope.organization_tree' })).toBeInTheDocument()
    expect(screen.getByText('scope.tenant_wide')).toBeInTheDocument()
    expect(screen.getByText('OpenFMS Demo')).toBeInTheDocument()
    expect(screen.getByText('Shanghai Fleet')).toBeInTheDocument()
    expect(screen.getByText('Pudong Airport Team')).toBeInTheDocument()
    expect(screen.getByText('Shanghai Fleet').closest('.organization-tree-row')).toHaveClass('selected')
  })

  it('collapses and expands child nodes', async () => {
    const user = userEvent.setup()
    render(<OrganizationTree organizations={organizations} selectedId="org-root" onSelectOrganization={vi.fn()} />)

    expect(screen.getByText('Shanghai Fleet')).toBeInTheDocument()
    const rootRow = screen.getByText('OpenFMS Demo').closest('.organization-tree-row') as HTMLElement
    await user.click(within(rootRow).getByRole('button', { name: 'organization.collapse' }))
    expect(screen.queryByText('Shanghai Fleet')).not.toBeInTheDocument()
    await user.click(within(rootRow).getByRole('button', { name: 'organization.expand' }))
    expect(screen.getByText('Shanghai Fleet')).toBeInTheDocument()
  })

  it('filters by organization name or code while preserving ancestors', async () => {
    const user = userEvent.setup()
    render(<OrganizationTree organizations={organizations} onSelectOrganization={vi.fn()} />)

    await user.type(screen.getByLabelText('scope.search_organizations'), 'PVG')

    expect(screen.getByText('OpenFMS Demo')).toBeInTheDocument()
    expect(screen.getByText('Shanghai Fleet')).toBeInTheDocument()
    expect(screen.getByText('Pudong Airport Team')).toBeInTheDocument()
    expect(screen.queryByText('Minhang Fleet')).not.toBeInTheDocument()
  })

  it('calls selection handlers', async () => {
    const user = userEvent.setup()
    const onSelectTenant = vi.fn()
    const onSelectOrganization = vi.fn()
    render(
      <OrganizationTree
        organizations={organizations}
        includeTenantOption
        tenantSelected
        onSelectTenant={onSelectTenant}
        onSelectOrganization={onSelectOrganization}
      />,
    )

    await user.click(screen.getByText('scope.tenant_wide'))
    expect(onSelectTenant).toHaveBeenCalledTimes(1)
    const shanghaiRow = screen.getByText('Shanghai Fleet').closest('.organization-tree-row') as HTMLElement
    await user.click(within(shanghaiRow).getByRole('button', { name: 'organization.expand' }))
    await user.click(screen.getByText('Pudong Airport Team'))
    expect(onSelectOrganization).toHaveBeenCalledWith('org-airport')
  })
})
