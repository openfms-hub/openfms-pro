import { describe, expect, it } from 'vitest'
import {
  buildAlertRuleInput,
  validateAlertPolicyDraft,
} from '../../utils/alertPolicyBuilder'

describe('alertPolicyBuilder', () => {
  it('builds overspeed condition and notification metadata', () => {
    const input = buildAlertRuleInput({
      name: 'Overspeed',
      type: 'overspeed',
      severity: 'warning',
      enabled: true,
      threshold: 80,
      durationSeconds: 30,
      dedupWindowSeconds: 300,
      notifications: { web_sound: true, email: true, sms: false },
      advancedConditionText: '',
      useAdvancedCondition: false,
    })

    expect(input.condition).toEqual({ metric: 'speed', operator: '>', threshold: 80, duration_seconds: 30 })
    expect(input.dedup_window_seconds).toBe(300)
    expect(input.metadata).toEqual({ notifications: { web_sound: true, email: true, sms: false } })
  })

  it('validates missing geofence id', () => {
    const errors = validateAlertPolicyDraft({
      name: 'Geofence',
      type: 'geofence_enter',
      severity: 'warning',
      enabled: true,
      geofenceId: '',
      dedupWindowSeconds: 0,
      notifications: { web_sound: false, email: false, sms: false },
      advancedConditionText: '',
      useAdvancedCondition: false,
    })

    expect(errors.geofenceId).toBeTruthy()
  })
})
