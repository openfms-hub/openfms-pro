import { expect, test } from '@playwright/test'
import { apiGet, listItems, loginAs, projectVersion } from './helpers'

test.describe.serial('Driver management', () => {
  test('tenant administrator manages a driver lifecycle from the workspace', async ({ page }) => {
    const consoleErrors: string[] = []
    page.on('console', message => { if (message.type() === 'error') consoleErrors.push(message.text()) })
    await loginAs(page, 'admin')
    await page.goto('/drivers')
    await expect(page.locator('.sidebar-subtitle')).toContainText(projectVersion)
    await expect(page.getByRole('heading', { name: /Drivers|司机管理/ })).toBeVisible()
    await expect(page.locator('.resource-table')).toBeVisible()
    const initialResponse = await apiGet(page, '/api/drivers?page=1&page_size=100')
    expect(initialResponse.ok()).toBeTruthy()
    const initialNames = listItems((await initialResponse.json()).data).map((item: any) => item.name)
    expect(initialNames).toEqual(expect.arrayContaining(['张明', '李娜', '王强']))

    const suffix = Date.now().toString()
    const name = `E2E 司机 ${suffix}`
    const employeeNo = `E2E-DRV-${suffix}`
    await page.getByRole('button', { name: /Create driver|新建司机/ }).click()
    const dialog = page.getByRole('dialog')
    await dialog.getByLabel(/Name|姓名/).fill(name)
    await dialog.getByLabel(/Employee No.|工号/).fill(employeeNo)
    await dialog.getByLabel(/Organization|所属组织/).selectOption({ label: '上海城市配送车队' })
    await dialog.getByLabel(/Phone|手机号/).fill('13900009999')
    await dialog.getByLabel(/Email|邮箱/).fill(`driver-${suffix}@openfms.local`)
    await dialog.getByLabel(/License No.|驾驶证号/).fill(`E2E-LIC-${suffix}`)
    await dialog.getByLabel(/License class|准驾类型/).fill('B2')
    await dialog.getByLabel(/License expiry|证照到期日/).fill('2032-12-31')
    await page.screenshot({ path: '/tmp/openfms-v112-driver-modal.png' })
    await dialog.getByRole('button', { name: /Save|保存/ }).click()

    await expect(page.locator('tbody')).toContainText(name)
    const row = page.locator('tbody tr').filter({ hasText: name })
    await row.getByRole('button', { name: /Inspect|查看详情/ }).click()
    const drawer = page.locator('.resource-drawer')
    await expect(drawer).toContainText(employeeNo)
    await expect(drawer).toContainText('B2')
    await expect(drawer).toContainText(/No active asset assignment|暂无有效资产指派/)
    await page.screenshot({ path: '/tmp/openfms-v112-driver-drawer.png' })

    await drawer.getByRole('button', { name: /Suspend|暂停执业/ }).click()
    await expect(drawer).toContainText(/Suspended|暂停/)
    await drawer.getByRole('button', { name: /Enable|启用/ }).click()
    await expect(drawer).toContainText(/Active|正常/)
    page.once('dialog', confirmation => confirmation.accept())
    await drawer.getByRole('button', { name: /Disable|停用/ }).click()
    await expect(drawer).toContainText(/Inactive|停用/)
    await expect(drawer.getByRole('button', { name: /Enable|启用/ })).toBeVisible()
    expect(consoleErrors).toEqual([])
  })

  test('east operator sees only Shanghai drivers and no write controls', async ({ page }) => {
    await loginAs(page, 'east_ops')
    await page.goto('/drivers')
    await expect(page.locator('.resource-table')).toBeVisible()
    await expect(page.locator('tbody')).not.toContainText('王强')
    await expect(page.getByRole('button', { name: /Create driver|新建司机/ })).toHaveCount(0)
    const response = await apiGet(page, '/api/drivers?page=1&page_size=100')
    expect(response.ok()).toBeTruthy()
    const names = listItems((await response.json()).data).map((item: any) => item.name)
    expect(names).toEqual(expect.arrayContaining(['张明', '李娜']))
    expect(names).not.toContain('王强')
  })

  test('west operator sees only the Beijing driver', async ({ page }) => {
    await loginAs(page, 'west_ops')
    await page.goto('/drivers')
    await expect(page.locator('tbody')).toContainText('王强')
    await expect(page.locator('tbody')).not.toContainText('张明')
    const response = await apiGet(page, '/api/drivers?page=1&page_size=100')
    expect(response.ok()).toBeTruthy()
    expect(listItems((await response.json()).data).map((item: any) => item.name)).toEqual(['王强'])
  })

  test('no-scope account can login but cannot view driver resources', async ({ page }) => {
    await loginAs(page, 'noscope')
    await page.goto('/drivers')
    await expect(page.locator('main .empty')).toContainText(/No visible business scope|暂无可见业务范围/)
    expect((await apiGet(page, '/api/drivers')).status()).toBe(403)
  })
})
