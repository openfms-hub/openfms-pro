import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import {
  createDriver, createDriverAssignment, disableDriver, enableDriver, endDriverAssignment,
  getAssetsPage, getDriver, getDriverAssignmentsPage, getDriversPage, suspendDriver, updateDriver,
} from '../api/client'
import {
  buildResourceSearchParams, parseResourceQuery, resetResourcePage, RESOURCE_PAGE_SIZE_OPTIONS,
  ResourceDrawer, ResourceEmptyState, ResourceErrorState, ResourcePagination, ResourceTable,
  ResourceWorkspace, ResourceWorkspaceDockLayout, useResourceFilterDraft, type ResourceColumn,
} from '../components/resource'
import { FieldHint } from '../components/FieldHint'
import { DockableOrganizationTreePanel } from '../components/organization'
import { NoScopeState } from '../components/ScopeState'
import { useAuth } from '../hooks/useAuth'
import { organizationsWithinActiveScope, resolvePageOrganizationScope, useOrganizationScope } from '../hooks/useOrganizationScope'
import { useOrganizationTreeDockPreference } from '../hooks/useOrganizationTreeDockPreference'
import type {
  DriverAssignmentCreateInput, DriverAssignmentRecord, DriverAssignmentType, DriverCreateInput,
  DriverRecord, DriverUpdateInput, Pagination, ResourceListParams, VehicleAsset,
} from '../types'

const defaultPageSize = 20
const defaultSort = 'name:asc'
const emptyPagination: Pagination = { page: 1, page_size: defaultPageSize, total: 0, total_pages: 0 }
const emptyCreate: DriverCreateInput = { org_id: null, name: '', phone: '', email: '', employee_no: '', license_no: '', license_class: '', license_expiry: null }
const formatDateTime = (value?: string | null) => value ? new Date(value).toLocaleString() : '-'
const toLocalDateTime = (value: Date) => new Date(value.getTime() - value.getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
const requiredLabel = (label: string) => <>{label}<span className="required-mark">*</span></>

type AssignmentForm = {
  asset_id: string
  assignment_type: DriverAssignmentType
  effective_from: string
  effective_to: string
}

function apiErrorCode(error: unknown): string | undefined {
  const response = (error as { response?: { data?: { error?: { code?: string } } } })?.response
  return response?.data?.error?.code
}

export default function Drivers() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const { scope, activeScope, loading: scopeLoading, hasBusinessScope, hasTenantScope } = useOrganizationScope()
  const { dockPosition } = useOrganizationTreeDockPreference()
  const [searchParams, setSearchParams] = useSearchParams()
  const query = useMemo(() => parseResourceQuery(searchParams, { defaultSort, defaultPageSize }), [searchParams])
  const [items, setItems] = useState<DriverRecord[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [failed, setFailed] = useState(false)
  const [selected, setSelected] = useState<DriverRecord | null>(null)
  const [detail, setDetail] = useState<DriverRecord | null>(null)
  const [createForm, setCreateForm] = useState<DriverCreateInput | null>(null)
  const [editForm, setEditForm] = useState<DriverUpdateInput | null>(null)
  const [assignments, setAssignments] = useState<DriverAssignmentRecord[]>([])
  const [assignmentForm, setAssignmentForm] = useState<AssignmentForm | null>(null)
  const [assignmentAssets, setAssignmentAssets] = useState<VehicleAsset[]>([])
  const [busy, setBusy] = useState(false)
  const [actionError, setActionError] = useState('')

  const canRead = !!user?.permissions.includes('person:read')
  const canReadAssignments = canRead && !!user?.permissions.includes('vehicle:read')
  const canWrite = !!user?.permissions.includes('person:write') && hasBusinessScope
  const canAssign = canWrite && canReadAssignments && !!user?.permissions.includes('vehicle:write')
  const stringParam = (key: string) => typeof query[key] === 'string' && query[key] !== '' ? query[key] as string : undefined
  const currentPage = typeof query.page === 'number' ? query.page : 1
  const currentPageSize = typeof query.page_size === 'number' ? query.page_size : defaultPageSize
  const visibleOrganizations = useMemo(() => organizationsWithinActiveScope(scope, activeScope), [scope, activeScope])
  const pageOrganizationScope = useMemo(
    () => resolvePageOrganizationScope(activeScope, visibleOrganizations, stringParam('organization_id')),
    [activeScope, visibleOrganizations, query],
  )
  const updateQuery = useCallback((next: ResourceListParams) => setSearchParams(buildResourceSearchParams(next)), [setSearchParams])
  const { draftValue, setDraftValue, applyDraft } = useResourceFilterDraft(query, ['keyword'])
  const submitFilters = () => updateQuery(applyDraft(query))
  const updateFilter = (key: string, value: string) => updateQuery(resetResourcePage({ ...query, [key]: value || undefined }))

  const load = useCallback(async () => {
    if (!canRead || !hasBusinessScope || pageOrganizationScope.outOfScope) {
      setItems([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setLoading(false)
      return
    }
    setLoading(true)
    setFailed(false)
    try {
      const response = await getDriversPage({
        page: currentPage, page_size: currentPageSize, keyword: stringParam('keyword'),
        driver_id: stringParam('driver_id'),
        organization_id: pageOrganizationScope.organizationId, status: stringParam('status'),
        license_status: stringParam('license_status'), sort: stringParam('sort') || defaultSort,
      })
      setItems(response.items)
      setPagination(response.pagination)
    } catch {
      setItems([])
      setPagination({ ...emptyPagination, page_size: currentPageSize })
      setFailed(true)
    } finally {
      setLoading(false)
    }
  }, [canRead, hasBusinessScope, pageOrganizationScope, currentPage, currentPageSize, query])

  useEffect(() => { if (!scopeLoading) void load() }, [scopeLoading, load])
  useEffect(() => {
    if (!selected) { setDetail(null); setAssignments([]); return }
    let live = true
    const historyPromise = canReadAssignments
      ? getDriverAssignmentsPage({ page: 1, page_size: 20, driver_id: selected.id, sort: 'effective_from:desc' })
      : Promise.resolve({ items: [] as DriverAssignmentRecord[], pagination: emptyPagination })
    Promise.all([getDriver(selected.id), historyPromise]).then(([value, history]) => {
      if (live) { setDetail(value); setAssignments(history.items) }
    }).catch(() => { if (live) { setDetail(selected); setAssignments([]) } })
    return () => { live = false }
  }, [selected, canReadAssignments])
  useEffect(() => {
    const requestedDriverID = stringParam('driver_id')
    if (requestedDriverID) {
      setSelected(items.find(item => item.id === requestedDriverID) || null)
      return
    }
    setSelected(current => current && items.some(item => item.id === current.id) ? current : null)
  }, [items, query])

  const operationError = (error: unknown, errorKey: string) => {
    const code = apiErrorCode(error)
    return code ? t(`assignment.errors.${code}`, { defaultValue: t(errorKey) }) : t(errorKey)
  }

  const mutate = async (action: () => Promise<unknown>, errorKey = 'driver.operation_failed') => {
    setBusy(true)
    setActionError('')
    try {
      await action()
      setCreateForm(null)
      setEditForm(null)
      setAssignmentForm(null)
      await load()
      if (selected) {
        const historyPromise = canReadAssignments
          ? getDriverAssignmentsPage({ page: 1, page_size: 20, driver_id: selected.id, sort: 'effective_from:desc' })
          : Promise.resolve({ items: [] as DriverAssignmentRecord[], pagination: emptyPagination })
        const [nextDetail, history] = await Promise.all([getDriver(selected.id), historyPromise])
        setDetail(nextDetail)
        setAssignments(history.items)
      }
    } catch (error) {
      setActionError(operationError(error, errorKey))
    } finally {
      setBusy(false)
    }
  }
  const openCreate = () => {
    const orgID = activeScope.kind === 'organization' ? activeScope.organization_id : null
    setActionError('')
    setCreateForm({ ...emptyCreate, org_id: orgID })
  }
  const openEdit = () => {
    const value = detail || selected
    if (!value) return
    setActionError('')
    setEditForm({ org_id: value.org_id || null, name: value.name, phone: value.phone || '', email: value.email || '', license_no: value.license_no || '', license_class: value.license_class || '', license_expiry: value.license_expiry || null })
  }
  const submitCreate = (event: FormEvent) => { event.preventDefault(); if (createForm) void mutate(() => createDriver(createForm)) }
  const submitEdit = (event: FormEvent) => { event.preventDefault(); if (selected && editForm) void mutate(() => updateDriver(selected.id, editForm)) }
  const openAssignment = async () => {
    if (!selected) return
    setActionError('')
    try {
      const [assets, currentAssignments] = await Promise.all([
        getAssetsPage({ page: 1, page_size: 100, organization_id: pageOrganizationScope.organizationId, status: 'active', sort: 'last_seen_at:desc' }),
        getDriverAssignmentsPage({ page: 1, page_size: 100, organization_id: pageOrganizationScope.organizationId, status: 'current' }),
      ])
      const occupiedAssetIDs = new Set(currentAssignments.items.map(assignment => assignment.asset_id))
      const candidates = assets.items.filter(asset => asset.lifecycle_status !== 'retired' && !occupiedAssetIDs.has(asset.id))
      setAssignmentAssets(candidates)
      setAssignmentForm({ asset_id: candidates[0]?.id || '', assignment_type: 'primary', effective_from: toLocalDateTime(new Date()), effective_to: '' })
      if (!candidates.length) setActionError(t('assignment.no_available_assets'))
    } catch (error) {
      setActionError(operationError(error, 'assignment.operation_failed'))
    }
  }
  const submitAssignment = (event: FormEvent) => {
    event.preventDefault()
    if (!selected || !assignmentForm || !assignmentForm.asset_id || !assignmentForm.effective_from) return
    const input: DriverAssignmentCreateInput = {
      driver_id: selected.id,
      asset_id: assignmentForm.asset_id,
      assignment_type: assignmentForm.assignment_type,
      effective_from: new Date(assignmentForm.effective_from).toISOString(),
      effective_to: assignmentForm.effective_to ? new Date(assignmentForm.effective_to).toISOString() : null,
    }
    void mutate(() => createDriverAssignment(input), 'assignment.operation_failed')
  }
  const closeDrawer = () => {
    if (stringParam('driver_id')) updateQuery({ ...query, driver_id: undefined })
    setSelected(null)
  }

  const columns = useMemo<ResourceColumn<DriverRecord>[]>(() => [
    { key: 'driver', header: t('driver.driver'), render: driver => <div className="resource-asset-cell"><strong>{driver.name}</strong><span className="muted-count">{driver.employee_no || '-'}</span></div> },
    { key: 'organization', header: t('driver.organization'), render: driver => driver.org_name || t('driver.unassigned') },
    { key: 'status', header: t('driver.status'), render: driver => <span className={`badge badge-${driver.driver_status}`}>{t(`driver.statuses.${driver.driver_status}`)}</span> },
    { key: 'license_class', header: t('driver.license_class'), render: driver => driver.license_class?.toUpperCase() || '-' },
    { key: 'license_status', header: t('driver.license_status'), render: driver => <span className={`badge driver-license-${driver.license_status}`}>{t(`driver.license_statuses.${driver.license_status}`)}</span> },
    { key: 'assets', header: t('driver.current_assets'), render: driver => driver.active_assignment_count },
    { key: 'actions', header: t('common.action'), render: driver => <button className="btn-secondary" type="button" onClick={() => setSelected(driver)}>{t('driver.inspect')}</button> },
  ], [t])

  const filters = <form className="resource-filter-form" onSubmit={event => { event.preventDefault(); submitFilters() }}>
    <label className="field-inline"><span>{t('common.search')}</span><input aria-label={t('common.search')} value={draftValue('keyword')} onChange={event => setDraftValue('keyword', event.target.value)} /></label>
    <label className="field-inline"><span>{t('driver.status')}</span><select aria-label={t('driver.status')} value={stringParam('status') || ''} onChange={event => updateFilter('status', event.target.value)}><option value="">{t('driver.all_statuses')}</option><option value="active">{t('driver.statuses.active')}</option><option value="suspended">{t('driver.statuses.suspended')}</option><option value="inactive">{t('driver.statuses.inactive')}</option></select></label>
    <label className="field-inline"><span>{t('driver.license_status')}</span><select aria-label={t('driver.license_status')} value={stringParam('license_status') || ''} onChange={event => updateFilter('license_status', event.target.value)}><option value="">{t('driver.all_license_statuses')}</option><option value="valid">{t('driver.license_statuses.valid')}</option><option value="expiring">{t('driver.license_statuses.expiring')}</option><option value="expired">{t('driver.license_statuses.expired')}</option><option value="missing">{t('driver.license_statuses.missing')}</option></select></label>
    <button className="btn-primary" type="submit">{t('common.filter')}</button>
    <button className="btn-secondary" type="button" onClick={() => updateQuery({ page_size: currentPageSize, sort: defaultSort })}>{t('resource.reset_filters')}</button>
    <button className="btn-secondary" type="button" onClick={() => void load()}>{t('resource.refresh')}</button>
  </form>

  const shown = detail || selected
  const drawer = shown ? <ResourceDrawer title={shown.name} onClose={closeDrawer}>
    <section className="driver-assignment-summary"><h4>{t('driver.profile')}</h4>
    <div className="detail-grid">
      <div><span>{t('driver.employee_no')}</span><strong>{shown.employee_no || '-'}</strong></div><div><span>{t('driver.organization')}</span><strong>{shown.org_name || t('driver.unassigned')}</strong></div>
      <div><span>{t('driver.status')}</span><strong>{t(`driver.statuses.${shown.driver_status}`)}</strong></div><div><span>{t('driver.phone')}</span><strong>{shown.phone || '-'}</strong></div>
      <div><span>{t('driver.email')}</span><strong>{shown.email || '-'}</strong></div><div><span>{t('driver.license_no')}</span><strong>{shown.license_no || '-'}</strong></div>
      <div><span>{t('driver.license_class')}</span><strong>{shown.license_class?.toUpperCase() || '-'}</strong></div><div><span>{t('driver.license_expiry')}</span><strong>{shown.license_expiry || '-'}</strong></div>
      <div><span>{t('driver.license_status')}</span><strong>{t(`driver.license_statuses.${shown.license_status}`)}</strong></div>
    </div>
    </section>
    <section className="driver-assignment-summary"><h4>{t('driver.current_assets')}</h4>{shown.current_assets?.length ? shown.current_assets.map(assignment => <div className="driver-assignment-row" key={assignment.assignment_id}><strong><Link className="text-link" to={`/assets/${assignment.asset_id}`}>{assignment.asset_name || assignment.asset_code}</Link></strong><span>{t(`assignment.types.${assignment.assignment_type}`)} · {formatDateTime(assignment.effective_from)}</span></div>) : <p>{t('driver.no_assignments')}</p>}</section>
    <section className="driver-assignment-summary"><h4>{t('assignment.history')}</h4>{assignments.length ? assignments.map(assignment => <div className="driver-assignment-history-row" key={assignment.id}><div><strong><Link className="text-link" to={`/assets/${assignment.asset_id}`}>{assignment.asset_name || assignment.asset_code}</Link></strong><span>{t(`assignment.types.${assignment.assignment_type}`)} · {formatDateTime(assignment.effective_from)} - {assignment.effective_to ? formatDateTime(assignment.effective_to) : t('assignment.open_ended')}</span></div><span className={`badge assignment-status-${assignment.status}`}>{t(`assignment.statuses.${assignment.status}`)}</span>{canAssign && assignment.status === 'current' ? <button className="btn-secondary" type="button" disabled={busy} onClick={() => { if (window.confirm(t('assignment.confirm_end'))) void mutate(() => endDriverAssignment(assignment.id), 'assignment.operation_failed') }}>{t('assignment.end')}</button> : null}</div>) : <p>{t('assignment.no_history')}</p>}</section>
    {actionError ? <p className="context-error">{actionError}</p> : null}
    {canWrite ? <div className="drawer-actions"><button className="btn-secondary" type="button" onClick={openEdit}>{t('driver.edit')}</button>{canAssign && shown.driver_status === 'active' ? <button className="btn-primary" type="button" onClick={() => void openAssignment()}>{t('assignment.create')}</button> : null}{shown.driver_status === 'active' ? <button className="btn-secondary" type="button" disabled={busy} onClick={() => void mutate(() => suspendDriver(shown.id))}>{t('driver.suspend')}</button> : null}{shown.driver_status !== 'inactive' ? <button className="btn-danger" type="button" disabled={busy} onClick={() => { if (window.confirm(t('driver.confirm_disable'))) void mutate(() => disableDriver(shown.id)) }}>{t('driver.disable')}</button> : null}{shown.driver_status !== 'active' ? <button className="btn-primary" type="button" disabled={busy} onClick={() => void mutate(() => enableDriver(shown.id))}>{t('driver.enable')}</button> : null}</div> : null}
  </ResourceDrawer> : undefined

  if (scopeLoading || loading) return <div className="page"><p>{t('common.loading')}</p></div>
  if (!hasBusinessScope) return <div className="page"><NoScopeState /></div>
  if (!canRead) return <div className="page"><ResourceErrorState label={t('scope.permission_denied')} /></div>

  const dockPanel = dockPosition !== 'hidden' && visibleOrganizations.length ? <DockableOrganizationTreePanel position={dockPosition} organizations={visibleOrganizations} activeScope={activeScope} selectedId={stringParam('organization_id')} onSelect={organizationId => updateFilter('organization_id', organizationId)} onClear={() => updateFilter('organization_id', '')} /> : null
  const workspace = <ResourceWorkspace title={t('driver.title')} countLabel={`${t('common.total')} ${pagination.total}`} actions={canWrite ? <button className="btn-primary" type="button" onClick={openCreate}>{t('driver.create')}</button> : undefined} filters={filters} state={pageOrganizationScope.outOfScope ? <ResourceErrorState label={t('scope.out_of_scope')} /> : failed ? <ResourceErrorState label={t('driver.load_failed')} /> : undefined} table={<ResourceTable rows={items} rowKey={driver => driver.id} columns={columns} empty={<ResourceEmptyState label={t('driver.no_data')} />} />} pagination={<ResourcePagination pagination={pagination} pageSizeOptions={RESOURCE_PAGE_SIZE_OPTIONS} onPageChange={page => updateQuery({ ...query, page })} onPageSizeChange={pageSize => updateQuery(resetResourcePage({ ...query, page_size: pageSize }))} />} drawer={drawer} />

  return <div className="page">
    <ResourceWorkspaceDockLayout dockPosition={dockPosition} dockPanel={dockPanel}>
      {workspace}
    </ResourceWorkspaceDockLayout>
    {createForm ? <DriverModal title={t('driver.create')} form={createForm} employeeNo={createForm.employee_no} organizations={visibleOrganizations} allowUnassigned={hasTenantScope} busy={busy} error={actionError} onChange={next => setCreateForm({ ...createForm, ...next })} onEmployeeNoChange={employee_no => setCreateForm({ ...createForm, employee_no })} onClose={() => setCreateForm(null)} onSubmit={submitCreate} /> : null}
    {editForm ? <DriverModal title={t('driver.edit')} form={editForm} organizations={visibleOrganizations} allowUnassigned={hasTenantScope} busy={busy} error={actionError} onChange={setEditForm} onClose={() => setEditForm(null)} onSubmit={submitEdit} /> : null}
    {assignmentForm ? <AssignmentModal form={assignmentForm} assets={assignmentAssets} busy={busy} error={actionError} onChange={setAssignmentForm} onClose={() => setAssignmentForm(null)} onSubmit={submitAssignment} /> : null}
  </div>
}

function DriverModal({ title, form, employeeNo, organizations, allowUnassigned, busy, error, onChange, onEmployeeNoChange, onClose, onSubmit }: {
  title: string; form: DriverUpdateInput; employeeNo?: string; organizations: { id: string; name: string }[]; allowUnassigned: boolean; busy: boolean; error: string;
  onChange: (form: DriverUpdateInput) => void; onEmployeeNoChange?: (value: string) => void; onClose: () => void; onSubmit: (event: FormEvent) => void;
}) {
  const { t } = useTranslation()
  return <div className="modal-overlay" onClick={onClose}><form className="modal modal-large modal-scrollable driver-modal" role="dialog" aria-label={title} onClick={event => event.stopPropagation()} onSubmit={onSubmit}><h3>{title}</h3><div className="driver-form-grid">
    <label className="modal-field"><span>{requiredLabel(t('driver.name'))}</span><input aria-label={t('driver.name')} required maxLength={128} value={form.name} onChange={event => onChange({ ...form, name: event.target.value })} /></label>
    {onEmployeeNoChange ? <label className="modal-field"><span>{t('driver.employee_no')}<FieldHint text={t('driver.employee_no_help')} /></span><input aria-label={t('driver.employee_no')} maxLength={64} value={employeeNo || ''} onChange={event => onEmployeeNoChange(event.target.value)} /></label> : null}
    <label className="modal-field"><span>{allowUnassigned ? t('driver.organization') : requiredLabel(t('driver.organization'))}<FieldHint text={t('driver.organization_help')} /></span><select aria-label={t('driver.organization')} required={!allowUnassigned} value={form.org_id || ''} onChange={event => onChange({ ...form, org_id: event.target.value || null })}>{allowUnassigned ? <option value="">{t('driver.unassigned')}</option> : <option value="">{t('common.select')}</option>}{organizations.map(organization => <option key={organization.id} value={organization.id}>{organization.name}</option>)}</select></label>
    <label className="modal-field"><span>{t('driver.phone')}</span><input maxLength={32} value={form.phone} onChange={event => onChange({ ...form, phone: event.target.value })} /></label>
    <label className="modal-field"><span>{t('driver.email')}</span><input type="email" value={form.email} onChange={event => onChange({ ...form, email: event.target.value })} /></label>
    <label className="modal-field"><span>{t('driver.license_no')}</span><input maxLength={64} value={form.license_no} onChange={event => onChange({ ...form, license_no: event.target.value })} /></label>
    <label className="modal-field"><span>{t('driver.license_class')}</span><input maxLength={32} value={form.license_class} onChange={event => onChange({ ...form, license_class: event.target.value })} /></label>
    <label className="modal-field"><span>{t('driver.license_expiry')}<FieldHint text={t('driver.license_expiry_help')} /></span><input aria-label={t('driver.license_expiry')} type="date" value={form.license_expiry || ''} onChange={event => onChange({ ...form, license_expiry: event.target.value || null })} /></label>
  </div>{error ? <p className="context-error">{error}</p> : null}<div className="modal-actions"><button type="button" onClick={onClose}>{t('common.cancel')}</button><button className="btn-primary" disabled={busy} type="submit">{t('common.save')}</button></div></form></div>
}

function AssignmentModal({ form, assets, busy, error, onChange, onClose, onSubmit }: {
  form: AssignmentForm
  assets: VehicleAsset[]
  busy: boolean
  error: string
  onChange: (form: AssignmentForm) => void
  onClose: () => void
  onSubmit: (event: FormEvent) => void
}) {
  const { t } = useTranslation()
  return <div className="modal-overlay" onClick={onClose}><form className="modal modal-large modal-scrollable assignment-modal" role="dialog" aria-label={t('assignment.create')} onClick={event => event.stopPropagation()} onSubmit={onSubmit}><h3>{t('assignment.create')}</h3><div className="driver-form-grid">
    <label className="modal-field"><span>{requiredLabel(t('assignment.asset'))}</span><select aria-label={t('assignment.asset')} required value={form.asset_id} onChange={event => onChange({ ...form, asset_id: event.target.value })}><option value="">{t('common.select')}</option>{assets.map(asset => <option key={asset.id} value={asset.id}>{asset.plate_no || asset.name || asset.code}</option>)}</select></label>
    <label className="modal-field"><span>{t('assignment.type')}</span><select value={form.assignment_type} onChange={event => onChange({ ...form, assignment_type: event.target.value as DriverAssignmentType })}><option value="primary">{t('assignment.types.primary')}</option><option value="temporary">{t('assignment.types.temporary')}</option><option value="shift">{t('assignment.types.shift')}</option></select></label>
    <label className="modal-field"><span>{requiredLabel(t('assignment.effective_from'))}</span><input aria-label={t('assignment.effective_from')} required type="datetime-local" value={form.effective_from} onChange={event => onChange({ ...form, effective_from: event.target.value })} /></label>
    <label className="modal-field"><span>{t('assignment.effective_to')}</span><input type="datetime-local" min={form.effective_from} value={form.effective_to} onChange={event => onChange({ ...form, effective_to: event.target.value })} /></label>
  </div>{error ? <p className="context-error">{error}</p> : null}<div className="modal-actions"><button type="button" onClick={onClose}>{t('common.cancel')}</button><button className="btn-primary" disabled={busy || !form.asset_id} type="submit">{t('common.save')}</button></div></form></div>
}
