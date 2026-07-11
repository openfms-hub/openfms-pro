import { test, expect } from '@playwright/test'
import { apiGet, apiPost, listItems } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test.describe('Unknown Device Governance Flow', () => {
  test('can open unknown device governance page from navigation', async ({ page }) => {
    await page.click('a[href="/unknown-devices"]')
    await expect(page).toHaveURL('/unknown-devices')
    await expect(page.locator('.data-table')).toBeVisible()
    await expect(page.locator('tbody')).toContainText(/UNKNOWN-TEST-001|jtt808/)
  })

  test('status filter keeps the governance table usable', async ({ page }) => {
    await page.goto('/unknown-devices')
    await page.waitForSelector('.data-table')

    await page.selectOption('select[aria-label="Status Filter"], select[aria-label="状态筛选"]', 'new')
    await expect(page.locator('.data-table')).toBeVisible()
  })

  test('can claim an unknown device as a new managed device from the page', async ({ page }) => {
    await page.goto('/unknown-devices')
    await page.waitForSelector('.data-table')

    const claimRow = page.locator('tr', { hasText: 'UNKNOWN-CLAIM-001' }).first()
    await expect(claimRow).toBeVisible()
    if (!(await claimRow.getByText(/claimed|已认领/).count())) {
      await claimRow.getByRole('button', { name: /Claim|认领/ }).click()
      await page.getByLabel(/Device Name|设备名称/).fill('Claimed Unknown Device')
      await page.getByRole('button', { name: /Save|保存/ }).click()
    }

    await expect(page.locator('tr', { hasText: 'UNKNOWN-CLAIM-001' }).first()).toContainText(/claimed|已认领/)
  })

  test('unknown device API exposes governance fields', async ({ page }) => {
    const response = await apiGet(page, '/api/unknown-devices')
    expect(response.ok()).toBeTruthy()
    const body = await response.json()
    const unknownDevices = listItems(body.data)
    expect(unknownDevices.length).toBeGreaterThan(0)

    const unknown = unknownDevices[0]
    expect(unknown.id).toBeTruthy()
    expect(unknown.protocol).toBeTruthy()
    expect(unknown.identity_type).toBeTruthy()
    expect(unknown.raw_value).toBeTruthy()
    expect(unknown.status).toBeTruthy()
  })

  test('can ignore and block an unknown device via API', async ({ page }) => {
    const listResponse = await apiGet(page, '/api/unknown-devices')
    expect(listResponse.ok()).toBeTruthy()
    const listBody = await listResponse.json()
    const unknownDevices = listItems(listBody.data)
    const unknown = unknownDevices.find((item: any) => item.raw_value === 'UNKNOWN-TEST-001') ?? unknownDevices[0]
    expect(unknown).toBeTruthy()

    const ignoreResponse = await apiPost(page, `/api/unknown-devices/${unknown.id}/ignore`, {})
    expect(ignoreResponse.ok()).toBeTruthy()
    const ignored = await ignoreResponse.json()
    expect(ignored.data.status).toBe('ignored')

    const blockResponse = await apiPost(page, `/api/unknown-devices/${unknown.id}/block`, {})
    expect(blockResponse.ok()).toBeTruthy()
    const blocked = await blockResponse.json()
    expect(blocked.data.status).toBe('blocked')
  })
})
