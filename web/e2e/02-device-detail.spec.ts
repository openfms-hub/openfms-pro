import { test, expect } from '@playwright/test'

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

    const response = await page.request.get('/api/devices')
    expect(response.ok()).toBeTruthy()
    const body = await response.json()
    expect(body.data).toBeDefined()

    const healthResponse = await page.request.get('/health')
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
    await expect(headers.nth(0)).toContainText(/Name|名称/)
    await expect(headers.nth(1)).toContainText(/Device ID|设备ID/)
    await expect(headers.nth(3)).toContainText(/Protocol|协议/)
    await expect(headers.nth(4)).toContainText(/Status|状态/)
  })

  test('device list search filters results', async ({ page }) => {
    await page.goto('/devices')
    await page.waitForSelector('.search-input')

    await page.fill('.search-input', 'nonexistent-device-xyz')
    await page.waitForTimeout(500)

    const emptyCell = page.locator('tbody td.empty')
    await expect(emptyCell).toBeVisible()
  })

  test('can fetch device location via API', async ({ page }) => {
    const devicesResponse = await page.request.get('/api/devices')
    const devicesBody = await devicesResponse.json()

    if (devicesBody.data && devicesBody.data.length > 0) {
      const deviceId = devicesBody.data[0].id
      const locationResponse = await page.request.get(`/api/devices/${deviceId}/location`)
      expect(locationResponse.ok()).toBeTruthy()
    }
  })
})
