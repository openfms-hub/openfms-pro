import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '../../utils'
import { ResourceWorkspace } from '../../../components/resource'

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
})
