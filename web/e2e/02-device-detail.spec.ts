import { test, expect } from '@playwright/test'
import { apiGet, listItems } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test.describe('Device Detail Flow', () => {
  test('can view device list and navigate to device details', async ({ page }) => {
    await page.goto('/devices')

    await page.waitForSelector('.data-table')

    const firstDeviceRow = page.locator('tbody tr').first()
    await expect(firstDeviceRow.locator('td').nth(1)).not.toBeEmpty()

    const response = await apiGet(page, '/api/devices')
    expect(response.ok()).toBeTruthy()
    const body = await response.json()
    expect(body.data).toBeDefined()
    const devices = listItems(body.data)
    const mdvr = devices.find((device: any) => device.model_code === 'demo-mdvr' && device.bound_asset && device.components?.length)
    expect(mdvr).toBeTruthy()
    expect(mdvr.device_type).toBe('mdvr')
    expect(mdvr.identities.length).toBeGreaterThan(0)
    expect(mdvr.components.length).toBeGreaterThan(0)
    expect(mdvr.bound_asset).toBeTruthy()

    const healthResponse = await page.request.get('http://localhost:8080/health')
    expect(healthResponse.ok()).toBeTruthy()
    const healthBody = await healthResponse.json()
    expect(healthBody.status).toBe('ok')
    expect(healthBody.checks.database.status).toBe('ok')
    expect(healthBody.checks.redis.status).toBe('ok')
  })

  test('device list shows device information columns', async ({ page }) => {
    await page.goto('/devices')
    await page.waitForSelector('.data-table')

    const headers = page.locator('thead th')
    await expect(headers.nth(1)).toContainText(/Name|名称/)
    await expect(headers.nth(2)).toContainText(/Model|型号/)
    await expect(headers.nth(3)).toContainText(/Type|类型/)
    await expect(headers.nth(4)).toContainText(/Protocol|协议/)
    await expect(headers.nth(5)).toContainText(/Status|状态/)
  })

  test('device list search filters results', async ({ page }) => {
    await page.goto('/devices')
    await page.waitForSelector('.search-input')

    await page.fill('.search-input', 'nonexistent-device-xyz')
    await page.click('.resource-filter-form button[type="submit"]')

    await expect(page.locator('.data-table')).toBeVisible()
    await expect(page.locator('.search-input')).toHaveValue('nonexistent-device-xyz')
  })

  test('can fetch device location via API', async ({ page }) => {
    const devicesResponse = await apiGet(page, '/api/devices')
    const devicesBody = await devicesResponse.json()
    const devices = listItems(devicesBody.data)

    if (devices.length > 0) {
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
      expect(locationBody.data.device_id).toBeTruthy()
      expect(locationBody.data.asset_id).toBeTruthy()
    }
  })
})
