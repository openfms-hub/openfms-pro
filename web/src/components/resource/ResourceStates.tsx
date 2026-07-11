import type { ReactNode } from 'react'

export function ResourceLoadingState({ label = 'Loading...' }: { label?: ReactNode }) {
  return <div className="empty-state">{label}</div>
}

export function ResourceEmptyState({ label = 'No data' }: { label?: ReactNode }) {
  return <div className="empty-state">{label}</div>
}

export function ResourceErrorState({ label }: { label: ReactNode }) {
  return <div className="error-text">{label}</div>
}
