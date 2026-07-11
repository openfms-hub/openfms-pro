import type { ReactNode } from 'react'

export function ResourceFilterBar({ children }: { children?: ReactNode }) {
  if (!children) return null
  return <div className="resource-filter-bar">{children}</div>
}
