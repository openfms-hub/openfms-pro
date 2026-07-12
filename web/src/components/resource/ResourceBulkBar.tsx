import type { ReactNode } from 'react'

export function ResourceBulkBar({
  selectedCount,
  onClear,
  children,
}: {
  selectedCount: number
  onClear?: () => void
  children?: ReactNode
}) {
  if (selectedCount <= 0) return null

  return (
    <div className="resource-bulk-bar">
      <span>Selected {selectedCount}</span>
      {children || onClear ? (
        <div className="resource-bulk-actions">
          {children}
          {onClear ? (
            <button type="button" className="btn-secondary resource-bulk-clear" onClick={onClear}>
              Clear selection
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}
