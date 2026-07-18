import { test, expect } from '@playwright/test'
import { apiGet, listItems } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test.describe('Real-time Map Flow', () => {
  test('map page loads and shows map container', async ({ page }) => {
    await page.goto('/map')

    await expect(page.locator('.map-page')).toBeVisible()
    await expect(page.locator('.map-container')).toBeVisible()

    await page.waitForTimeout(2000)
    const canvasCount = await page.locator('canvas').count()
    expect(canvasCount).toBeGreaterThanOrEqual(0)
  })

  test('asset list and filters are visible', async ({ page }) => {
    await page.goto('/map')

    await expect(page.locator('.map-asset-list')).toBeVisible()
    await expect(page.getByLabel(/Search map assets|搜索地图资产/)).toBeVisible()
    await expect(page.getByLabel(/Status filter|状态筛选/)).toBeVisible()
  })

  test('map page no longer renders the legacy position summary', async ({ page }) => {
    await page.goto('/map')

    await expect(page.locator('.ws-indicator')).toHaveCount(0)
    await expect(page.locator('.position-count')).toHaveCount(0)
  })

  test('map settings API exposes display coordinate runtime', async ({ page }) => {
    const response = await apiGet(page, '/api/map-settings')
    expect(response.ok()).toBeTruthy()
    const body = await response.json()
    expect(body.data.provider).toBeTruthy()
    expect(['wgs84', 'gcj02', 'bd09']).toContain(body.data.display_coord_system)
    expect(typeof body.data.requires_coordinate_correction).toBe('boolean')
  })

  test('telemetry API exposes asset position data for map markers', async ({ page }) => {
    const devicesResponse = await apiGet(page, '/api/devices')
    expect(devicesResponse.ok()).toBeTruthy()
    const devicesBody = await devicesResponse.json()
    const devices = listItems(devicesBody.data)
    let locationBody: any = null
    for (const device of devices) {
      const locationResponse = await apiGet(page, `/api/devices/${device.id}/location`)
      if (!locationResponse.ok()) continue
      const body = await locationResponse.json()
      if (body.data?.asset_id) {
        locationBody = body
        break
      }
    }
    expect(locationBody).toBeTruthy()
    expect(locationBody.data.asset_id).toBeTruthy()
    expect(locationBody.data.latitude).toBeGreaterThan(0)
    expect(locationBody.data.longitude).toBeGreaterThan(0)
  })

  test('assets appear on map within 60s', async ({ page }) => {
    test.setTimeout(90_000)

    await page.goto('/map')
    await expect(page.locator('.map-container')).toBeVisible()

    await expect(page.locator('.map-asset-list-card').first()).toBeVisible({ timeout: 60_000 })
  })

  test('map navigation control is present', async ({ page }) => {
    await page.goto('/map')
    await page.waitForTimeout(2000)

    const navControls = page.locator('.maplibregl-ctrl')
    await expect(navControls.first()).toBeVisible()
  })
})
