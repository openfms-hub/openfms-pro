import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { DockableOrganizationTreePanel } from '../../../components/organization'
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
]

describe('DockableOrganizationTreePanel', () => {
  it('renders the selected organization context', () => {
    render(
      <DockableOrganizationTreePanel
        position="left"
        organizations={organizations}
        activeScope={{ kind: 'tenant' }}
        selectedId="org-east"
        onSelect={vi.fn()}
        onClear={vi.fn()}
      />,
    )

    expect(screen.getByLabelText('scope.dock_panel')).toHaveClass('dock-left')
    expect(screen.getAllByText('Shanghai Fleet').length).toBeGreaterThan(0)
    expect(screen.getByRole('button', { name: 'common.clear' })).toBeInTheDocument()
  })

  it('selects and clears organizations', async () => {
    const user = userEvent.setup()
    const onSelect = vi.fn()
    const onClear = vi.fn()
    render(
      <DockableOrganizationTreePanel
        position="right"
        organizations={organizations}
        activeScope={{ kind: 'tenant' }}
        selectedId="org-east"
        onSelect={onSelect}
        onClear={onClear}
      />,
    )

    await user.click(screen.getByRole('button', { name: 'common.clear' }))
    expect(onClear).toHaveBeenCalledTimes(1)
    await user.click(screen.getByText('OpenFMS Demo'))
    expect(onSelect).toHaveBeenCalledWith('org-root')
  })
})
