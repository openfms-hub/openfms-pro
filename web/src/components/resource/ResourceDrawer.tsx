import type { ReactNode } from 'react'

export function ResourceDrawer({
  title,
  children,
}: {
  title?: ReactNode
  children?: ReactNode
}) {
  if (!children) return null

  return (
    <aside className="resource-drawer">
      {title ? <h3>{title}</h3> : null}
      {children}
    </aside>
  )
}
