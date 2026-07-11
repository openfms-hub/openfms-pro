import type { ReactNode } from 'react'

export function ResourceBulkBar({
  selectedCount,
  children,
}: {
  selectedCount: number
  children?: ReactNode
}) {
  if (selectedCount <= 0) return null

  return (
    <div className="resource-bulk-bar">
      <span>Selected {selectedCount}</span>
      {children ? <div className="resource-bulk-actions">{children}</div> : null}
    </div>
  )
}
