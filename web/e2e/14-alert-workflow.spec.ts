import { expect, test } from '@playwright/test'
import { loginAs } from './helpers'

test.describe('Alert workflow', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin')
  })

  test('operator can inspect and handle an alert', async ({ page }) => {
    await page.goto('/alerts')
    await expect(page.getByRole('heading', { name: /Alert Center|告警中心/i })).toBeVisible()
    await expect(page.getByRole('table')).toBeVisible()

    const row = page.getByRole('row', { name: /ADAS|Overspeed|Offline|告警|超速|离线|预警/i }).first()
    await expect(row).toBeVisible()

    await row.getByRole('button', { name: /Detail|详情|查看/i }).click()
    await expect(page.getByRole('heading', { name: /Alert Detail|告警详情/i })).toBeVisible()
    await expect(page.getByRole('heading', { name: /Timeline|时间线/i })).toBeVisible()

    const comment = `E2E checked alert context ${Date.now()}`
    await page.getByLabel(/Comment|备注/i).fill(comment)
    await page.getByRole('button', { name: /Add Comment|添加备注/i }).click()
    await expect(page.getByText(comment)).toBeVisible()
  })
})
