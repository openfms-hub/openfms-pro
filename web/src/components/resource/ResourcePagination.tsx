import type { Pagination } from '../../types'

export const RESOURCE_PAGE_SIZE_OPTIONS = [10, 20, 50, 100]

export function ResourcePagination({
  pagination,
  onPageChange,
  pageSizeOptions,
  onPageSizeChange,
}: {
  pagination: Pagination
  onPageChange: (page: number) => void
  pageSizeOptions?: number[]
  onPageSizeChange?: (pageSize: number) => void
}) {
  const page = pagination.page || 1
  const totalPages = pagination.total_pages || 1

  return (
    <nav className="resource-pagination" aria-label="Resource pagination">
      <button
        type="button"
        className="btn-secondary"
        disabled={page <= 1}
        onClick={() => onPageChange(page - 1)}
      >
        Previous page
      </button>
      <span>{page} / {totalPages}</span>
      <button
        type="button"
        className="btn-secondary"
        disabled={page >= totalPages}
        onClick={() => onPageChange(page + 1)}
      >
        Next page
      </button>
      {pageSizeOptions?.length ? (
        <label className="resource-page-size">
          <span>Page size</span>
          <select
            value={pagination.page_size}
            disabled={!onPageSizeChange}
            onChange={event => onPageSizeChange?.(Number(event.target.value))}
          >
            {pageSizeOptions.map(option => (
              <option key={option} value={option}>{option}</option>
            ))}
          </select>
        </label>
      ) : null}
    </nav>
  )
}
