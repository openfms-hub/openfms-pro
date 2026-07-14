import { useEffect, useState } from 'react'
import { NavLink, Outlet } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useAuth } from '../hooks/useAuth'
import { getUnreadNotificationCount } from '../api/client'
import { productRuntimeVersion } from '../version'

export default function Layout() {
  const { t } = useTranslation()
  const { user, logout } = useAuth()
  const [unreadNotifications, setUnreadNotifications] = useState(0)

  useEffect(() => {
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
  }, [])

  const navItems = [
    { to: '/', label: t('nav.map'), icon: '🗺' },
    { to: '/devices', label: t('nav.devices'), icon: '📡' },
    { to: '/vehicles', label: t('nav.vehicles'), icon: '🚛' },
    { to: '/fleets', label: t('nav.fleets'), icon: '🚗' },
    { to: '/alerts', label: t('nav.alerts'), icon: '🔔' },
    { to: '/alert-rules', label: t('nav.alert_rules'), icon: '⚙' },
    { to: '/geofences', label: t('nav.geofences'), icon: '📍' },
    { to: '/unknown-devices', label: t('nav.unknown_devices'), icon: '❓' },
    { to: '/tracks', label: t('nav.tracks'), icon: '↗' },
    { to: '/map-settings', label: t('nav.map_settings'), icon: '▣' },
    { to: '/notifications', label: t('nav.notifications'), icon: '◉', badge: unreadNotifications },
  ]

  return (
    <div className="app-layout">
      <aside className="sidebar">
        <div className="logo">{t('app.title')}</div>
        <div className="sidebar-subtitle">{t('app.subtitle', { version: productRuntimeVersion() })}</div>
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
      <main className="content">
        <Outlet />
      </main>
    </div>
  )
}
