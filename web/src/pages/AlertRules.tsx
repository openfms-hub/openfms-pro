import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { createAlertRule, getAlertRulesPage, updateAlertRule } from '../api/client'
import {
  ResourceEmptyState,
  ResourcePagination,
  ResourceTable,
  ResourceWorkspace,
  type ResourceColumn,
} from '../components/resource'
import { PermissionDeniedState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import {
  buildAlertRuleInput,
  draftFromAlertRule,
  validateAlertPolicyDraft,
  type AlertPolicyDraft,
} from '../utils/alertPolicyBuilder'
import type { AlertRule, AlertRuleInput, Pagination } from '../types'

const pageSize = 20

const emptyPagination: Pagination = {
  page: 1,
  page_size: pageSize,
  total: 0,
  total_pages: 0,
}

function prettyJSON(value: unknown) {
  return JSON.stringify(value ?? {}, null, 2)
}

export default function AlertRules() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasTenantScope } = useOrganizationScope()
  const [rules, setRules] = useState<AlertRule[]>([])
  const [pagination, setPagination] = useState<Pagination>(emptyPagination)
  const [loading, setLoading] = useState(true)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [type, setType] = useState('')
  const [severity, setSeverity] = useState('')
  const [enabled, setEnabled] = useState('')
  const [draft, setDraft] = useState<AlertPolicyDraft | null>(null)
  const [error, setError] = useState('')

  const load = () => {
    if (!hasTenantScope) {
      setRules([])
      setPagination(emptyPagination)
      setLoading(false)
      return
    }
    setLoading(true)
    getAlertRulesPage({
      page,
      page_size: pageSize,
      keyword: keyword || undefined,
      type: type || undefined,
      severity: severity || undefined,
      enabled: enabled || undefined,
      sort: 'created_at:desc',
    })
      .then(res => {
        setRules(res.items)
        setPagination(res.pagination)
      })
      .catch(() => {
        setRules([])
        setPagination(emptyPagination)
      })
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, hasTenantScope, page, keyword, type, severity, enabled])

  const updateRow = (updated: AlertRule) => {
    setRules(prev => {
      const exists = prev.some(rule => rule.id === updated.id)
      return exists ? prev.map(rule => rule.id === updated.id ? updated : rule) : [updated, ...prev]
    })
  }

  const handleToggle = async (rule: AlertRule) => {
    const updated = await updateAlertRule(rule.id, {
      name: rule.name,
      type: rule.type,
      severity: rule.severity,
      enabled: !rule.enabled,
      condition: rule.condition || {},
      dedup_window_seconds: rule.dedup_window_seconds,
      metadata: rule.metadata,
    })
    updateRow(updated)
  }

  const handleSave = async () => {
    if (!draft) return
    setError('')
    let input: AlertRuleInput
    try {
      const errors = validateAlertPolicyDraft(draft)
      if (Object.keys(errors).length > 0) {
        setError(t(errors.advancedConditionText === 'invalid_json' ? 'alert_rule.invalid_json' : 'common.error'))
        return
      }
      input = buildAlertRuleInput(draft)
    } catch {
      setError(t('alert_rule.invalid_json'))
      return
    }
    if (draft.id) {
      updateRow(await updateAlertRule(draft.id, input))
    } else {
      updateRow(await createAlertRule(input))
    }
    setDraft(null)
  }

  const resetFilters = () => {
    setKeyword('')
    setType('')
    setSeverity('')
    setEnabled('')
    setPage(1)
  }

  const columns = useMemo<ResourceColumn<AlertRule>[]>(() => [
    {
      key: 'enabled',
      header: t('alert_rule.enabled'),
      render: rule => (
        <input
          type="checkbox"
          aria-label={t('alert_rule.enabled')}
          checked={rule.enabled}
          onChange={() => handleToggle(rule)}
        />
      ),
    },
    { key: 'name', header: t('alert_rule.name'), render: rule => <strong>{rule.name}</strong> },
    { key: 'type', header: t('alert_rule.type'), render: rule => rule.type },
    {
      key: 'severity',
      header: t('alert_rule.severity'),
      render: rule => <span className={`badge badge-${rule.severity}`}>{rule.severity}</span>,
    },
    { key: 'condition', header: t('alert_rule.condition'), render: rule => <code className="json-inline">{prettyJSON(rule.condition)}</code> },
    {
      key: 'actions',
      header: t('common.action'),
      render: rule => (
        <button className="btn-secondary" onClick={() => { setDraft(draftFromAlertRule(rule)); setError('') }}>{t('alert_rule.edit')}</button>
      ),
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
          placeholder={t('alert_rule.name')}
        />
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label="alert_rule.type_filter" value={type} onChange={event => { setType(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="overspeed">{t('alert.types.overspeed')}</option>
          <option value="geofence_enter">{t('alert.types.geofence_enter')}</option>
          <option value="geofence_exit">{t('alert.types.geofence_exit')}</option>
          <option value="offline">{t('alert.types.offline')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label="alert_rule.severity_filter" value={severity} onChange={event => { setSeverity(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="info">{t('alert.severities.info')}</option>
          <option value="warning">{t('alert.severities.warning')}</option>
          <option value="critical">{t('alert.severities.critical')}</option>
        </select>
      </label>
      <label className="field-inline">
        <span>{t('common.filter')}</span>
        <select aria-label="alert_rule.enabled_filter" value={enabled} onChange={event => { setEnabled(event.target.value); setPage(1) }}>
          <option value="">{t('common.filter')}</option>
          <option value="true">{t('alert_rule.enabled')}</option>
          <option value="false">disabled</option>
        </select>
      </label>
      <button className="btn-secondary" type="button" onClick={resetFilters}>{t('resource.reset_filters')}</button>
      <button className="btn-secondary" type="button" onClick={load}>{t('resource.refresh')}</button>
    </>
  )

  return (
    <div className="page">
      {draft && (
        <div className="modal-overlay" onClick={() => setDraft(null)}>
          <div className="modal" onClick={event => event.stopPropagation()}>
            <h3>{draft.id ? t('alert_rule.edit') : t('alert_rule.create')}</h3>
            <div className="modal-section">
              <h4>{t('alert_rule.basic_info')}</h4>
              <label className="modal-field">
                <span>{t('alert_rule.name')}</span>
                <input
                  aria-label={t('alert_rule.name')}
                  value={draft.name}
                  onChange={event => setDraft(prev => prev ? { ...prev, name: event.target.value } : prev)}
                />
              </label>
              <label className="modal-field">
                <span>{t('alert_rule.type')}</span>
                <select
                  aria-label={t('alert_rule.type')}
                  value={draft.type}
                  onChange={event => setDraft(prev => prev ? { ...prev, type: event.target.value } : prev)}
                >
                  <option value="overspeed">{t('alert.types.overspeed')}</option>
                  <option value="geofence_enter">{t('alert.types.geofence_enter')}</option>
                  <option value="geofence_exit">{t('alert.types.geofence_exit')}</option>
                  <option value="offline">{t('alert.types.offline')}</option>
                </select>
              </label>
            </div>
            <label className="modal-field">
              <span>{t('alert_rule.severity')}</span>
              <select
                aria-label={t('alert_rule.severity')}
                value={draft.severity}
                onChange={event => setDraft(prev => prev ? { ...prev, severity: event.target.value } : prev)}
              >
                <option value="info">{t('alert.severities.info')}</option>
                <option value="warning">{t('alert.severities.warning')}</option>
                <option value="critical">{t('alert.severities.critical')}</option>
              </select>
            </label>
            <label className="modal-checkbox">
              <input
                type="checkbox"
                checked={draft.enabled}
                onChange={event => setDraft(prev => prev ? { ...prev, enabled: event.target.checked } : prev)}
              />
              <span>{t('alert_rule.enabled')}</span>
            </label>
            <div className="modal-section">
              <h4>{t('alert_rule.trigger_condition')}</h4>
              {draft.type === 'overspeed' && (
                <>
                  <label className="modal-field">
                    <span>{t('alert_rule.threshold')}</span>
                    <input
                      aria-label={t('alert_rule.threshold')}
                      type="number"
                      value={draft.threshold ?? 0}
                      onChange={event => setDraft(prev => prev ? { ...prev, threshold: Number(event.target.value) } : prev)}
                    />
                  </label>
                  <label className="modal-field">
                    <span>{t('alert_rule.duration_seconds')}</span>
                    <input
                      aria-label={t('alert_rule.duration_seconds')}
                      type="number"
                      value={draft.durationSeconds ?? 0}
                      onChange={event => setDraft(prev => prev ? { ...prev, durationSeconds: Number(event.target.value) } : prev)}
                    />
                  </label>
                </>
              )}
              {(draft.type === 'geofence_enter' || draft.type === 'geofence_exit') && (
                <label className="modal-field">
                  <span>{t('alert_rule.geofence_id')}</span>
                  <input
                    aria-label={t('alert_rule.geofence_id')}
                    value={draft.geofenceId || ''}
                    onChange={event => setDraft(prev => prev ? { ...prev, geofenceId: event.target.value } : prev)}
                  />
                </label>
              )}
              {draft.type === 'offline' && (
                <label className="modal-field">
                  <span>{t('alert_rule.offline_seconds')}</span>
                  <input
                    aria-label={t('alert_rule.offline_seconds')}
                    type="number"
                    value={draft.offlineSeconds ?? 0}
                    onChange={event => setDraft(prev => prev ? { ...prev, offlineSeconds: Number(event.target.value) } : prev)}
                  />
                </label>
              )}
              <label className="modal-checkbox">
                <input
                  type="checkbox"
                  checked={draft.useAdvancedCondition}
                  onChange={event => setDraft(prev => prev ? { ...prev, useAdvancedCondition: event.target.checked } : prev)}
                />
                <span>{t('alert_rule.advanced_json')}</span>
              </label>
              {draft.useAdvancedCondition && (
                <label className="modal-field">
                  <span>{t('alert_rule.condition')}</span>
                  <textarea
                    aria-label={t('alert_rule.condition')}
                    value={draft.advancedConditionText}
                    onChange={event => setDraft(prev => prev ? { ...prev, advancedConditionText: event.target.value } : prev)}
                  />
                </label>
              )}
            </div>
            <div className="modal-section">
              <h4>{t('alert_rule.notifications')}</h4>
              <label className="modal-checkbox">
                <input
                  aria-label={t('alert_rule.web_sound')}
                  type="checkbox"
                  checked={draft.notifications.web_sound}
                  onChange={event => setDraft(prev => prev ? { ...prev, notifications: { ...prev.notifications, web_sound: event.target.checked } } : prev)}
                />
                <span>{t('alert_rule.web_sound')}</span>
              </label>
              <label className="modal-checkbox">
                <input
                  aria-label={t('alert_rule.email')}
                  type="checkbox"
                  checked={draft.notifications.email}
                  onChange={event => setDraft(prev => prev ? { ...prev, notifications: { ...prev.notifications, email: event.target.checked } } : prev)}
                />
                <span>{t('alert_rule.email')}</span>
              </label>
              <label className="modal-checkbox">
                <input
                  aria-label={t('alert_rule.sms')}
                  type="checkbox"
                  checked={draft.notifications.sms}
                  onChange={event => setDraft(prev => prev ? { ...prev, notifications: { ...prev.notifications, sms: event.target.checked } } : prev)}
                />
                <span>{t('alert_rule.sms')}</span>
              </label>
            </div>
            <div className="modal-section">
              <h4>{t('alert_rule.deduplication')}</h4>
              <label className="modal-field">
                <span>{t('alert_rule.dedup_window')}</span>
                <input
                  aria-label={t('alert_rule.dedup_window')}
                  type="number"
                  value={draft.dedupWindowSeconds}
                  onChange={event => setDraft(prev => prev ? { ...prev, dedupWindowSeconds: Number(event.target.value) } : prev)}
                />
              </label>
            </div>
            {error && <p className="error-banner">{error}</p>}
            <div className="modal-actions">
              <button onClick={() => setDraft(null)}>{t('common.cancel')}</button>
              <button className="btn-primary" onClick={handleSave}>{t('common.save')}</button>
            </div>
          </div>
        </div>
      )}

      {scopeLoading || loading ? (
        <>
          <div className="page-header">
            <h2>{t('alert_rule.title')}</h2>
          </div>
          <p>{t('common.loading')}</p>
        </>
      ) : !hasTenantScope ? <PermissionDeniedState /> : (
        <ResourceWorkspace
          title={t('alert_rule.title')}
          countLabel={`${t('common.total')} ${pagination.total}`}
          actions={<button className="btn-primary" onClick={() => { setDraft(draftFromAlertRule()); setError('') }}>{t('alert_rule.create')}</button>}
          filters={filters}
          table={
            <ResourceTable
              rows={rules}
              rowKey={rule => rule.id}
              columns={columns}
              empty={<ResourceEmptyState label={t('alert_rule.no_data')} />}
            />
          }
          pagination={<ResourcePagination pagination={pagination} onPageChange={setPage} />}
        />
      )}
    </div>
  )
}
