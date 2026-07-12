import type { ReactNode } from 'react'

export function ResourceDrawer({
  title,
  onClose,
  children,
}: {
  title?: ReactNode
  onClose?: () => void
  children?: ReactNode
}) {
  if (!children) return null

  return (
    <aside className="resource-drawer">
      {title || onClose ? (
        <div className="resource-drawer-header">
          {title ? <h3>{title}</h3> : null}
          {onClose ? (
            <button
              type="button"
              className="resource-drawer-close"
              aria-label="Close drawer"
              onClick={onClose}
            >
              &times;
            </button>
          ) : null}
        </div>
      ) : null}
      {children}
    </aside>
  )
}
