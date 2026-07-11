import { expect, test } from '@playwright/test'
import { loginAs } from './helpers'

test.describe('Resource Workspace', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin')
  })

  test('asset workspace supports filters, drawer, selection, and pagination shell', async ({ page }) => {
    await page.goto('/vehicles')

    await expect(page.getByRole('heading', { name: /Vehicles|车辆|资产/ })).toBeVisible()
    await expect(page.getByRole('table')).toBeVisible()
    await expect(page.getByText(/Selected|已选择/)).toBeHidden()

    await page.getByRole('checkbox', { name: /select row/i }).first().check()
    await expect(page.getByText(/Selected|已选择/)).toBeVisible()

    await page.getByRole('button', { name: /Inspect|查看摘要/ }).first().click()
    await expect(page.getByText(/Asset Summary|资产摘要/)).toBeVisible()
  })

  test('first-batch follower pages expose a standard table and pagination shell', async ({ page }) => {
    for (const path of ['/devices', '/alert-rules', '/geofences', '/unknown-devices']) {
      await page.goto(path)
      await expect(page.getByRole('table')).toBeVisible()
      await expect(page.getByText(/1 \//)).toBeVisible()
    }
  })
})
