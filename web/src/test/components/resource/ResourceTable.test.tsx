import { describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../../utils'
import { ResourceTable } from '../../../components/resource'

describe('ResourceTable', () => {
  it('renders rows and selection checkboxes', async () => {
    const user = userEvent.setup()
    const onSelectionChange = vi.fn()

    renderWithProviders(
      <ResourceTable
        rowKey={row => row.id}
        rows={[{ id: 'asset-1', name: '沪A1002' }]}
        selectedKeys={[]}
        onSelectionChange={onSelectionChange}
        columns={[{ key: 'name', header: 'Name', render: row => row.name }]}
      />,
    )

    expect(screen.getByText('沪A1002')).toBeInTheDocument()
    await user.click(screen.getByRole('checkbox', { name: /select row/i }))
    expect(onSelectionChange).toHaveBeenCalledWith(['asset-1'])
  })
})
