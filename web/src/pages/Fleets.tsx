import { useState, useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { getFleets, createFleet, updateFleet, deleteFleet } from '../api/client'
import type { Fleet } from '../types'

export default function Fleets() {
  const { t } = useTranslation()
  const [fleets, setFleets] = useState<Fleet[]>([])
  const [loading, setLoading] = useState(true)
  const [editing, setEditing] = useState<Partial<Fleet> | null>(null)
  const [showForm, setShowForm] = useState(false)

  const load = () => {
    setLoading(true)
    getFleets().then(res => {
      setFleets(Array.isArray(res) ? res : [])
    }).catch(() => {}).finally(() => setLoading(false))
  }

  useEffect(() => { load() }, [])

  const handleSave = async () => {
    if (!editing) return
    if (editing.id) {
      await updateFleet(editing.id, editing)
    } else {
      await createFleet(editing)
    }
    setShowForm(false)
    setEditing(null)
    load()
  }

  const handleDelete = async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteFleet(id)
    load()
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('fleet.title')}</h2>
        <button className="btn-primary" onClick={() => { setEditing({}); setShowForm(true) }}>{t('fleet.create')}</button>
      </div>

      {showForm && (
        <div className="modal-overlay" onClick={() => setShowForm(false)}>
          <div className="modal" onClick={e => e.stopPropagation()}>
            <h3>{editing?.id ? t('fleet.edit') : t('fleet.create')}</h3>
            <input placeholder={t('fleet.name')} value={editing?.name || ''}
              onChange={e => setEditing(prev => ({ ...prev, name: e.target.value }))} />
            <textarea placeholder={t('fleet.description')} value={editing?.description || ''}
              onChange={e => setEditing(prev => ({ ...prev, description: e.target.value }))} />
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
            <th>{t('fleet.name')}</th>
            <th>{t('fleet.description')}</th>
            <th>{t('fleet.vehicle_count')}</th>
            <th>{t('common')}</th>
          </tr></thead>
          <tbody>
            {fleets.length === 0 ? (
              <tr><td colSpan={4} className="empty">{t('fleet.no_data')}</td></tr>
            ) : fleets.map(f => (
              <tr key={f.id}>
                <td>{f.name}</td>
                <td>{f.description}</td>
                <td>-</td>
                <td>
                  <button className="btn-secondary" onClick={() => { setEditing(f); setShowForm(true) }}>{t('fleet.edit')}</button>
                  <button className="btn-danger" onClick={() => handleDelete(f.id)}>{t('fleet.delete')}</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}