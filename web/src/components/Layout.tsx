import { useEffect, useState } from 'react'
import { NavLink, Outlet } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useAuth } from '../hooks/useAuth'
import { getUnreadNotificationCount } from '../api/client'
import { productBuildCommit, productRuntimeVersion } from '../version'
import { OrganizationScopeProvider, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import { GlobalOrganizationScopePicker } from './organization'
import { GlobalSearch } from './search'

type NavItem = {
  to: string
  label: string
  icon: string
  badge?: number
  permission?: string
}

export default function Layout() {
  return (
    <OrganizationScopeProvider>
      <LayoutContent />
    </OrganizationScopeProvider>
  )
}

function LayoutContent() {
  const { t } = useTranslation()
  const { user, logout } = useAuth()
  const { scope, activeScope, setActiveScope, loading: scopeLoading, error: scopeError } = useOrganizationScope()
  const { dockPosition, setDockPosition } = useOrganizationTreeDockPreference()
  const [unreadNotifications, setUnreadNotifications] = useState(0)
  // /notifications/unread-count requires alert:read; skip the request and polling without it to avoid a 403 on every login.
  const canReadNotifications = Boolean(user?.permissions?.includes('alert:read'))

  useEffect(() => {
    if (!canReadNotifications) {
      setUnreadNotifications(0)
      return
    }
    let cancelled = false
    const loadUnread = () => {
      getUnreadNotificationCount()
        .then(res => {
          if (!cancelled) setUnreadNotifications(res.unread_count || 0)
        })
        .catch(() => {
          if (!cancelled) setUnreadNotifications(0)
        })
    }
    loadUnread()
    const timer = window.setInterval(loadUnread, 30000)
    return () => {
      cancelled = true
      window.clearInterval(timer)
    }
  }, [canReadNotifications])

  const navItems: NavItem[] = [
    { to: '/', label: t('nav.dashboard'), icon: '⌂' },
    { to: '/demo-scenarios', label: t('nav.demo_scenarios'), icon: '☑' },
    { to: '/map', label: t('nav.map'), icon: '🗺' },
    { to: '/devices', label: t('nav.devices'), icon: '📡' },
    { to: '/ingestion-diagnostics', label: t('nav.ingestion_diagnostics'), icon: '◫', permission: 'device:read' },
    { to: '/vehicles', label: t('nav.vehicles'), icon: '🚛' },
    { to: '/drivers', label: t('nav.drivers'), icon: '♟' },
    { to: '/fleets', label: t('nav.fleets'), icon: '🚗' },
    { to: '/organizations', label: t('nav.organizations'), icon: '⌘' },
    { to: '/accounts', label: t('nav.accounts'), icon: '♙' },
    { to: '/roles', label: t('nav.roles'), icon: '⚿' },
    { to: '/alerts', label: t('nav.alerts'), icon: '🔔' },
    { to: '/alert-rules', label: t('nav.alert_rules'), icon: '⚙' },
    { to: '/geofences', label: t('nav.geofences'), icon: '📍' },
    { to: '/unknown-devices', label: t('nav.unknown_devices'), icon: '❓' },
    { to: '/tracks', label: t('nav.tracks'), icon: '↗' },
    { to: '/reports', label: t('nav.reports'), icon: '▤' },
    { to: '/commands', label: t('nav.commands'), icon: '⌁', permission: 'command:read' },
    { to: '/system-settings', label: t('nav.system_settings'), icon: '▦', permission: 'dictionary:read' },
    { to: '/map-settings', label: t('nav.map_settings'), icon: '▣', permission: 'dictionary:read' },
    { to: '/notifications', label: t('nav.notifications'), icon: '◉', badge: unreadNotifications },
    { to: '/audit-logs', label: t('nav.audit_logs'), icon: '◇', permission: 'audit:read' },
  ].filter(item => !item.permission || user?.permissions.includes(item.permission))

  return (
    <div className="app-layout">
      <aside className="sidebar">
        <div className="logo">{t('app.title')}</div>
        <div className="sidebar-subtitle">{t('app.subtitle', { version: productRuntimeVersion() })} · build {productBuildCommit()}</div>
        <nav>
          {navItems.map(item => (
            <NavLink key={item.to} to={item.to} end={item.to === '/'}>
              <span className="nav-icon">{item.icon}</span>
              <span className="nav-label">{item.label}</span>
              {Boolean(item.badge) && <span className="nav-badge">{item.badge}</span>}
            </NavLink>
          ))}
        </nav>
        <div className="sidebar-spacer" />
        <div className="sidebar-user">
          <span>{user?.display_name || user?.username}</span>
          <button className="logout-btn" aria-label={t('auth.logout')} onClick={logout}>
            <span className="logout-label">{t('auth.logout')}</span>
            <span className="logout-icon" aria-hidden="true">↪</span>
          </button>
        </div>
      </aside>
      <div className="main-shell">
        <header className="context-bar">
          <div className="context-tools">
            <label className="organization-scope-selector">
              <span>{t('scope.global_scope')}</span>
              <GlobalOrganizationScopePicker
                scope={scope}
                activeScope={activeScope}
                loading={scopeLoading}
                error={scopeError}
                onChange={setActiveScope}
              />
            </label>
            <GlobalSearch />
            <div className="organization-dock-control" role="group" aria-label={t('scope.dock_controls')}>
              <button
                type="button"
                className={dockPosition === 'hidden' ? 'active' : ''}
                aria-pressed={dockPosition === 'hidden'}
                onClick={() => setDockPosition('hidden')}
              >
                {t('scope.dock_hidden')}
              </button>
              <button
                type="button"
                className={dockPosition === 'left' ? 'active' : ''}
                aria-pressed={dockPosition === 'left'}
                onClick={() => setDockPosition('left')}
              >
                {t('scope.dock_left')}
              </button>
              <button
                type="button"
                className={dockPosition === 'right' ? 'active' : ''}
                aria-pressed={dockPosition === 'right'}
                onClick={() => setDockPosition('right')}
              >
                {t('scope.dock_right')}
              </button>
            </div>
          </div>
        </header>
        <main className="content">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
