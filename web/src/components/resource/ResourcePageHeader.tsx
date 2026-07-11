import type { ReactNode } from 'react'

export function ResourcePageHeader({
  title,
  countLabel,
  actions,
}: {
  title: ReactNode
  countLabel?: ReactNode
  actions?: ReactNode
}) {
  return (
    <header className="resource-page-header">
      <div className="resource-page-title">
        <h2>{title}</h2>
        {countLabel ? <div className="resource-page-count">{countLabel}</div> : null}
      </div>
      {actions ? <div className="resource-page-actions">{actions}</div> : null}
    </header>
  )
}
