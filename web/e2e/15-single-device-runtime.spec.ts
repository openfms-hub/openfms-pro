import { expect, test } from '@playwright/test'
import { apiGet, listItems, loginAs } from './helpers'

function preferA1002(assets: any[]) {
  return assets.find(asset => {
    const identity = [
      asset.code,
      asset.name,
      asset.plate_no,
      asset.plate,
      asset.profile?.plate_no,
      asset.profile?.code,
    ].filter(Boolean).join(' ')
    return /A1002/i.test(identity)
  }) ?? assets[0]
}

function expectRuntimeSummary(runtime: any) {
  expect(runtime).toBeTruthy()
  expect(['fresh', 'stale', 'missing']).toContain(runtime.freshness_status)
  expect(runtime.freshness_reason).toBeTruthy()
}

test.describe('Single-device asset runtime closure', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin')
  })

  test('operator can inspect asset runtime, bound device runtime, map, and track views', async ({ page }) => {
    const assetsResponse = await apiGet(page, '/api/assets?page_size=100')
    expect(assetsResponse.ok()).toBeTruthy()
    const assetsBody = await assetsResponse.json()
    const assets = listItems(assetsBody.data)
    expect(assets.length).toBeGreaterThan(0)

    const asset = preferA1002(assets)
    const detailResponse = await apiGet(page, `/api/assets/${asset.id}`)
    expect(detailResponse.ok()).toBeTruthy()
    const detailBody = await detailResponse.json()
    const detail = detailBody.data

    expect(detail.asset.id).toBe(asset.id)
    expectRuntimeSummary(detail.current_state?.runtime)
    expect(Array.isArray(detail.bound_devices)).toBeTruthy()
    expect(detail.bound_devices.length).toBeGreaterThan(0)
    expect(Array.isArray(detail.open_alerts)).toBeTruthy()

    const firstDevice = detail.bound_devices[0].device
    const firstDeviceRuntime = detail.bound_devices[0].runtime ?? firstDevice.runtime
    expect(firstDevice.id).toBeTruthy()
    expectRuntimeSummary(firstDeviceRuntime)

    await page.goto(`/assets/${asset.id}`)
    await expect(page.locator('.detail-page')).toBeVisible()
    await expect(page.getByRole('heading', { name: /Current State|实时状态/i })).toBeVisible()
    await expect(page.getByText(/Freshness|新鲜度/i).first()).toBeVisible()
    await expect(page.getByRole('heading', { name: /Bound Devices|绑定设备/i })).toBeVisible()

    await page.locator(`a[href="/devices/${firstDevice.id}"]`).first().click()
    await expect(page).toHaveURL(new RegExp(`/devices/${firstDevice.id}$`))
    await expect(page.locator('.detail-page')).toBeVisible()
    await expect(page.getByRole('heading', { name: /Latest Telemetry|最新遥测/i })).toBeVisible()
    await expect(page.getByRole('heading', { name: /Runtime|运行状态/i })).toBeVisible()

    const deviceResponse = await apiGet(page, `/api/devices/${firstDevice.id}`)
    expect(deviceResponse.ok()).toBeTruthy()
    const deviceBody = await deviceResponse.json()
    expectRuntimeSummary(deviceBody.data.runtime)
    expect(deviceBody.data.latest_telemetry).toBeTruthy()

    await page.goto(`/map?asset_id=${asset.id}`)
    await expect(page.locator('.map-page')).toBeVisible()
    await expect(page.locator('.map-container')).toBeVisible()
    const marker = page.locator('.asset-marker').first()
    await expect(marker).toBeVisible({ timeout: 15_000 })
    await marker.click()
    const popup = page.locator('.maplibregl-popup')
    await expect(popup.getByText(/Asset Info|资产信息/i)).toBeVisible()
    await expect(popup.locator(`a[href="/assets/${asset.id}"]`)).toBeVisible()
    await expect(popup.locator(`a[href="/tracks?asset_id=${asset.id}"]`)).toBeVisible()

    await page.goto(`/tracks?asset_id=${asset.id}`)
    await expect(page.getByRole('heading', { name: /Track History|历史轨迹/i })).toBeVisible()
    await expect(page.getByTestId('track-map')).toBeVisible()
    await expect(page.locator('select[aria-label="Asset"], select[aria-label="资产"]')).toHaveValue(asset.id)
  })

  test('operator can inspect alert runtime context when alerts exist', async ({ page }) => {
    const alertsResponse = await apiGet(page, '/api/alerts?page_size=100')
    expect(alertsResponse.ok()).toBeTruthy()
    const alertsBody = await alertsResponse.json()
    const alerts = listItems(alertsBody.data)
    test.skip(alerts.length === 0, 'No demo alerts are available in this environment')

    const alert = alerts[0]
    const detailResponse = await apiGet(page, `/api/alerts/${alert.id}`)
    expect(detailResponse.ok()).toBeTruthy()
    const detailBody = await detailResponse.json()
    const detail = detailBody.data
    expect(detail.asset_runtime || detail.device_runtime).toBeTruthy()
    if (detail.asset_runtime) expectRuntimeSummary(detail.asset_runtime)
    if (detail.device_runtime) expectRuntimeSummary(detail.device_runtime)

    await page.goto(`/alerts?alert_id=${alert.id}`)
    await expect(page.getByRole('heading', { name: /Alert Detail|告警详情/i })).toBeVisible()
    await expect(page.getByRole('heading', { name: /^(Context|上下文)$/i })).toBeVisible()
    await expect(page.getByText(/Source Device|来源设备/i).first()).toBeVisible()
  })
})
