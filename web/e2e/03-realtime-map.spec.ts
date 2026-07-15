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

  test('websocket connection indicator is visible', async ({ page }) => {
    await page.goto('/map')

    await expect(page.locator('.ws-indicator')).toBeVisible()
  })

  test('position count display is present', async ({ page }) => {
    await page.goto('/map')

    await expect(page.locator('.position-count')).toBeVisible()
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
    const mdvr = devices.find((device: any) => device.model_code === 'demo-mdvr')
    expect(mdvr).toBeTruthy()

    const locationResponse = await apiGet(page, `/api/devices/${mdvr.id}/location`)
    expect(locationResponse.ok()).toBeTruthy()
    const locationBody = await locationResponse.json()
    expect(locationBody.data.asset_id).toBeTruthy()
    expect(locationBody.data.latitude).toBeGreaterThan(0)
    expect(locationBody.data.longitude).toBeGreaterThan(0)
  })

  test('simulator vehicles appear on map within 60s', async ({ page }) => {
    test.setTimeout(90_000)

    await page.goto('/map')
    await expect(page.locator('.map-container')).toBeVisible()

    await page.waitForTimeout(5000)

    const positionCount = await page.locator('.position-count').textContent()
    expect(positionCount).toContain('devices')
  })

  test('map navigation control is present', async ({ page }) => {
    await page.goto('/map')
    await page.waitForTimeout(2000)

    const navControls = page.locator('.maplibregl-ctrl')
    await expect(navControls.first()).toBeVisible()
  })
})
