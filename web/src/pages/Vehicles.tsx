import { useState, useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { getVehicles, createVehicle, updateVehicle, deleteVehicle, getFleets } from '../api/client'
import { NoScopeState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { Vehicle, Fleet } from '../types'

export default function Vehicles() {
  const { t } = useTranslation()
  const { scope, loading: scopeLoading, hasBusinessScope } = useOrganizationScope()
  const [vehicles, setVehicles] = useState<Vehicle[]>([])
  const [fleets, setFleets] = useState<Fleet[]>([])
  const [loading, setLoading] = useState(true)
  const [organizationID, setOrganizationID] = useState('')
  const [editing, setEditing] = useState<Partial<Vehicle> | null>(null)
  const [showForm, setShowForm] = useState(false)

  const load = async () => {
    if (!hasBusinessScope) {
      setVehicles([])
      setFleets([])
      setLoading(false)
      return
    }
    setLoading(true)
    try {
      const params = organizationID ? { org_id: organizationID } : undefined
      const [v, f] = await Promise.all([getVehicles(params), getFleets()])
      setVehicles(Array.isArray(v) ? v : [])
      setFleets(Array.isArray(f) ? f : [])
    } catch { /* ignore */ }
    setLoading(false)
  }

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, hasBusinessScope, organizationID])

  const handleSave = async () => {
    if (!editing) return
    if (editing.id) {
      await updateVehicle(editing.id, editing)
    } else {
      await createVehicle(editing)
    }
    setShowForm(false); setEditing(null); load()
  }

  const handleDelete = async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteVehicle(id); load()
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('vehicle.title')}</h2>
        <div className="toolbar-actions">
          {scope?.organizations.length ? (
            <label className="field-inline">
              <span>{t('scope.organization_filter')}</span>
              <select
                aria-label={t('scope.organization_filter')}
                value={organizationID}
                onChange={event => setOrganizationID(event.target.value)}
              >
                <option value="">{t('scope.all_organizations')}</option>
                {scope.organizations.map(org => (
                  <option key={org.id} value={org.id}>{org.name}</option>
                ))}
              </select>
            </label>
          ) : null}
          {hasBusinessScope && (
            <button className="btn-primary" onClick={() => { setEditing({}); setShowForm(true) }}>{t('vehicle.create')}</button>
          )}
        </div>
      </div>

      {showForm && (
        <div className="modal-overlay" onClick={() => setShowForm(false)}>
          <div className="modal" onClick={e => e.stopPropagation()}>
            <h3>{editing?.id ? t('vehicle.edit') : t('vehicle.create')}</h3>
            <input placeholder={t('vehicle.plate')} value={editing?.plate_no || editing?.plate || ''}
              onChange={e => setEditing(p => ({ ...p, plate_no: e.target.value, plate: e.target.value }))} />
            <input placeholder={t('vehicle.name')} value={editing?.name || ''}
              onChange={e => setEditing(p => ({ ...p, name: e.target.value }))} />
            <input placeholder={t('vehicle.model')} value={editing?.model || ''}
              onChange={e => setEditing(p => ({ ...p, model: e.target.value }))} />
            <select value={editing?.fleet_id || ''}
              onChange={e => setEditing(p => ({ ...p, fleet_id: e.target.value || null }))}>
              <option value="">{t('fleet')} — {t('common.select')}</option>
              {fleets.map(f => <option key={f.id} value={f.id}>{f.name}</option>)}
            </select>
            <div className="modal-actions">
              <button onClick={() => setShowForm(false)}>{t('common.cancel')}</button>
              <button className="btn-primary" onClick={handleSave}>{t('common.save')}</button>
            </div>
          </div>
        </div>
      )}

      {scopeLoading || loading ? <p>{t('common.loading')}</p> : !hasBusinessScope ? <NoScopeState /> : (
        <table className="data-table">
          <thead><tr>
            <th>{t('vehicle.plate')}</th>
            <th>{t('vehicle.name')}</th>
            <th>{t('vehicle.model')}</th>
            <th>{t('vehicle.fleet')}</th>
            <th>{t('vehicle.status')}</th>
            <th>{t('vehicle.lifecycle')}</th>
            <th>{t('common.action')}</th>
          </tr></thead>
          <tbody>
            {vehicles.length === 0 ? (
              <tr><td colSpan={7} className="empty">{t('vehicle.no_data')}</td></tr>
            ) : vehicles.map(v => (
              <tr key={v.id}>
                <td><strong><Link className="text-link" to={`/assets/${v.id}`}>{v.plate_no || v.plate || v.code || v.id}</Link></strong></td>
                <td>{v.name || '-'}</td>
                <td>{v.model}</td>
                <td>{fleets.find(f => f.id === v.fleet_id)?.name || '-'}</td>
                <td><span className={`badge badge-${v.status || 'offline'}`}>{v.status || '-'}</span></td>
                <td>{v.lifecycle_status || '-'}</td>
                <td>
                  <button className="btn-secondary" onClick={() => { setEditing(v); setShowForm(true) }}>{t('vehicle.edit')}</button>
                  <button className="btn-danger" onClick={() => handleDelete(v.id)}>{t('vehicle.delete')}</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
