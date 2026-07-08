import { useState, useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { getGeofences, createGeofence, updateGeofence, deleteGeofence } from '../api/client'
import { PermissionDeniedState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { Geofence } from '../types'

export default function Geofences() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasTenantScope } = useOrganizationScope()
  const [geofences, setGeofences] = useState<Geofence[]>([])
  const [loading, setLoading] = useState(true)
  const [editing, setEditing] = useState<Partial<Geofence> | null>(null)
  const [showForm, setShowForm] = useState(false)

  const load = () => {
    if (!hasTenantScope) {
      setGeofences([])
      setLoading(false)
      return
    }
    setLoading(true)
    getGeofences().then(res => {
      setGeofences(Array.isArray(res) ? res : [])
    }).catch(() => {}).finally(() => setLoading(false))
  }

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, hasTenantScope])

  const handleSave = async () => {
    if (!editing) return
    if (editing.id) {
      await updateGeofence(editing.id, editing)
    } else {
      await createGeofence({ ...editing, geometry: 'POLYGON((121.38 31.18,121.56 31.18,121.56 31.30,121.38 31.30,121.38 31.18))' })
    }
    setShowForm(false); setEditing(null); load()
  }

  const handleDelete = async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteGeofence(id); load()
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('geofence.title')}</h2>
        {hasTenantScope && <button className="btn-primary" onClick={() => { setEditing({}); setShowForm(true) }}>{t('geofence.create')}</button>}
      </div>

      {showForm && (
        <div className="modal-overlay" onClick={() => setShowForm(false)}>
          <div className="modal" onClick={e => e.stopPropagation()}>
            <h3>{editing?.id ? t('geofence.edit') : t('geofence.create')}</h3>
            <input placeholder={t('geofence.name')} value={editing?.name || ''}
              onChange={e => setEditing(p => ({ ...p, name: e.target.value }))} />
            <div className="modal-actions">
              <button onClick={() => setShowForm(false)}>{t('common.cancel')}</button>
              <button className="btn-primary" onClick={handleSave}>{t('common.save')}</button>
            </div>
          </div>
        </div>
      )}

      {scopeLoading || loading ? <p>{t('common.loading')}</p> : !hasTenantScope ? <PermissionDeniedState /> : (
        <table className="data-table">
          <thead><tr>
            <th>{t('geofence.name')}</th>
            <th>{t('geofence.type')}</th>
            <th>{t('geofence.status')}</th>
            <th>{t('geofence.scope')}</th>
            <th>{t('common.action')}</th>
          </tr></thead>
          <tbody>
            {geofences.length === 0 ? (
              <tr><td colSpan={5} className="empty">{t('geofence.no_data')}</td></tr>
            ) : geofences.map(g => (
              <tr key={g.id}>
                <td>{g.name}</td>
                <td>{g.type || '-'}</td>
                <td><span className={`badge badge-${g.status || 'offline'}`}>{g.status || '-'}</span></td>
                <td>{g.scopes?.map(scope => scope.scope_type).join(', ') || '-'}</td>
                <td>
                  <button className="btn-danger" onClick={() => handleDelete(g.id)}>{t('geofence.delete')}</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
