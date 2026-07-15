import { expect, test } from '@playwright/test'
import { apiGet, loginAs, projectVersion } from './helpers'

test.describe('Dashboard Workspace Flow', () => {
  test('admin lands on dashboard and can open map', async ({ page }) => {
    await loginAs(page, 'admin')

    await expect(page).toHaveURL('/')
    await expect(page.locator('.dashboard-page')).toBeVisible()
    await expect(page.getByText(projectVersion)).toBeVisible()
    await expect(page.getByText(/运营总览工作台|Operations Dashboard/)).toBeVisible()
    const dashboardCards = page.locator('.dashboard-grid')
    await expect(dashboardCards.getByRole('link', { name: /^(资产|Assets)\b/ })).toBeVisible()
    await expect(dashboardCards.getByRole('link', { name: /^(设备|Devices)\b/ })).toBeVisible()
    await expect(dashboardCards.getByRole('link', { name: /^(告警|Alerts)\b/ })).toBeVisible()
    await expect(dashboardCards.getByRole('link', { name: /^(未知设备|Unknown Devices)\b/ })).toBeVisible()

    await page.click('a[href="/map"]')
    await expect(page).toHaveURL('/map')
    await expect(page.locator('.map-page')).toBeVisible()
    await expect(page.locator('.map-container')).toBeVisible()
  })

  test('dashboard API returns visible sections for admin', async ({ page }) => {
    await loginAs(page, 'admin')

    const response = await apiGet(page, '/api/dashboard/overview')
    expect(response.status()).toBe(200)
    const body = await response.json()
    expect(body.data.sections.assets.visible).toBe(true)
    expect(body.data.sections.devices.visible).toBe(true)
    expect(body.data.sections.alerts.visible).toBe(true)
    expect(body.data.sections.unknown_devices.visible).toBe(true)
  })

  test('organization scoped user does not see unknown-device section', async ({ page }) => {
    await loginAs(page, 'east_ops')

    await expect(page.locator('.dashboard-page')).toBeVisible()
    await expect(page.locator('.dashboard-grid').getByRole('link', { name: /^(未知设备|Unknown Devices)\b/ })).toHaveCount(0)

    const response = await apiGet(page, '/api/dashboard/overview')
    expect(response.status()).toBe(200)
    const body = await response.json()
    expect(body.data.sections.unknown_devices.visible).toBe(false)
  })

  test('no-scope user sees no business scope state', async ({ page }) => {
    await loginAs(page, 'noscope')

    await expect(page.locator('main').getByText(/当前账号暂无可见业务范围|No visible business scope/)).toBeVisible()

    const response = await apiGet(page, '/api/dashboard/overview')
    expect(response.status()).toBe(403)
  })
})
