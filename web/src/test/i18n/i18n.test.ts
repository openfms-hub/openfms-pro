import { describe, it, expect } from 'vitest'

describe('i18n configuration', () => {
  it('exports default i18n instance', async () => {
    const i18n = (await import('../../i18n')).default
    expect(i18n).toBeDefined()
    expect(i18n.isInitialized).toBe(true)
  })

  it('has English translations', async () => {
    const i18n = (await import('../../i18n')).default
    expect(i18n.getResource('en', 'translation', 'app.title')).toBe('OpenFMS')
    expect(i18n.getResource('en', 'translation', 'app.subtitle')).toBe('Commercial Fleet Platform {{version}}')
    expect(i18n.getResource('en', 'translation', 'nav.map')).toBe('Map')
    expect(i18n.getResource('en', 'translation', 'nav.devices')).toBe('Devices')
    expect(i18n.getResource('en', 'translation', 'nav.reports')).toBe('Reports')
  })

  it('has Chinese translations', async () => {
    const i18n = (await import('../../i18n')).default
    expect(i18n.getResource('zh', 'translation', 'app.title')).toBe('OpenFMS')
    expect(i18n.getResource('zh', 'translation', 'app.subtitle')).toBe('开源商用车队管理系统 {{version}}')
    expect(i18n.getResource('zh', 'translation', 'nav.map')).toBe('地图')
    expect(i18n.getResource('zh', 'translation', 'nav.devices')).toBe('设备')
    expect(i18n.getResource('zh', 'translation', 'nav.reports')).toBe('运营报表')
  })

  it('has fallback language set to en', async () => {
    const i18n = (await import('../../i18n')).default
    expect(i18n.options.fallbackLng).toEqual(['en'])
  })

  it('has alert type translations for both languages', async () => {
    const i18n = (await import('../../i18n')).default
    expect(i18n.getResource('en', 'translation', 'alert.types.overspeed')).toBe('Overspeed')
    expect(i18n.getResource('zh', 'translation', 'alert.types.overspeed')).toBe('超速')
    expect(i18n.getResource('en', 'translation', 'alert.types.power_off')).toBe('Power Off')
    expect(i18n.getResource('zh', 'translation', 'alert.types.vibration')).toBe('震动/异动')
    expect(i18n.getResource('en', 'translation', 'alert.types.geofence_enter')).toBe('Geofence Enter')
    expect(i18n.getResource('zh', 'translation', 'alert.types.geofence_exit')).toBe('驶出围栏')
    expect(i18n.getResource('en', 'translation', 'alert.timeline_latest_first')).toBe('Latest First')
    expect(i18n.getResource('zh', 'translation', 'alert.timeline_earliest_first')).toBe('最早优先')
  })

  it('has auth translations for both languages', async () => {
    const i18n = (await import('../../i18n')).default
    expect(i18n.getResource('en', 'translation', 'auth.login')).toBe('Login')
    expect(i18n.getResource('zh', 'translation', 'auth.login')).toBe('登录')
    expect(i18n.getResource('en', 'translation', 'auth.logout')).toBe('Logout')
    expect(i18n.getResource('zh', 'translation', 'auth.logout')).toBe('退出')
  })

  it('has common action translations for table headers', async () => {
    const i18n = (await import('../../i18n')).default
    expect(i18n.getResource('en', 'translation', 'common.action')).toBe('Action')
    expect(i18n.getResource('zh', 'translation', 'common.action')).toBe('操作')
  })

  it('keeps runtime version out of translation resources', async () => {
    const i18n = (await import('../../i18n')).default
    const subtitle = i18n.getResource('zh', 'translation', 'app.subtitle')
    expect(subtitle).not.toMatch(/v\d+\.\d+/)
  })

  it('honors a stored English or Chinese language before browser locale', async () => {
    const { resolveInitialLanguage } = await import('../../i18n')
    expect(resolveInitialLanguage('en', 'zh-CN')).toBe('en')
    expect(resolveInitialLanguage('zh', 'en-US')).toBe('zh')
    expect(resolveInitialLanguage(null, 'zh-CN')).toBe('zh')
    expect(resolveInitialLanguage(null, 'en-US')).toBe('en')
  })
})
