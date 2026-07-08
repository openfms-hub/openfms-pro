import { expect, test } from '@playwright/test'
import { apiGet, loginAs } from './helpers'

test.describe('Scope Enforcement Flow', () => {
  test('tenant admin can see unknown devices', async ({ page }) => {
    await loginAs(page, 'admin')

    const res = await apiGet(page, '/api/unknown-devices')
    expect(res.status()).toBe(200)
    const body = await res.json()
    expect(Array.isArray(body.data)).toBe(true)
    expect(body.data.length).toBeGreaterThan(0)
  })

  test('organization user cannot see unknown devices', async ({ page }) => {
    await loginAs(page, 'east_ops')

    await page.goto('/unknown-devices')
    await expect(page.getByText('Permission denied or resource not found')).toBeVisible()
  })

  test('no-scope user can login but sees no business assets', async ({ page }) => {
    await loginAs(page, 'noscope')

    await page.goto('/vehicles')
    await expect(page.getByText('No visible business scope')).toBeVisible()
  })
})
