import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getNotifications: vi.fn(),
  markNotificationRead: vi.fn(),
  markAllNotificationsRead: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Notifications from '../../pages/Notifications'
import { getNotifications, markAllNotificationsRead, markNotificationRead } from '../../api/client'

const records = [
  {
    id: 'notification-1',
    tenant_id: 'tenant-1',
    account_id: null,
    alert_id: 'alert-1',
    rule_id: 'rule-1',
    channel: 'web',
    status: 'pending',
    title: 'Overspeed',
    body: 'Speed alert',
    payload: { web_sound: true, severity: 'warning' },
    created_at: '2026-07-10T08:00:00Z',
    delivered_at: null,
    read_at: null,
  },
]

describe('Notifications', () => {
  beforeEach(() => {
    vi.mocked(getNotifications).mockResolvedValue(records)
    vi.mocked(markNotificationRead).mockResolvedValue({ ...records[0], status: 'read', read_at: '2026-07-10T08:05:00Z' })
    vi.mocked(markAllNotificationsRead).mockResolvedValue({ updated_count: 1 })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders notifications and alert link', async () => {
    renderWithProviders(<Notifications />)

    expect(screen.getByText('notification.title')).toBeInTheDocument()
    await waitFor(() => expect(getNotifications).toHaveBeenCalled())
    expect(screen.getByText('Overspeed')).toBeInTheDocument()
    expect(screen.getByText('Speed alert')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'notification.view_alert' })).toHaveAttribute('href', '/alerts?alert_id=alert-1')
  })

  it('marks one notification as read and refreshes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Notifications />)

    await screen.findByText('Overspeed')
    await user.click(screen.getByRole('button', { name: 'notification.mark_read' }))

    expect(markNotificationRead).toHaveBeenCalledWith('notification-1')
    await waitFor(() => expect(getNotifications).toHaveBeenCalledTimes(2))
  })

  it('marks all notifications as read and refreshes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Notifications />)

    await screen.findByText('Overspeed')
    await user.click(screen.getByRole('button', { name: 'notification.mark_all_read' }))

    expect(markAllNotificationsRead).toHaveBeenCalled()
    await waitFor(() => expect(getNotifications).toHaveBeenCalledTimes(2))
  })
})
