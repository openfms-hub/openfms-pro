import { expect, test, type Page } from '@playwright/test'
import { apiGet, loginAs, projectVersion } from './helpers'

type SearchType = 'asset' | 'device' | 'driver' | 'alert'

async function firstSearchHref(page: Page, query: string, type: SearchType) {
  const response = await apiGet(page, `/api/search?q=${encodeURIComponent(query)}&types=${type}`)
  expect(response.status()).toBe(200)
  const body = await response.json()
  expect(body.data.items.length).toBeGreaterThan(0)
  expect(body.data.items[0].type).toBe(type)
  return body.data.items[0].href as string
}

async function openFirstGlobalSearchResult(page: Page, query: string) {
  const input = page.getByLabel(/Global search|全局搜索/)
  await input.fill(query)
  const panel = page.locator('.global-search-panel')
  await expect(panel).toBeVisible()
  const firstResult = panel.locator('.global-search-result').first()
  await expect(firstResult).toBeVisible()
  await firstResult.click()
}

test.describe('Global quick search', () => {
  test('admin can search and open asset, device, driver, and alert contexts', async ({ page }) => {
    await loginAs(page, 'admin')
    await expect(page.locator('.sidebar-subtitle')).toContainText(projectVersion)
    await expect(page.getByLabel(/Global search|全局搜索/)).toBeVisible()

    const assetHref = await firstSearchHref(page, '沪A1002', 'asset')
    await openFirstGlobalSearchResult(page, '沪A1002')
    await expect(page).toHaveURL(new RegExp(assetHref.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')))
    await expect(page.locator('main')).toContainText('沪A1002')

    const deviceHref = await firstSearchHref(page, 'MDVR', 'device')
    await page.goto('/')
    await openFirstGlobalSearchResult(page, 'MDVR')
    await expect(page).toHaveURL(new RegExp(deviceHref.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')))
    await expect(page.locator('main')).toContainText(/Device Details|设备详情/)

    const driverHref = await firstSearchHref(page, '张明', 'driver')
    await page.goto('/')
    await openFirstGlobalSearchResult(page, '张明')
    await expect(page).toHaveURL(new RegExp(driverHref.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')))
    await expect(page.locator('.resource-drawer')).toContainText('张明')

    const alertHref = await firstSearchHref(page, 'Overspeed', 'alert')
    await page.goto('/')
    await openFirstGlobalSearchResult(page, 'Overspeed')
    await expect(page).toHaveURL(new RegExp(alertHref.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')))
    await expect(page.getByRole('heading', { name: /Alert Detail|告警详情/ })).toBeVisible()
  })

  test('organization scoped search does not leak resources outside scope', async ({ page }) => {
    await loginAs(page, 'east_ops')

    const visible = await apiGet(page, `/api/search?q=${encodeURIComponent('沪A1002')}&types=asset`)
    expect(visible.status()).toBe(200)
    expect((await visible.json()).data.items.length).toBeGreaterThan(0)

    const hidden = await apiGet(page, `/api/search?q=${encodeURIComponent('王强')}&types=driver`)
    expect(hidden.status()).toBe(200)
    expect((await hidden.json()).data.items).toEqual([])
  })
})
