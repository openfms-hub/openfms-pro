import { useCallback, useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import {
  archiveOrganization,
  createOrganization,
  getOrganizationDetail,
  getOrganizationsPage,
  updateOrganization,
} from '../api/client'
import { NoScopeState } from '../components/ScopeState'
import { useAuth } from '../hooks/useAuth'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type {
  OrganizationCreateInput,
  OrganizationDetail,
  OrganizationInput,
  OrganizationListItem,
  OrganizationType,
} from '../types'
import {
  buildOrganizationTree,
  filterOrganizationTree,
  flattenVisibleOrganizationTree,
  organizationAncestorIds,
} from '../utils/organizationTree'

const organizationTypes: OrganizationType[] = ['company', 'region', 'department', 'project', 'fleet']

type OrganizationFormState =
  | { mode: 'create'; parent: OrganizationListItem; name: string; code: string; type: OrganizationType; status: 'active' }
  | { mode: 'edit'; organization: OrganizationListItem; name: string; code: string; type: OrganizationType; status: 'active' | 'inactive' }

function formatDate(value?: string) {
  return value ? new Date(value).toLocaleString() : '-'
}

export default function Organizations() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const {
    activeScope,
    hasBusinessScope,
    hasTenantScope,
    loading: scopeLoading,
    reloadScope,
  } = useOrganizationScope()
  const [searchParams, setSearchParams] = useSearchParams()
  const selectedID = searchParams.get('organization_id') || ''
  const [organizations, setOrganizations] = useState<OrganizationListItem[]>([])
  const [detail, setDetail] = useState<OrganizationDetail | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const [treeSearch, setTreeSearch] = useState('')
  const [expandedIDs, setExpandedIDs] = useState<Set<string>>(new Set())
  const [form, setForm] = useState<OrganizationFormState | null>(null)
  const [mutationBusy, setMutationBusy] = useState(false)
  const [actionError, setActionError] = useState('')
  const loadSequenceRef = useRef(0)

  const canRead = !!user?.permissions?.includes('organization:read')
  const canWrite = hasTenantScope && !!user?.permissions?.includes('organization:write')
  const selected = organizations.find(organization => organization.id === selectedID) || null

  const selectOrganization = useCallback((organizationID: string) => {
    const next = new URLSearchParams(searchParams)
    if (organizationID) next.set('organization_id', organizationID)
    else next.delete('organization_id')
    setSearchParams(next, { replace: true })
  }, [searchParams, setSearchParams])

  const loadOrganizations = useCallback(async () => {
    const loadSequence = ++loadSequenceRef.current
    if (!canRead || !hasBusinessScope || activeScope.kind === 'none') {
      if (loadSequence === loadSequenceRef.current) {
        setOrganizations([])
        setLoading(false)
      }
      return
    }
    setLoading(true)
    setError(false)
    try {
      const scopeOrganizationID = activeScope.kind === 'organization' ? activeScope.organization_id : undefined
      const firstPage = await getOrganizationsPage({
        page: 1,
        page_size: 100,
        organization_id: scopeOrganizationID,
        sort: 'name:asc',
      })
      const items = [...firstPage.items]
      for (let page = 2; page <= firstPage.pagination.total_pages; page += 1) {
        const nextPage = await getOrganizationsPage({
          page,
          page_size: 100,
          organization_id: scopeOrganizationID,
          sort: 'name:asc',
        })
        items.push(...nextPage.items)
      }
      if (loadSequence === loadSequenceRef.current) {
        setOrganizations(items)
        setExpandedIDs(current => {
          if (current.size) return current
          return new Set(buildOrganizationTree(items).map(root => root.id))
        })
      }
    } catch {
      if (loadSequence === loadSequenceRef.current) {
        setOrganizations([])
        setError(true)
      }
    } finally {
      if (loadSequence === loadSequenceRef.current) setLoading(false)
    }
  }, [activeScope, canRead, hasBusinessScope])

  useEffect(() => {
    if (!scopeLoading) void loadOrganizations()
  }, [scopeLoading, loadOrganizations])

  useEffect(() => {
    if (loading || !organizations.length) return
    if (selectedID && organizations.some(organization => organization.id === selectedID)) {
      setExpandedIDs(current => new Set([...current, ...organizationAncestorIds(organizations, selectedID)]))
      return
    }
    const roots = buildOrganizationTree(organizations)
    if (roots[0]) selectOrganization(roots[0].id)
  }, [loading, organizations, selectedID, selectOrganization])

  useEffect(() => {
    if (!selectedID || !organizations.some(organization => organization.id === selectedID)) {
      setDetail(null)
      return
    }
    let cancelled = false
    setDetail(current => current?.id === selectedID ? current : null)
    getOrganizationDetail(selectedID)
      .then(data => {
        if (!cancelled) setDetail(data)
      })
      .catch(() => {
        if (!cancelled) setDetail(null)
      })
    return () => { cancelled = true }
  }, [organizations, selectedID])

  const tree = useMemo(() => buildOrganizationTree(organizations), [organizations])
  const filteredTree = useMemo(() => filterOrganizationTree(tree, treeSearch), [tree, treeSearch])
  const visibleTree = useMemo(() => {
    const expanded = treeSearch
      ? new Set(organizations.map(organization => organization.id))
      : expandedIDs
    return flattenVisibleOrganizationTree(filteredTree, expanded)
  }, [expandedIDs, filteredTree, organizations, treeSearch])
  const directChildren = useMemo(
    () => selected ? organizations.filter(organization => organization.parent_id === selected.id) : [],
    [organizations, selected],
  )

  const toggleExpanded = (organizationID: string) => {
    setExpandedIDs(current => {
      const next = new Set(current)
      if (next.has(organizationID)) next.delete(organizationID)
      else next.add(organizationID)
      return next
    })
  }

  const refreshAfterMutation = async (organizationID?: string) => {
    try {
      await reloadScope()
    } catch {
      // The global header exposes scope reload failures; the management list can still refresh.
    }
    await loadOrganizations()
    if (organizationID) selectOrganization(organizationID)
  }

  const submitForm = async (event: FormEvent) => {
    event.preventDefault()
    if (!form) return
    setMutationBusy(true)
    setActionError('')
    try {
      if (form.mode === 'create') {
        const input: OrganizationCreateInput = {
          parent_id: form.parent.id,
          name: form.name,
          code: form.code,
          type: form.type,
        }
        const created = await createOrganization(input)
        setForm(null)
        await refreshAfterMutation(created.id)
      } else {
        const input: OrganizationInput = { name: form.name, type: form.type, status: form.status }
        await updateOrganization(form.organization.id, input)
        setForm(null)
        await refreshAfterMutation(form.organization.id)
      }
    } catch (formError) {
      setActionError(organizationErrorMessage(t, formError))
    } finally {
      setMutationBusy(false)
    }
  }

  const changeStatus = async (organization: OrganizationListItem) => {
    const nextStatus: 'active' | 'inactive' = organization.status === 'active' ? 'inactive' : 'active'
    if (nextStatus === 'inactive' && !window.confirm(t('organization.confirm_deactivate'))) return
    setMutationBusy(true)
    setActionError('')
    try {
      await updateOrganization(organization.id, {
        name: organization.name,
        type: organization.type,
        status: nextStatus,
      })
      await refreshAfterMutation(organization.id)
    } catch (statusError) {
      setActionError(organizationErrorMessage(t, statusError))
    } finally {
      setMutationBusy(false)
    }
  }

  const archive = async (organization: OrganizationListItem) => {
    if (!window.confirm(t('organization.confirm_archive'))) return
    setMutationBusy(true)
    setActionError('')
    try {
      await archiveOrganization(organization.id)
      await refreshAfterMutation(organization.id)
    } catch (archiveError) {
      setActionError(organizationErrorMessage(t, archiveError))
    } finally {
      setMutationBusy(false)
    }
  }

  if (scopeLoading || loading) return <div className="page"><p>{t('common.loading')}</p></div>
  if (!canRead) return <div className="page"><p className="context-error">{t('scope.permission_denied')}</p></div>
  if (!hasBusinessScope) return <div className="page"><NoScopeState /></div>
  if (error) return <div className="page"><p className="context-error">{t('organization.load_failed')}</p></div>

  const isRoot = selected?.parent_id == null
  const editable = !!selected && canWrite && !isRoot && selected.status !== 'archived'

  return (
    <div className="page organization-page">
      <header className="resource-page-header">
        <div className="resource-page-title">
          <h2>{t('organization.title')}</h2>
          <div className="resource-page-count">{t('common.total')} {organizations.length}</div>
        </div>
        <div className="resource-page-actions">
          {!canWrite && <span className="organization-readonly">{t('organization.readonly')}</span>}
          <button className="btn-secondary" type="button" onClick={() => void loadOrganizations()}>{t('resource.refresh')}</button>
        </div>
      </header>

      {actionError && !form && <div className="organization-action-error" role="alert">{actionError}</div>}

      <div className="organization-workspace">
        <aside className="organization-tree-panel">
          <label className="organization-tree-search">
            <span>{t('common.search')}</span>
            <input
              aria-label={t('organization.search_tree')}
              value={treeSearch}
              onChange={event => setTreeSearch(event.target.value)}
              placeholder={t('organization.search_tree')}
            />
          </label>
          <div className="organization-tree" role="tree" aria-label={t('organization.tree')}>
            {visibleTree.map(({ organization, level, hasChildren, expanded }) => (
              <div
                className={`organization-tree-row${organization.id === selectedID ? ' selected' : ''}`}
                key={organization.id}
                role="treeitem"
                aria-selected={organization.id === selectedID}
                style={{ paddingLeft: `${0.45 + level * 1.1}rem` }}
              >
                <button
                  type="button"
                  className="organization-tree-toggle"
                  aria-label={expanded ? t('organization.collapse') : t('organization.expand')}
                  disabled={!hasChildren}
                  onClick={() => toggleExpanded(organization.id)}
                >
                  {hasChildren ? (expanded ? '−' : '+') : '·'}
                </button>
                <button type="button" className="organization-tree-select" onClick={() => selectOrganization(organization.id)}>
                  <strong>{organization.name}</strong>
                  <span>{organization.code}</span>
                </button>
                <span className={`organization-tree-status status-${organization.status}`} title={organization.status} />
              </div>
            ))}
            {!visibleTree.length && <p className="resource-state">{t('organization.no_data')}</p>}
          </div>
        </aside>

        <section className="organization-detail-panel">
          {!selected ? (
            <p className="resource-state">{t('organization.select_prompt')}</p>
          ) : (
            <>
              <div className="organization-detail-header">
                <div>
                  <div className="organization-detail-title">
                    <h3>{selected.name}</h3>
                    <span className={`badge badge-${selected.status}`}>{selected.status}</span>
                  </div>
                  <p>{selected.code} · {t(`organization.types.${selected.type}`)}</p>
                </div>
                <div className="table-actions">
                  {canWrite && selected.status === 'active' && (
                    <button className="btn-primary" type="button" onClick={() => setForm({
                      mode: 'create', parent: selected, name: '', code: '', type: 'department', status: 'active',
                    })}>{t('organization.create_child')}</button>
                  )}
                  {editable && (
                    <button className="btn-secondary" type="button" onClick={() => setForm({
                      mode: 'edit', organization: selected, name: selected.name, code: selected.code,
                      type: selected.type, status: selected.status as 'active' | 'inactive',
                    })}>{t('organization.edit')}</button>
                  )}
                  {editable && (
                    <button className="btn-secondary" type="button" disabled={mutationBusy} onClick={() => void changeStatus(selected)}>
                      {selected.status === 'active' ? t('organization.deactivate') : t('organization.activate')}
                    </button>
                  )}
                  {editable && (
                    <button className="btn-danger" type="button" disabled={mutationBusy} onClick={() => void archive(selected)}>
                      {t('organization.archive')}
                    </button>
                  )}
                </div>
              </div>

              <div className="organization-stats">
                <OrganizationMetric label={t('organization.direct_children')} value={detail?.direct_child_count ?? directChildren.filter(child => child.status !== 'archived').length} />
                <OrganizationMetric label={t('organization.descendants')} value={detail?.descendant_count ?? 0} />
                <OrganizationMetric label={t('organization.direct_assets')} value={detail?.direct_asset_count ?? 0} />
                <OrganizationMetric label={t('organization.account_scopes')} value={detail?.account_scope_count ?? 0} />
              </div>

              <div className="detail-grid organization-detail-grid">
                <div><span>{t('organization.parent')}</span><strong>{detail?.parent_name || '-'}</strong></div>
                <div><span>{t('organization.type')}</span><strong>{t(`organization.types.${selected.type}`)}</strong></div>
                <div><span>{t('organization.depth')}</span><strong>{selected.depth}</strong></div>
                <div><span>{t('organization.path')}</span><strong>{selected.path}</strong></div>
                <div><span>{t('organization.created_at')}</span><strong>{formatDate(selected.created_at)}</strong></div>
                <div><span>{t('organization.updated_at')}</span><strong>{formatDate(selected.updated_at)}</strong></div>
              </div>

              <div className="organization-quick-links">
                <Link to={`/vehicles?organization_id=${selected.id}`}>{t('organization.view_assets')}</Link>
                <Link to={`/devices?organization_id=${selected.id}`}>{t('organization.view_devices')}</Link>
                <Link to={`/drivers?organization_id=${selected.id}`}>{t('organization.view_drivers')}</Link>
                <Link to={`/map?organization_id=${selected.id}`}>{t('organization.view_map')}</Link>
                {selected.type === 'fleet' && <Link to={`/fleets?organization_id=${selected.id}`}>{t('organization.view_fleet')}</Link>}
              </div>

              <section className="organization-children-section">
                <h4>{t('organization.children')}</h4>
                {directChildren.length ? (
                  <div className="organization-child-list">
                    {directChildren.map(child => (
                      <button key={child.id} type="button" onClick={() => selectOrganization(child.id)}>
                        <span><strong>{child.name}</strong><small>{child.code}</small></span>
                        <span className={`badge badge-${child.status}`}>{child.status}</span>
                      </button>
                    ))}
                  </div>
                ) : <p className="muted-count">{t('organization.no_children')}</p>}
              </section>
            </>
          )}
        </section>
      </div>

      {form && (
        <div className="modal-overlay" onClick={() => setForm(null)}>
          <form className="modal" role="dialog" aria-modal="true" aria-label={t(form.mode === 'create' ? 'organization.create_child' : 'organization.edit')} onSubmit={submitForm} onClick={event => event.stopPropagation()}>
            <h3>{t(form.mode === 'create' ? 'organization.create_child' : 'organization.edit')}</h3>
            <label className="modal-field">
              <span>{t('organization.parent')}</span>
              <input value={form.mode === 'create' ? form.parent.name : detail?.parent_name || '-'} disabled />
            </label>
            <label className="modal-field">
              <span>{t('organization.name')}</span>
              <input required maxLength={128} value={form.name} onChange={event => setForm({ ...form, name: event.target.value })} />
            </label>
            <label className="modal-field">
              <span>{t('organization.code')}</span>
              <input
                required
                disabled={form.mode === 'edit'}
                pattern="[A-Za-z0-9_-]{2,64}"
                value={form.code}
                onChange={event => setForm({ ...form, code: event.target.value })}
              />
            </label>
            <label className="modal-field">
              <span>{t('organization.type')}</span>
              <select value={form.type} onChange={event => setForm({ ...form, type: event.target.value as OrganizationType })}>
                {organizationTypes.map(type => <option key={type} value={type}>{t(`organization.types.${type}`)}</option>)}
              </select>
            </label>
            {form.mode === 'edit' && (
              <label className="modal-field">
                <span>{t('organization.status')}</span>
                <select value={form.status} onChange={event => setForm({ ...form, status: event.target.value as 'active' | 'inactive' })}>
                  <option value="active">active</option>
                  <option value="inactive">inactive</option>
                </select>
              </label>
            )}
            {actionError && <p className="context-error" role="alert">{actionError}</p>}
            <div className="modal-actions">
              <button type="button" onClick={() => setForm(null)}>{t('common.cancel')}</button>
              <button className="btn-primary" type="submit" disabled={mutationBusy}>{t('common.save')}</button>
            </div>
          </form>
        </div>
      )}
    </div>
  )
}

function OrganizationMetric({ label, value }: { label: string; value: number }) {
  return <div><strong>{value}</strong><span>{label}</span></div>
}

function organizationErrorMessage(t: (key: string) => string, error: unknown) {
  const code = (error as { response?: { data?: { error?: { code?: string } } } })?.response?.data?.error?.code
  if (!code) return t('organization.errors.unknown')
  return t(`organization.errors.${code.replace('organization.', '')}`)
}
