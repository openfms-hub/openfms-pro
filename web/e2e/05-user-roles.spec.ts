import { test, expect } from '@playwright/test'
import { apiGet, listItems } from './helpers'

test.describe('User Permissions and Roles Flow', () => {
  test('admin user can access all pages', async ({ page }) => {
    await page.goto('/login')
    await page.fill('input[type="text"]', 'admin')
    await page.fill('input[type="password"]', 'admin123')
    await page.click('button[type="submit"]')
    await page.waitForURL('/')

    const navItems = page.locator('aside nav a')
    const count = await navItems.count()
    expect(count).toBeGreaterThanOrEqual(6)

    for (const path of ['/devices', '/vehicles', '/fleets', '/alerts', '/geofences']) {
      await page.goto(path)
      await expect(page.locator('.app-layout')).toBeVisible()
    }
  })

  test('admin can list users via API', async ({ page }) => {
    await page.goto('/login')
    await page.fill('input[type="text"]', 'admin')
    await page.fill('input[type="password"]', 'admin123')
    await page.click('button[type="submit"]')
    await page.waitForURL('/')

    const response = await apiGet(page, '/api/users')
    expect(response.ok()).toBeTruthy()

    const body = await response.json()
    expect(body.data).toBeDefined()
    expect(listItems(body.data).length).toBeGreaterThan(0)
  })

  test('admin can list roles via API', async ({ page }) => {
    await page.goto('/login')
    await page.fill('input[type="text"]', 'admin')
    await page.fill('input[type="password"]', 'admin123')
    await page.click('button[type="submit"]')
    await page.waitForURL('/')

    const response = await apiGet(page, '/api/roles')
    expect(response.ok()).toBeTruthy()

    const body = await response.json()
    expect(body.data).toBeDefined()
    expect(listItems(body.data).length).toBeGreaterThan(0)
  })

  test('unauthenticated API request returns 401', async ({ page }) => {
    const response = await page.request.get('/api/devices')
    expect(response.status()).toBe(401)
  })

  test('sidebar shows user display name and logout button', async ({ page }) => {
    await page.goto('/login')
    await page.fill('input[type="text"]', 'admin')
    await page.fill('input[type="password"]', 'admin123')
    await page.click('button[type="submit"]')
    await page.waitForURL('/')

    await expect(page.locator('.sidebar-user')).toBeVisible()
    await expect(page.locator('.logout-btn')).toBeVisible()
  })
})
