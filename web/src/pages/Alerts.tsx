import { useState, useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { getAlerts, acknowledgeAlert } from '../api/client'
import { NoScopeState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { Alert } from '../types'

const TYPE_LABELS: Record<string, string> = {
  overspeed: 'alert.types.overspeed',
  geofence_enter: 'alert.types.geofence_enter',
  geofence_exit: 'alert.types.geofence_exit',
  offline: 'alert.types.offline',
}

const SEVERITY_CLASS: Record<string, string> = {
  info: 'badge-info',
  warning: 'badge-warning',
  critical: 'badge-critical',
}

export default function Alerts() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const [alerts, setAlerts] = useState<Alert[]>([])
  const [loading, setLoading] = useState(true)
  const [filter, setFilter] = useState('')

  const load = () => {
    if (!hasBusinessScope) {
      setAlerts([])
      setLoading(false)
      return
    }
    setLoading(true)
    getAlerts({ status: filter || undefined }).then(res => {
      setAlerts(Array.isArray(res) ? res : [])
    }).catch(() => {}).finally(() => setLoading(false))
  }

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, hasBusinessScope, filter])

  const handleAck = async (id: string) => {
    await acknowledgeAlert(id)
    setAlerts(prev => prev.map(a => a.id === id ? { ...a, acknowledged: true } : a))
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('alert.title')}</h2>
        <select value={filter} onChange={e => setFilter(e.target.value)}>
          <option value="">{t('common.filter')}</option>
          <option value="unacknowledged">{t('alert.acknowledge')}</option>
        </select>
      </div>

      {scopeLoading || loading ? <p>{t('common.loading')}</p> : !hasBusinessScope ? <NoScopeState /> : (
        <table className="data-table">
          <thead><tr>
            <th>{t('alert.type')}</th>
            <th>{t('alert.status')}</th>
            <th>{t('alert.severity')}</th>
            <th>{t('alert.title_text')}</th>
            <th>{t('alert.time')}</th>
            <th>{t('common.action')}</th>
          </tr></thead>
          <tbody>
            {alerts.length === 0 ? (
              <tr><td colSpan={5} className="empty">{t('alert.no_data')}</td></tr>
            ) : alerts.map(a => (
              <tr key={a.id} className={a.status === 'acknowledged' || a.acknowledged ? 'row-dim' : ''}>
                <td>{t(TYPE_LABELS[a.type] || a.type)}</td>
                <td><span className={`badge badge-${a.status || 'alert'}`}>{a.status || '-'}</span></td>
                <td><span className={`badge ${SEVERITY_CLASS[a.severity]}`}>{t(`alert.severities.${a.severity}`)}</span></td>
                <td>{a.title || a.detail}</td>
                <td>{new Date(a.ts || a.created_at).toLocaleString()}</td>
                <td>
                  {a.status !== 'acknowledged' && !a.acknowledged && (
                    <button className="btn-primary" onClick={() => handleAck(a.id)}>{t('alert.acknowledge')}</button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
