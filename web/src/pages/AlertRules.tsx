import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { createAlertRule, getAlertRules, updateAlertRule } from '../api/client'
import { PermissionDeniedState } from '../components/ScopeState'
import { useOrganizationScope } from '../hooks/useOrganizationScope'
import type { AlertRule, AlertRuleInput } from '../types'

type RuleDraft = {
  id?: string
  name: string
  type: string
  severity: string
  enabled: boolean
  conditionText: string
}

function prettyJSON(value: unknown) {
  return JSON.stringify(value ?? {}, null, 2)
}

function draftFromRule(rule?: AlertRule): RuleDraft {
  return {
    id: rule?.id,
    name: rule?.name || '',
    type: rule?.type || '',
    severity: rule?.severity || 'warning',
    enabled: rule?.enabled ?? false,
    conditionText: prettyJSON(rule?.condition || {}),
  }
}

function inputFromDraft(draft: RuleDraft): AlertRuleInput {
  return {
    name: draft.name,
    type: draft.type,
    severity: draft.severity,
    enabled: draft.enabled,
    condition: JSON.parse(draft.conditionText || '{}'),
  }
}

export default function AlertRules() {
  const { t } = useTranslation()
  const { loading: scopeLoading, hasTenantScope } = useOrganizationScope()
  const [rules, setRules] = useState<AlertRule[]>([])
  const [loading, setLoading] = useState(true)
  const [draft, setDraft] = useState<RuleDraft | null>(null)
  const [error, setError] = useState('')

  const load = () => {
    if (!hasTenantScope) {
      setRules([])
      setLoading(false)
      return
    }
    setLoading(true)
    getAlertRules()
      .then(res => setRules(Array.isArray(res) ? res : []))
      .catch(() => setRules([]))
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    if (!scopeLoading) load()
  }, [scopeLoading, hasTenantScope])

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
    })
    updateRow(updated)
  }

  const handleSave = async () => {
    if (!draft) return
    setError('')
    let input: AlertRuleInput
    try {
      input = inputFromDraft(draft)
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

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('alert_rule.title')}</h2>
        {hasTenantScope && <button className="btn-primary" onClick={() => { setDraft(draftFromRule()); setError('') }}>{t('alert_rule.create')}</button>}
      </div>

      {draft && (
        <div className="modal-overlay" onClick={() => setDraft(null)}>
          <div className="modal" onClick={event => event.stopPropagation()}>
            <h3>{draft.id ? t('alert_rule.edit') : t('alert_rule.create')}</h3>
            <input
              placeholder={t('alert_rule.name')}
              value={draft.name}
              onChange={event => setDraft(prev => prev ? { ...prev, name: event.target.value } : prev)}
            />
            <input
              placeholder={t('alert_rule.type')}
              value={draft.type}
              onChange={event => setDraft(prev => prev ? { ...prev, type: event.target.value } : prev)}
            />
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
            <label className="modal-field">
              <span>{t('alert_rule.condition')}</span>
              <textarea
                aria-label={t('alert_rule.condition')}
                value={draft.conditionText}
                onChange={event => setDraft(prev => prev ? { ...prev, conditionText: event.target.value } : prev)}
              />
            </label>
            {error && <p className="error-banner">{error}</p>}
            <div className="modal-actions">
              <button onClick={() => setDraft(null)}>{t('common.cancel')}</button>
              <button className="btn-primary" onClick={handleSave}>{t('common.save')}</button>
            </div>
          </div>
        </div>
      )}

      {scopeLoading || loading ? <p>{t('common.loading')}</p> : !hasTenantScope ? <PermissionDeniedState /> : (
        <table className="data-table">
          <thead>
            <tr>
              <th>{t('alert_rule.enabled')}</th>
              <th>{t('alert_rule.name')}</th>
              <th>{t('alert_rule.type')}</th>
              <th>{t('alert_rule.severity')}</th>
              <th>{t('alert_rule.condition')}</th>
              <th>{t('common.action')}</th>
            </tr>
          </thead>
          <tbody>
            {rules.length === 0 ? (
              <tr><td colSpan={6} className="empty">{t('alert_rule.no_data')}</td></tr>
            ) : rules.map(rule => (
              <tr key={rule.id}>
                <td>
                  <input
                    type="checkbox"
                    aria-label={t('alert_rule.enabled')}
                    checked={rule.enabled}
                    onChange={() => handleToggle(rule)}
                  />
                </td>
                <td><strong>{rule.name}</strong></td>
                <td>{rule.type}</td>
                <td><span className={`badge badge-${rule.severity}`}>{rule.severity}</span></td>
                <td><code className="json-inline">{prettyJSON(rule.condition)}</code></td>
                <td>
                  <button className="btn-secondary" onClick={() => { setDraft(draftFromRule(rule)); setError('') }}>{t('alert_rule.edit')}</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
