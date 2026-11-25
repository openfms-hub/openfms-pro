import { expect, test, type Page } from '@playwright/test'
import { loginAs } from './helpers'

const headingNames = {
  vehicles: /Vehicles|车辆管理|资产/i,
  devices: /Devices|设备管理/i,
  alertRules: /Alert Rules|告警规则/i,
  geofences: /Geofences|地理围栏/i,
  unknownDevices: /Unknown Devices|未知设备治理/i,
}

async function openResourcePage(page: Page, path: string, heading: RegExp) {
  await page.goto(path)
  await expect(page.getByRole('heading', { name: heading })).toBeVisible()
  await expect(page.getByRole('table')).toBeVisible()
  await expect(page.getByRole('navigation', { name: /Resource pagination|资源分页/i })).toBeVisible()
}

test.describe('Resource workspace operations', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin')
  })

  test('asset workspace supports query, selection, drawer close, and pagination operations', async ({ page }) => {
    await page.getByRole('link', { name: /Vehicles|车辆|资产/i }).click()

    await expect(page.getByRole('heading', { name: headingNames.vehicles })).toBeVisible()
    await expect(page.getByRole('table')).toBeVisible()

    await page.locator('.resource-filter-form input[aria-label="Search"], .resource-filter-form input[aria-label="搜索"]').first().fill('沪A1002')
    const targetRow = page.getByRole('row', { name: /沪A1002/ }).first()
    await expect(targetRow).toBeVisible()

    await targetRow.getByRole('checkbox', { name: /Select row|选择行/i }).check()
    await expect(page.getByText(/Selected\s+1|已选择\s*1/i)).toBeVisible()

    await page.getByRole('button', { name: /Clear selection|清除选择/i }).click()
    await expect(page.getByText(/Selected\s+1|已选择\s*1/i)).toHaveCount(0)

    await targetRow.getByRole('button', { name: /Inspect|查看摘要|查看/i }).click()
    await expect(page.getByRole('heading', { name: /Asset Summary|资产摘要/i })).toBeVisible()
    await page.getByRole('button', { name: /Close drawer|关闭/i }).click()
    await expect(page.getByRole('heading', { name: /Asset Summary|资产摘要/i })).toHaveCount(0)

    const pagination = page.getByRole('navigation', { name: /Resource pagination|资源分页/i })
    await expect(pagination).toBeVisible()
    const pageSize = page.getByLabel(/Page size|每页/i)
    await expect(pageSize).toBeVisible()
    await pageSize.selectOption('50')
    await expect(page).toHaveURL(/page_size=50/)
    await expect(page.getByRole('table')).toBeVisible()
    await expect(pagination).toBeVisible()
    await expect(pageSize).toHaveValue('50')
  })

  test('follower resource pages expose heading, filters, table, and pagination shell', async ({ page }) => {
    const resources = [
      {
        path: '/devices',
        heading: headingNames.devices,
        filter: page.locator('.resource-filter-form input[aria-label="Search"], .resource-filter-form input[aria-label="搜索"]').first(),
      },
      {
        path: '/alert-rules',
        heading: headingNames.alertRules,
        filter: page.locator('.resource-filter-form input[aria-label="Search"], .resource-filter-form input[aria-label="搜索"]').first(),
      },
      {
        path: '/geofences',
        heading: headingNames.geofences,
        filter: page.locator('.resource-filter-form input[aria-label="Search"], .resource-filter-form input[aria-label="搜索"]').first(),
      },
      {
        path: '/unknown-devices',
        heading: headingNames.unknownDevices,
        filter: page.getByLabel(/Status Filter|状态筛选/i),
      },
    ]

    for (const resource of resources) {
      await openResourcePage(page, resource.path, resource.heading)
      await expect(resource.filter).toBeVisible()
    }
  })
})
