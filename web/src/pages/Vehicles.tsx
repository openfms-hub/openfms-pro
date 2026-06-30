import { useState, useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { getVehicles, createVehicle, updateVehicle, deleteVehicle, getFleets } from '../api/client'
import type { Vehicle, Fleet } from '../types'

export default function Vehicles() {
  const { t } = useTranslation()
  const [vehicles, setVehicles] = useState<Vehicle[]>([])
  const [fleets, setFleets] = useState<Fleet[]>([])
  const [loading, setLoading] = useState(true)
  const [editing, setEditing] = useState<Partial<Vehicle> | null>(null)
  const [showForm, setShowForm] = useState(false)

  const load = async () => {
    setLoading(true)
    try {
      const [v, f] = await Promise.all([getVehicles(), getFleets()])
      setVehicles(Array.isArray(v) ? v : [])
      setFleets(Array.isArray(f) ? f : [])
    } catch { /* ignore */ }
    setLoading(false)
  }

  useEffect(() => { load() }, [])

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
        <button className="btn-primary" onClick={() => { setEditing({}); setShowForm(true) }}>{t('vehicle.create')}</button>
      </div>

      {showForm && (
        <div className="modal-overlay" onClick={() => setShowForm(false)}>
          <div className="modal" onClick={e => e.stopPropagation()}>
            <h3>{editing?.id ? t('vehicle.edit') : t('vehicle.create')}</h3>
            <input placeholder={t('vehicle.plate')} value={editing?.plate || ''}
              onChange={e => setEditing(p => ({ ...p, plate: e.target.value }))} />
            <input placeholder={t('vehicle.model')} value={editing?.model || ''}
              onChange={e => setEditing(p => ({ ...p, model: e.target.value }))} />
            <input placeholder={t('vehicle.brand')} value={editing?.brand || ''}
              onChange={e => setEditing(p => ({ ...p, brand: e.target.value }))} />
            <input placeholder={t('vehicle.color')} value={editing?.color || ''}
              onChange={e => setEditing(p => ({ ...p, color: e.target.value }))} />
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

      {loading ? <p>{t('common.loading')}</p> : (
        <table className="data-table">
          <thead><tr>
            <th>{t('vehicle.plate')}</th>
            <th>{t('vehicle.brand')}</th>
            <th>{t('vehicle.model')}</th>
            <th>{t('vehicle.color')}</th>
            <th>{t('vehicle.fleet')}</th>
            <th>{t('common.action')}</th>
          </tr></thead>
          <tbody>
            {vehicles.length === 0 ? (
              <tr><td colSpan={6} className="empty">{t('vehicle.no_data')}</td></tr>
            ) : vehicles.map(v => (
              <tr key={v.id}>
                <td><strong>{v.plate}</strong></td>
                <td>{v.brand}</td>
                <td>{v.model}</td>
                <td>{v.color}</td>
                <td>{fleets.find(f => f.id === v.fleet_id)?.name || '-'}</td>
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