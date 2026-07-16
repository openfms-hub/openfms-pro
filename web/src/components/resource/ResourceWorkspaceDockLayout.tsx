import type { ReactNode } from 'react'
import type { OrganizationTreeDockPosition } from '../../hooks/useOrganizationTreeDockPreference'

interface ResourceWorkspaceDockLayoutProps {
  dockPosition: OrganizationTreeDockPosition
  dockPanel: ReactNode
  children: ReactNode
}

export function ResourceWorkspaceDockLayout({
  dockPosition,
  dockPanel,
  children,
}: ResourceWorkspaceDockLayoutProps) {
  if (dockPosition === 'hidden' || !dockPanel) return <>{children}</>

  return (
    <div className={`resource-workspace-dock-layout dock-${dockPosition}`}>
      {dockPosition === 'left' && dockPanel}
      <div className="resource-workspace-dock-main">{children}</div>
      {dockPosition === 'right' && dockPanel}
    </div>
  )
}
