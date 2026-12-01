import { useCallback, useState, useEffect, useMemo, useRef } from 'react'
import 'maplibre-gl/dist/maplibre-gl.css'
import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router-dom'
import { getGeofencesPage, createGeofence, updateGeofence, deleteGeofence, getMapSettings } from '../api/client'
import {
  buildResourceSearchParams,
  parseResourceQuery,
  resetResourcePage,
  RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceBulkBar,
  ResourceEmptyState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  useResourceFilterDraft,
  type ResourceColumn,
} from '../components/resource'
import { PermissionDeniedState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import { createMapAdapter } from '../map/adapterFactory'
import { useMapRuntime } from '../hooks/useMapRuntime'
import { FALLBACK_RASTER_MAP_SETTINGS } from '../map/mapLibreAdapter'
import type { MapAdapter } from '../map/types'
import type { Geofence, MapSettings, Pagination, ResourceListParams } from '../types'

const defaultPageSize = 20
const defaultSort = 'created_at:desc'

const emptyPagination: Pagination = {
  page: 1,
  page_size: defaultPageSize,
  total: 0,
  total_pages: 0,
}

export default function Geofences() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasTenantScope } = useOrganizationScope()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(
    () => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }),
    [searchParams],
  )
  const [geofences, setGeofences] = useState<Geofence[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [selectedKeys, setSelectedKeys] = useState<string[]>([])
  const [editing, setEditing] = useState<Partial<Geofence> | null>(null)
  const [previewing, setPreviewing] = useState<Geofence | null>(null)
  const [showForm, setShowForm] = useState(false)

  const stringParam = (key: string) => {
    const value = query[key]
    return typeof value === 'string' && value !== '' ? value : undefined
  }

  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize

  const updateQuery = useCallback((nextQuery: ResourceListParams) => {
    setSearchParams(buildResourceSearchParams(nextQuery))
  }, [setSearchParams])
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword'])
  const submitFilters = () => updateQuery(applyDraft(query))

  const updateFilter = (key: string, value: string) => {
    updateQuery(resetResourcePage({
      ...query,
      [key]: value || undefined,
    }))
  }

  const load = useCallback(() => {
    if (!hasTenantScope) {
      setGeofences([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    getGeofencesPage({
      page: currentPage,
      page_size: currentPageSize,
      keyword: stringParam('keyword'),
      status: stringParam('status'),
      type: stringParam('type'),
      sort: stringParam('sort') || defaultSort,
    }).then(res => {
      setGeofences(res.items)
      setPagination(res.pagination)
    }).catch(() => {
      setGeofences([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
    }).finally(() => setLoading(false))
  }, [hasTenantScope, currentPage, currentPageSize, query])

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, load])

  useEffect(() => {
    setSelectedKeys(keys => keys.filter(key => geofences.some(geofence => geofence.id === key)))
  }, [geofences])

  const handleSave = async () => {
    if (!editing) return
    if (editing.id) {
      await updateGeofence(editing.id, editing)
    } else {
      await createGeofence({ ...editing, geometry: 'POLYGON((121.38 31.18,121.56 31.18,121.56 31.30,121.38 31.30,121.38 31.18))' })
    }
    setShowForm(false); setEditing(null); load()
  }

  const handleDelete = useCallback(async (id: string) => {
    if (!window.confirm(t('common.confirm_delete'))) return
    await deleteGeofence(id); load()
  }, [load, t])

  const resetFilters = () => {
    updateQuery(resetResourcePage({
      page_size: currentPageSize,
      sort: stringParam('sort') || defaultSort,
    }))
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
      render: geofence => (
        <div className="table-actions">
          <button className="btn-secondary" onClick={() => { setEditing(geofence); setShowForm(true) }}>{t('geofence.edit')}</button>
          <button className="btn-secondary" onClick={() => setPreviewing(geofence)}>{t('geofence.preview_map')}</button>
          <button className="btn-danger" onClick={() => handleDelete(geofence.id)}>{t('geofence.delete')}</button>
        </div>
      ),
    },
  ], [handleDelete, t])

  const filters = (
    <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
      <label className="field-inline">
        <span>{t('common.search')}</span>
        <input
          aria-label={t('common.search')}
          value={draftValue('keyword')}
          onChange={event => setDraftValue('keyword', event.target.value)}
          placeholder={t('geofence.name')}
        />
      </label>
      <label className="field-inline">
        <span>{t('geofence.status')}</span>
        <select aria-label={t('geofence.status')} value={stringParam('status') || ''} onChange={event => updateFilter('status', event.target.value)}>
          <option value="">{t('common.filter')}</option>
          <option value="active">{t('geofence.status_active')}</option>
          <option value="inactive">{t('geofence.status_inactive')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('geofence.type')}</span>
        <select aria-label={t('geofence.type')} value={stringParam('type') || ''} onChange={event => updateFilter('type', event.target.value)}>
          <option value="">{t('common.filter')}</option>
          <option value="polygon">{t('geofence.type_polygon')}</option>
          <option value="circle">{t('geofence.type_circle')}</option>
          <option value="line">{t('geofence.type_line')}</option>
        </select>
      </label>
      <button className="btn-primary" type="submit">{t('common.filter')}</button>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </form>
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
      {previewing && <GeofenceMapPreview geofence={previewing} onClose={() => setPreviewing(null)} />}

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
          bulkBar={<ResourceBulkBar selectedCount={selectedKeys.length} onClear={() => setSelectedKeys([])} />}
          table={
            <ResourceTable
              rows={geofences}
              rowKey={geofence => geofence.id}
              columns={columns}
              selectedKeys={selectedKeys}
              onSelectionChange={setSelectedKeys}
              empty={<ResourceEmptyState label={t('geofence.no_data')} />}
            />
          }
          pagination={(
            <ResourcePagination
              pagination={pagination}
              onPageChange={nextPage => updateQuery({ ...query, page: nextPage })}
              pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS}
              onPageSizeChange={nextPageSize => updateQuery(resetResourcePage({ ...query, page_size: nextPageSize }))}
            />
          )}
        />
      )}
    </div>
  )
}

function GeofenceMapPreview({ geofence, onClose }: { geofence: Geofence; onClose: () => void }) {
  const { t } = useTranslation()
  const mapContainer = useRef<HTMLDivElement | null>(null)
  const mapRef = useRef<MapAdapter | null>(null)
  const [settings, setSettings] = useState<MapSettings>(FALLBACK_RASTER_MAP_SETTINGS)
  const { runtime: mapRuntime, displaySettings } = useMapRuntime(settings)
  const [mapReady, setMapReady] = useState(false)
  const points = useMemo(() => parsePolygonWKT(geofence.display_geometry || geofence.geometry), [geofence.display_geometry, geofence.geometry])

  useEffect(() => {
    let cancelled = false
    getMapSettings().then(next => {
      if (!cancelled) setSettings(next || FALLBACK_RASTER_MAP_SETTINGS)
    }).catch(() => {
      if (!cancelled) setSettings(FALLBACK_RASTER_MAP_SETTINGS)
    })
    return () => { cancelled = true }
  }, [])

  useEffect(() => {
    if (!mapRuntime || !mapContainer.current || mapRef.current || !points.length) return
    const center = centroid(points)
    const map = createMapAdapter({
      container: mapContainer.current,
      settings: mapRuntime.settings,
      center,
      zoom: 12,
    })
    map.addNavigationControl('top-right')
    map.onLoad(() => setMapReady(true))
    mapRef.current = map
    return () => {
      map.destroy()
      mapRef.current = null
      setMapReady(false)
    }
  }, [points, mapRuntime])

  useEffect(() => {
    const map = mapRef.current
    if (!map || !mapReady || points.length < 3) return
    map.setPolygon({
      id: `geofence-${geofence.id}`,
      points,
      color: '#dc2626',
      fillColor: '#ef4444',
      opacity: 0.14,
    })
    map.fitBounds(points, { padding: 72, maxZoom: 14, duration: 0 })
  }, [geofence.id, mapReady, points])

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal modal-large geofence-preview-modal" role="dialog" aria-modal="true" aria-label={t('geofence.preview_map')} onClick={event => event.stopPropagation()}>
        <h3>{geofence.name}</h3>
        {points.length ? (
          <div className="geofence-map-preview" ref={mapContainer} />
        ) : (
          <div className="empty-state">{t('geofence.preview_unavailable')}</div>
        )}
        <div className="modal-context">
          {displaySettings.provider} · {displaySettings.render_mode || 'native'} · {displaySettings.display_coord_system}
        </div>
        <div className="modal-actions">
          <button type="button" onClick={onClose}>{t('common.close')}</button>
        </div>
      </div>
    </div>
  )
}

function parsePolygonWKT(value: unknown) {
  if (typeof value !== 'string') return []
  const match = value.match(/POLYGON\s*\(\((.+)\)\)/i)
  if (!match) return []
  return match[1].split(',').map(pair => {
    const [lng, lat] = pair.trim().split(/\s+/).map(Number)
    if (!Number.isFinite(lng) || !Number.isFinite(lat)) return null
    return { lng, lat }
  }).filter((point): point is { lng: number; lat: number } => point !== null)
}

function centroid(points: Array<{ lng: number; lat: number }>) {
  if (!points.length) return { lng: 116.4074, lat: 39.9042 }
  const total = points.reduce((sum, point) => ({ lng: sum.lng + point.lng, lat: sum.lat + point.lat }), { lng: 0, lat: 0 })
  return { lng: total.lng / points.length, lat: total.lat / points.length }
}
