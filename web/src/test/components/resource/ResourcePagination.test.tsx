import { describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../../utils'
import { ResourcePagination } from '../../../components/resource'

describe('ResourcePagination', () => {
  it('renders current page and calls onPageChange', async () => {
    const user = userEvent.setup()
    const onPageChange = vi.fn()

    renderWithProviders(
      <ResourcePagination
        pagination={{ page: 1, page_size: 20, total: 41, total_pages: 3 }}
        onPageChange={onPageChange}
      />,
    )

    expect(screen.getByText('1 / 3')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /next page/i }))
    expect(onPageChange).toHaveBeenCalledWith(2)
  })
})
