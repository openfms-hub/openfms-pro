import { test, expect } from '@playwright/test'

test.describe('User Login Flow', () => {
  test('admin can login and see device list', async ({ page }) => {
    await page.goto('/login')

    await expect(page.locator('h1')).toHaveText('OpenFMS')

    await page.fill('input[type="text"]', 'admin')
    await page.fill('input[type="password"]', 'admin123')
    await page.click('button[type="submit"]')

    await page.waitForURL('/')

    await expect(page.locator('.app-layout')).toBeVisible()

    await page.click('a[href="/devices"]')
    await expect(page).toHaveURL('/devices')
    await expect(page.locator('h2')).toBeVisible()
    await expect(page.locator('tbody')).toContainText(/demo-mdvr|demo-jtt808-tracker/)
  })

  test('login fails with wrong credentials', async ({ page }) => {
    await page.goto('/login')

    await page.fill('input[type="text"]', 'admin')
    await page.fill('input[type="password"]', 'wrongpassword')
    await page.click('button[type="submit"]')

    await expect(page.locator('.error-banner')).toBeVisible()
    await expect(page).toHaveURL('/login')
  })

  test('unauthenticated user is redirected to login', async ({ page }) => {
    await page.goto('/')
    await expect(page).toHaveURL('/login')
  })

  test('logout returns to login page', async ({ page }) => {
    await page.goto('/login')
    await page.fill('input[type="text"]', 'admin')
    await page.fill('input[type="password"]', 'admin123')
    await page.click('button[type="submit"]')
    await page.waitForURL('/')

    await page.click('.logout-btn')
    await expect(page).toHaveURL('/login')
  })
})
