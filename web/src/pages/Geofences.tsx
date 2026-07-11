import { useState, useEffect, useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import { getGeofencesPage, createGeofence, updateGeofence, deleteGeofence } from '../api/client'
import {
  ResourceEmptyState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  type ResourceColumn,
} from '../components/resource'
import { PermissionDeniedState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { Geofence, Pagination } from '../types'

const pageSize = 20

const emptyPagination: Pagination = {
  page: 1,
  page_size: pageSize,
  total: 0,
  total_pages: 0,
}

export default function Geofences() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasTenantScope } = useOrganizationScope()
  const [geofences, setGeofences] = useState<Geofence[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [status, setStatus] = useState('')
  const [type, setType] = useState('')
  const [editing, setEditing] = useState<Partial<Geofence> | null>(null)
  const [showForm, setShowForm] = useState(false)

  const load = () => {
    if (!hasTenantScope) {
      setGeofences([])
      setPagination(emptyPagination)
      setLoading(false)
      return
    }
    setLoading(true)
    getGeofencesPage({
      page,
      page_size: pageSize,
      keyword: keyword || undefined,
      status: status || undefined,
      type: type || undefined,
      sort: 'created_at:desc',
    }).then(res => {
      setGeofences(res.items)
      setPagination(res.pagination)
    }).catch(() => {
      setGeofences([])
      setPagination(emptyPagination)
    }).finally(() => setLoading(false))
  }

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, hasTenantScope, page, keyword, status, type])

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

  const resetFilters = () => {
    setKeyword('')
    setStatus('')
    setType('')
    setPage(1)
  }

  const columns = useMemo<ResourceColumn<Geofence>[]>(() => [
    { key: 'name', header: t('geofence.name'), render: geofence => geofence.name },
    { key: 'type', header: t('geofence.type'), render: geofence => geofence.type || '-' },
    {
      key: 'status',
      header: t('geofence.status'),
      render: geofence => <span className={`badge badge-${geofence.status || 'offline'}`}>{geofence.status || '-'}</span>,
    },
    { key: 'scope', header: t('geofence.scope'), render: geofence => geofence.scopes?.map(scope => scope.scope_type).join(', ') || '-' },
    {
      key: 'actions',
      header: t('common.action'),
      render: geofence => <button className="btn-danger" onClick={() => handleDelete(geofence.id)}>{t('geofence.delete')}</button>,
    },
  ], [t])

  const filters = (
    <>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={keyword}
          onChange={event => { setKeyword(event.target.value); setPage(1) }}
          placeholder={t('geofence.name')}
        />
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label={t('geofence.status')} value={status} onChange={event => { setStatus(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="active">geofence.status_active</option>
          <option value="disabled">geofence.status_disabled</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label={t('geofence.type')} value={type} onChange={event => { setType(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="polygon">geofence.type_polygon</option>
          <option value="circle">geofence.type_circle</option>
          <option value="line">geofence.type_line</option>
        </select>
      </label>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </>
  )

  return (
    <div className="page">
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

      {scopeLoading || loading ? (
        <>
          <div className="page-header">
            <h2>{t('geofence.title')}</h2>
          </div>
          <p>{t('common.loading')}</p>
        </>
      ) : !hasTenantScope ? <PermissionDeniedState /> : (
        <ResourceWorkspace
          title={t('geofence.title')}
          countLabel={`${t('common.total')} ${pagination.total}`}
          actions={<button className="btn-primary" onClick={() => { setEditing({}); setShowForm(true) }}>{t('geofence.create')}</button>}
          filters={filters}
          table={
            <ResourceTable
              rows={geofences}
              rowKey={geofence => geofence.id}
              columns={columns}
              empty={<ResourceEmptyState label={t('geofence.no_data')} />}
            />
          }
          pagination={<ResourcePagination pagination={pagination} onPageChange={setPage} />}
        />
      )}
    </div>
  )
}
