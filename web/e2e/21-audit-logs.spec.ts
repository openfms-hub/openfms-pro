import { expect, test } from '@playwright/test'
import { loginAs, projectVersion } from './helpers'

test.describe.serial('Audit logs center', () => {
  test('admin can inspect and filter audit logs after an auditable account action', async ({ page }) => {
    test.setTimeout(60_000)
    await loginAs(page, 'admin')
    await expect(page.locator('.sidebar-subtitle')).toContainText(projectVersion)

    const token = await page.evaluate(() => localStorage.getItem('access_token'))
    expect(token).toBeTruthy()
    const headers = { Authorization: `Bearer ${token}` }
    const suffix = Date.now().toString()
    const username = `e2e_audit_${suffix}`
    let accountID = ''

    try {
      const accountResponse = await page.request.post('/api/accounts', {
        headers,
        data: {
          username,
          password: 'E2eAudit123!',
          display_name: `E2E Audit ${suffix}`,
          email: `${username}@openfms.local`,
          locale: 'zh-CN',
          timezone: 'Asia/Shanghai',
        },
      })
      expect(accountResponse.status()).toBe(201)
      accountID = (await accountResponse.json()).data.id

      const apiAuditResponse = await page.request.get(`/api/audit-logs?action=account.created&resource_id=${accountID}`, { headers })
      expect(apiAuditResponse.ok()).toBeTruthy()
      const apiAuditItems = (await apiAuditResponse.json()).data.items as any[]
      expect(apiAuditItems.some(item => item.resource_id === accountID && item.action === 'account.created')).toBeTruthy()

      await page.goto('/audit-logs')
      await expect(page.getByRole('heading', { name: /审计日志|Audit Logs/ })).toBeVisible()
      await expect(page.locator('.resource-table')).toBeVisible()
      await page.getByLabel(/动作|Action/).selectOption('account.created')
      await page.locator('.resource-filter-form button[type="submit"]').click()
      await expect(page.locator('tbody')).toContainText('account.created')
      await expect(page.locator('tbody')).toContainText(accountID)

      await page.getByRole('button', { name: /查看|View/ }).first().click()
      await expect(page.locator('.resource-drawer')).toContainText('account.created')
      await expect(page.locator('.resource-drawer')).toContainText(/after|变更后/i)
    } finally {
      if (accountID) {
        await page.request.delete(`/api/accounts/${accountID}`, { headers })
      }
    }
  })

  test('organization scoped operator cannot access tenant audit center', async ({ page }) => {
    await loginAs(page, 'east_ops')
    await expect(page.getByRole('link', { name: /审计日志|Audit Logs/ })).toHaveCount(0)

    const token = await page.evaluate(() => localStorage.getItem('access_token'))
    expect(token).toBeTruthy()
    const response = await page.request.get('/api/audit-logs', {
      headers: { Authorization: `Bearer ${token}` },
    })
    expect(response.status()).toBe(403)

    await page.goto('/audit-logs')
    await expect(page.getByText(/Permission denied|permission_denied|权限不足|无权/)).toBeVisible()
  })
})
