import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getNotifications, markAllNotificationsRead, markNotificationRead } from '../api/client'
import type { NotificationRecord } from '../types'

function formatNotificationTime(value: string) {
  return new Date(value).toLocaleString()
}

export default function Notifications() {
  const { t } = useTranslation()
  const [records, setRecords] = useState<NotificationRecord[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const load = () => {
    setLoading(true)
    setError('')
    getNotifications({ limit: 50 })
      .then(res => setRecords(Array.isArray(res) ? res : []))
      .catch(() => {
        setRecords([])
        setError(t('common.error'))
      })
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    load()
  }, [])

  const handleMarkRead = async (record: NotificationRecord) => {
    await markNotificationRead(record.id)
    load()
  }

  const handleMarkAllRead = async () => {
    await markAllNotificationsRead()
    load()
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('notification.title')}</h2>
        <button className="btn-primary" onClick={handleMarkAllRead} disabled={records.length === 0}>
          {t('notification.mark_all_read')}
        </button>
      </div>

      {loading && <div className="empty-state">{t('common.loading')}</div>}
      {error && <div className="error-text">{error}</div>}
      {!loading && records.length === 0 && <div className="empty-state">{t('notification.no_data')}</div>}

      {!loading && records.length > 0 && (
        <div className="notification-list">
          {records.map(record => (
            <article className={`notification-item ${record.status !== 'read' ? 'unread' : ''}`} key={record.id}>
              <div className="notification-main">
                <div className="notification-title-row">
                  <h3>{record.title}</h3>
                  <span className={`badge badge-${record.payload?.severity || 'info'}`}>{record.channel}</span>
                </div>
                <p>{record.body || '-'}</p>
                <div className="notification-meta">
                  <span>{record.status}</span>
                  <span>{formatNotificationTime(record.created_at)}</span>
                  {record.payload?.web_sound && <span>{t('notification.web_sound')}</span>}
                </div>
              </div>
              <div className="notification-actions">
                {record.alert_id && <Link className="text-link" to={`/alerts?alert_id=${record.alert_id}`}>{t('notification.view_alert')}</Link>}
                {record.status !== 'read' && (
                  <button className="btn-secondary" onClick={() => handleMarkRead(record)}>
                    {t('notification.mark_read')}
                  </button>
                )}
              </div>
            </article>
          ))}
        </div>
      )}
    </div>
  )
}
