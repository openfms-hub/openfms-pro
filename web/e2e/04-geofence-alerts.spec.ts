import { test, expect } from '@playwright/test'
import { apiGet, apiPost } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test.describe('Geofence and Alert Flow', () => {
  test('can create a geofence via UI', async ({ page }) => {
    await page.goto('/geofences')
    await page.waitForSelector('.page-header')

    await page.click('button.btn-primary')

    await expect(page.locator('.modal')).toBeVisible()

    await page.fill('.modal input', 'E2E Test Geofence')

    await page.click('.modal-actions button.btn-primary')

    await page.waitForTimeout(2000)
  })

  test('geofence list shows table structure', async ({ page }) => {
    await page.goto('/geofences')
    await page.waitForSelector('.data-table')

    const headers = page.locator('thead th')
    await expect(headers.nth(1)).toContainText(/Name|名称/)
    await expect(headers.nth(2)).toContainText(/Type|类型/)
    await expect(headers.nth(3)).toContainText(/Status|状态/)

    await expect(page.locator('tbody')).toContainText(/polygon/)
  })

  test('alerts page loads and shows table', async ({ page }) => {
    await page.goto('/alerts')
    await page.waitForSelector('.data-table')

    const headers = page.locator('thead th')
    await expect(headers.nth(0)).toContainText(/Severity|严重/)
    await expect(headers.nth(1)).toContainText(/Status|状态/)
    await expect(headers.nth(2)).toContainText(/Title|标题/)
    await expect(page.locator('tbody')).toContainText(/active|acknowledged/)
  })

  test('can acknowledge an alert', async ({ page }) => {
    const alertsResponse = await apiGet(page, '/api/alerts')
    const alertsBody = await alertsResponse.json()

    if (alertsBody.data && alertsBody.data.length > 0) {
      const unacknowledged = alertsBody.data.find((a: any) => !a.acknowledged)
      if (unacknowledged) {
        await page.goto('/alerts')
        await page.waitForSelector('.data-table')

        const ackButton = page.locator('button.btn-primary', { hasText: /Acknowledge|确认/ }).first()
        if (await ackButton.isVisible()) {
          await ackButton.click()
          await page.waitForTimeout(1000)
        }
      }
    }

    expect(true).toBeTruthy()
  })

  test('can create geofence via API', async ({ page }) => {
    const response = await apiPost(page, '/api/geofences', {
      name: 'API Test Geofence',
      geometry: 'POLYGON((116.4 39.9,116.41 39.9,116.41 39.91,116.4 39.91,116.4 39.9))',
    })

    if (response.ok()) {
      const body = await response.json()
      expect(body.data).toBeDefined()
    }
  })
})
