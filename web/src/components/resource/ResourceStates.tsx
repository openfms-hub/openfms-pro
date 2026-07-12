import type { ReactNode } from 'react'

export function ResourceLoadingState({ label = 'Loading...' }: { label?: ReactNode }) {
  return <div className="resource-state empty-state" role="status">{label}</div>
}

export function ResourceEmptyState({ label = 'No data' }: { label?: ReactNode }) {
  return <div className="resource-state empty-state">{label}</div>
}

export function ResourceErrorState({ label }: { label: ReactNode }) {
  return <div className="resource-state error-text" role="alert">{label}</div>
}

export function ResourceNoScopeState({ label = 'No resource scope available' }: { label?: ReactNode }) {
  return <div className="resource-state empty-state">{label}</div>
}

export function ResourceUnauthorizedState({ label = 'You are not authorized to view these resources' }: { label?: ReactNode }) {
  return <div className="resource-state error-text" role="alert">{label}</div>
}
