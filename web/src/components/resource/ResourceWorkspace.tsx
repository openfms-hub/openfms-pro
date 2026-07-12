import type { ReactNode } from 'react'
import { ResourceFilterBar } from './ResourceFilterBar'
import { ResourcePageHeader } from './ResourcePageHeader'

export function ResourceWorkspace({
  title,
  countLabel,
  actions,
  filters,
  bulkBar,
  state,
  table,
  pagination,
  drawer,
}: {
  title: ReactNode
  countLabel?: ReactNode
  actions?: ReactNode
  filters?: ReactNode
  bulkBar?: ReactNode
  state?: ReactNode
  table: ReactNode
  pagination?: ReactNode
  drawer?: ReactNode
}) {
  return (
    <section className="resource-workspace">
      <ResourcePageHeader title={title} countLabel={countLabel} actions={actions} />
      <ResourceFilterBar>{filters}</ResourceFilterBar>
      {bulkBar}
      <div className={`resource-workspace-main${drawer ? ' has-drawer' : ''}`}>
        <div className="resource-workspace-list">
          {state || (
            <>
              {table}
              {pagination}
            </>
          )}
        </div>
        {drawer}
      </div>
    </section>
  )
}
