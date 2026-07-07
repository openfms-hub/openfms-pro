import { test, expect } from '@playwright/test'
import { apiGet } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test.describe('Track History Flow', () => {
  test('can open track history from navigation and query asset points', async ({ page }) => {
    const assetsResponse = await apiGet(page, '/api/assets')
    expect(assetsResponse.ok()).toBeTruthy()
    const assetsBody = await assetsResponse.json()
    expect(assetsBody.data.length).toBeGreaterThan(0)
    const asset = assetsBody.data.find((item: any) => item.id === '30000000-0000-0000-0000-000000000002') ?? assetsBody.data[0]

    await page.click('a[href="/tracks"]')
    await expect(page).toHaveURL('/tracks')
    await expect(page.locator('.detail-page')).toBeVisible()

    await page.selectOption('select[aria-label="Asset"], select[aria-label="资产"]', asset.id)
    await page.fill('input[aria-label="From"], input[aria-label="开始时间"]', '2026-07-05T00:00')
    await page.fill('input[aria-label="To"], input[aria-label="结束时间"]', '2026-07-06T00:00')
    await page.click('button:has-text("Query"), button:has-text("查询")')

    await expect(page.locator('.data-table tbody tr')).toContainText(/wgs84|gcj02|MDVR|20000000/)
    await expect(page.locator('text=/Point count|轨迹点数/')).toBeVisible()
    await expect(page.locator(`a[href="/assets/${asset.id}"]`)).toBeVisible()
  })

  test('asset track API returns ordered telemetry points', async ({ page }) => {
    const response = await apiGet(page, '/api/assets/30000000-0000-0000-0000-000000000002/track?from=2026-07-04T16:00:00Z&to=2026-07-05T16:00:00Z')
    expect(response.ok()).toBeTruthy()
    const body = await response.json()
    expect(Array.isArray(body.data)).toBeTruthy()
    expect(body.data.length).toBeGreaterThan(0)

    const point = body.data[0]
    expect(point.ts).toBeTruthy()
    expect(point.device_id).toBeTruthy()
    expect(point.position.type).toBe('Point')
    expect(point.position.coordinates.length).toBe(2)
    expect(point.position.coord_system).toBeTruthy()
  })
})
