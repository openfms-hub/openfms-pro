import { useState, useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { getDevices, deleteDevice } from '../api/client'
import type { Device } from '../types'

export default function Devices() {
  const { t } = useTranslation()
  const [devices, setDevices] = useState<Device[]>([])
  const [loading, setLoading] = useState(true)
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const pageSize = 20

  useEffect(() => {
    setLoading(true)
    getDevices({ page, page_size: pageSize, search }).then(res => {
      setDevices(Array.isArray(res) ? res : [])
    }).catch(() => {}).finally(() => setLoading(false))
  }, [page, search])

  const handleDelete = async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteDevice(id)
    setDevices(prev => prev.filter(d => d.id !== id))
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('device.title')}</h2>
        <input className="search-input" placeholder={t('device.search')} value={search}
          onChange={e => { setSearch(e.target.value); setPage(1) }} />
      </div>
      {loading ? <p>{t('common.loading')}</p> : (
        <table className="data-table">
          <thead>
            <tr>
              <th>{t('device.name')}</th>
              <th>{t('device.device_id')}</th>
              <th>{t('device.phone')}</th>
              <th>{t('device.protocol')}</th>
              <th>{t('device.status')}</th>
              <th>{t('device.vehicle')}</th>
              <th>{t('common.action')}</th>
            </tr>
          </thead>
          <tbody>
            {devices.length === 0 ? (
              <tr><td colSpan={7} className="empty">{t('device.no_data')}</td></tr>
            ) : devices.map(d => (
              <tr key={d.id}>
                <td>{d.name}</td>
                <td><code>{d.device_id}</code></td>
                <td>{d.phone}</td>
                <td>{d.protocol}</td>
                <td><span className={`badge badge-${d.status}`}>{d.status}</span></td>
                <td>{d.vehicle_id || '-'}</td>
                <td><button className="btn-danger" onClick={() => handleDelete(d.id)}>{t('device.delete')}</button></td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <div className="pagination">
        <button disabled={page <= 1} onClick={() => setPage(p => p - 1)}>{t('common.page')} {page - 1}</button>
        <span>{t('common.page')} {page}</span>
        <button onClick={() => setPage(p => p + 1)}>{page + 1}</button>
      </div>
    </div>
  )
}