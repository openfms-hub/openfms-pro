import type { Pagination } from '../../types'

export function ResourcePagination({
  pagination,
  onPageChange,
}: {
  pagination: Pagination
  onPageChange: (page: number) => void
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
    </nav>
  )
}
