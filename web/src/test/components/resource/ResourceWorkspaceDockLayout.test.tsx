import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../../utils'
import { ResourceWorkspaceDockLayout } from '../../../components/resource'

describe('ResourceWorkspaceDockLayout', () => {
  it('renders only children when the dock is hidden', () => {
    const { container } = renderWithProviders(
      <ResourceWorkspaceDockLayout dockPosition="hidden" dockPanel={<aside>组织树</aside>}>
        <main>资源列表</main>
      </ResourceWorkspaceDockLayout>,
    )

    expect(screen.getByText('资源列表')).toBeInTheDocument()
    expect(screen.queryByText('组织树')).not.toBeInTheDocument()
    expect(container.querySelector('.resource-workspace-dock-layout')).not.toBeInTheDocument()
  })

  it('places the dock panel on the left side', () => {
    const { container } = renderWithProviders(
      <ResourceWorkspaceDockLayout dockPosition="left" dockPanel={<aside>组织树</aside>}>
        <main>资源列表</main>
      </ResourceWorkspaceDockLayout>,
    )

    const layout = container.querySelector('.resource-workspace-dock-layout')
    expect(layout).toHaveClass('dock-left')
    expect(layout?.firstElementChild).toHaveTextContent('组织树')
    expect(screen.getByText('资源列表')).toBeInTheDocument()
  })

  it('places the dock panel on the right side', () => {
    const { container } = renderWithProviders(
      <ResourceWorkspaceDockLayout dockPosition="right" dockPanel={<aside>组织树</aside>}>
        <main>资源列表</main>
      </ResourceWorkspaceDockLayout>,
    )

    const layout = container.querySelector('.resource-workspace-dock-layout')
    expect(layout).toHaveClass('dock-right')
    expect(layout?.lastElementChild).toHaveTextContent('组织树')
    expect(screen.getByText('资源列表')).toBeInTheDocument()
  })
})
