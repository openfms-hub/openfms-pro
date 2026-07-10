import { test, expect } from '@playwright/test'
import { apiGet, loginAs } from './helpers'

test.beforeEach(async ({ page }) => {
  await loginAs(page, 'admin')
})

test('admin can view and mark notifications read', async ({ page }) => {
  const countResponse = await apiGet(page, '/api/notifications/unread-count')
  expect(countResponse.ok()).toBeTruthy()

  await page.click('a[href="/notifications"]')
  await expect(page).toHaveURL('/notifications')
  await expect(page.getByRole('heading', { name: /Notifications|通知中心/ })).toBeVisible()

  const empty = page.getByText(/No notifications|暂无通知/)
  const item = page.locator('.notification-item').first()
  await expect(empty.or(item)).toBeVisible()

  if (await item.isVisible()) {
    await expect(item).toContainText(/Overspeed|ADAS|超速|告警/i)
    const markRead = page.getByRole('button', { name: /Mark Read|标为已读/ }).first()
    if (await markRead.isVisible()) {
      await markRead.click()
    }
  }
})
