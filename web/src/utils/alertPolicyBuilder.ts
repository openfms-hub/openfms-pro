import type { AlertRule, AlertRuleInput } from '../types'

export type AlertPolicyNotifications = {
  web_sound: boolean
  email: boolean
  sms: boolean
}

export type AlertPolicyDraft = {
  id?: string
  name: string
  type: string
  severity: string
  enabled: boolean
  threshold?: number
  durationSeconds?: number
  offlineSeconds?: number
  geofenceId?: string
  dedupWindowSeconds: number
  notifications: AlertPolicyNotifications
  advancedConditionText: string
  useAdvancedCondition: boolean
}

export type AlertPolicyDraftErrors = Partial<Record<keyof AlertPolicyDraft | 'geofenceId', string>>

const defaultNotifications: AlertPolicyNotifications = {
  web_sound: true,
  email: false,
  sms: false,
}

export function draftFromAlertRule(rule?: AlertRule): AlertPolicyDraft {
  const notifications = (rule?.metadata?.notifications || {}) as Partial<AlertPolicyNotifications>
  const condition = rule?.condition || {}
  return {
    id: rule?.id,
    name: rule?.name || '',
    type: rule?.type || 'overspeed',
    severity: rule?.severity || 'warning',
    enabled: rule?.enabled ?? true,
    threshold: numberFrom(condition.threshold ?? condition.speed_kph_gt, 80),
    durationSeconds: numberFrom(condition.duration_seconds ?? condition.duration_seconds_gt, 30),
    offlineSeconds: numberFrom(condition.offline_seconds ?? condition.offline_seconds_gt, 300),
    geofenceId: String(condition.geofence_id || ''),
    dedupWindowSeconds: numberFrom(rule?.dedup_window_seconds, 300),
    notifications: { ...defaultNotifications, ...notifications },
    advancedConditionText: prettyJSON(condition),
    useAdvancedCondition: false,
  }
}

export function validateAlertPolicyDraft(draft: AlertPolicyDraft): AlertPolicyDraftErrors {
  const errors: AlertPolicyDraftErrors = {}
  if (!draft.name.trim()) errors.name = 'required'
  if (!draft.type.trim()) errors.type = 'required'
  if (draft.useAdvancedCondition) {
    try {
      JSON.parse(draft.advancedConditionText || '{}')
    } catch {
      errors.advancedConditionText = 'invalid_json'
    }
    return errors
  }
  if (draft.type === 'overspeed' && !positiveNumber(draft.threshold)) {
    errors.threshold = 'required'
  }
  if ((draft.type === 'geofence_enter' || draft.type === 'geofence_exit') && !draft.geofenceId?.trim()) {
    errors.geofenceId = 'required'
  }
  if (draft.type === 'offline' && !positiveNumber(draft.offlineSeconds)) {
    errors.offlineSeconds = 'required'
  }
  return errors
}

export function buildAlertRuleInput(draft: AlertPolicyDraft): AlertRuleInput {
  return {
    name: draft.name.trim(),
    type: draft.type,
    severity: draft.severity,
    enabled: draft.enabled,
    condition: buildCondition(draft),
    dedup_window_seconds: Math.max(0, Number(draft.dedupWindowSeconds || 0)),
    metadata: {
      notifications: draft.notifications,
    },
  }
}

function buildCondition(draft: AlertPolicyDraft) {
  if (draft.useAdvancedCondition) {
    return JSON.parse(draft.advancedConditionText || '{}')
  }
  if (draft.type === 'overspeed') {
    return {
      metric: 'speed',
      operator: '>',
      threshold: Number(draft.threshold || 0),
      duration_seconds: Math.max(0, Number(draft.durationSeconds || 0)),
    }
  }
  if (draft.type === 'geofence_enter' || draft.type === 'geofence_exit') {
    return {
      geofence_id: draft.geofenceId,
      transition: draft.type === 'geofence_enter' ? 'enter' : 'exit',
    }
  }
  if (draft.type === 'offline') {
    return {
      metric: 'online_status',
      operator: '=',
      value: 'offline',
      duration_seconds: Math.max(0, Number(draft.offlineSeconds || 0)),
    }
  }
  return {}
}

function numberFrom(value: unknown, fallback: number) {
  const num = Number(value)
  return Number.isFinite(num) ? num : fallback
}

function positiveNumber(value: unknown) {
  return Number(value) > 0
}

function prettyJSON(value: unknown) {
  return JSON.stringify(value ?? {}, null, 2)
}
