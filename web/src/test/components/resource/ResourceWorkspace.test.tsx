import { describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../../utils'
import {
  ResourceBulkBar,
  ResourceDrawer,
  ResourceErrorState,
  ResourceUnauthorizedState,
  ResourceWorkspace,
} from '../../../components/resource'

const appCss = readFileSync(resolve(process.cwd(), 'src/App.css'), 'utf8')

describe('ResourceWorkspace', () => {
  it('renders header, filters, table, bulk bar, and drawer regions', () => {
    renderWithProviders(
      <ResourceWorkspace
        title="资产"
        countLabel="共 1 个资产"
        actions={<button type="button">新增</button>}
        filters={<label>关键字<input aria-label="关键字" /></label>}
        bulkBar={<div>已选择 1 项</div>}
        table={<table><tbody><tr><td>沪A1002</td></tr></tbody></table>}
        drawer={<aside>资产详情</aside>}
      />,
    )

    expect(screen.getByRole('heading', { name: '资产' })).toBeInTheDocument()
    expect(screen.getByText('共 1 个资产')).toBeInTheDocument()
    expect(screen.getByLabelText('关键字')).toBeInTheDocument()
    expect(screen.getByText('已选择 1 项')).toBeInTheDocument()
    expect(screen.getByText('沪A1002')).toBeInTheDocument()
    expect(screen.getByText('资产详情')).toBeInTheDocument()
  })

  it('renders state instead of table and pagination', () => {
    renderWithProviders(
      <ResourceWorkspace
        title="资产"
        state={<div role="status">正在加载资产</div>}
        table={<table><tbody><tr><td>沪A1002</td></tr></tbody></table>}
        pagination={<nav>分页</nav>}
      />,
    )

    expect(screen.getByRole('status')).toHaveTextContent('正在加载资产')
    expect(screen.queryByText('沪A1002')).not.toBeInTheDocument()
    expect(screen.queryByText('分页')).not.toBeInTheDocument()
  })

  it('bulk bar clear button calls onClear', async () => {
    const user = userEvent.setup()
    const onClear = vi.fn()

    renderWithProviders(<ResourceBulkBar selectedCount={2} onClear={onClear} />)

    await user.click(screen.getByRole('button', { name: /clear selection/i }))
    expect(onClear).toHaveBeenCalledTimes(1)
  })

  it('drawer close button calls onClose', async () => {
    const user = userEvent.setup()
    const onClose = vi.fn()

    renderWithProviders(
      <ResourceDrawer title="资产详情" onClose={onClose}>
        <p>沪A1002</p>
      </ResourceDrawer>,
    )

    await user.click(screen.getByRole('button', { name: /close/i }))
    expect(onClose).toHaveBeenCalledTimes(1)
  })

  it('preserves semantic error styles for error resource states', () => {
    renderWithProviders(
      <>
        <ResourceErrorState label="加载失败" />
        <ResourceUnauthorizedState label="没有权限" />
      </>,
    )

    const [errorState, unauthorizedState] = screen.getAllByRole('alert')
    const resourceStateRule = appCss.match(/\.resource-state\s*\{(?<body>[^}]*)\}/)?.groups?.body

    expect(errorState).toHaveClass('resource-state', 'error-text')
    expect(unauthorizedState).toHaveClass('resource-state', 'error-text')
    expect(resourceStateRule).toBeDefined()
    expect(resourceStateRule).not.toMatch(/\bbackground\s*:/)
    expect(resourceStateRule).not.toMatch(/\bborder\s*:/)
  })
})
