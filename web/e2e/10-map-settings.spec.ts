import { test, expect } from '@playwright/test'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test('admin can view map provider settings', async ({ page }) => {
  await page.click('a[href="/map-settings"]')
  await expect(page).toHaveURL('/map-settings')
  await expect(page.getByRole('heading', { name: /Map Settings|地图设置/ })).toBeVisible()
  await expect(page.getByText(/OpenStreetMap|osm|Amap|amap/).first()).toBeVisible()
  await expect(page.getByText(/Coordinate|坐标/).first()).toBeVisible()
})
