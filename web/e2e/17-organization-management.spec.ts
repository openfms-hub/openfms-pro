import { expect, test } from '@playwright/test'
import { loginAs } from './helpers'

test('tenant administrator can manage the organization lifecycle', async ({ page }) => {
  await loginAs(page, 'admin')
  await page.goto('/organizations')

  await expect(page.getByText(/Commercial Fleet Platform v\d+\.\d+/i)).toBeVisible()
  await expect(page.getByRole('heading', { name: /Organization Management|组织管理/ })).toBeVisible()
  const tree = page.getByRole('tree', { name: /Organization tree|组织树/ })
  await expect(tree).toContainText('OpenFMS Demo')
  await expect(tree).toContainText('上海城市配送车队')
  await expect(tree).toContainText('北京干线运输车队')
  await expect(tree).toContainText('生命周期验收组织')

  const rootRow = tree.getByRole('treeitem').filter({ hasText: 'OpenFMS Demo' }).first()
  await rootRow.locator('.organization-tree-select').click()
  await expect(page.getByRole('button', { name: /Create child|创建下级组织/ })).toBeVisible()
  await expect(page.getByRole('button', { name: /^(Edit|编辑)$/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /^(Deactivate|停用)$/ })).toHaveCount(0)
  await expect(page.getByRole('button', { name: /^(Archive|归档)$/ })).toHaveCount(0)

  const lifecycleRow = tree.getByRole('treeitem').filter({ hasText: 'LIFECYCLE-TEST' })
  await lifecycleRow.locator('.organization-tree-select').click()
  await expect(page.getByRole('heading', { name: '生命周期验收组织' })).toBeVisible()

  const suffix = Date.now()
  const code = `E2E-ORG-${suffix}`
  const initialName = `E2E 验收组织 ${suffix}`
  const updatedName = `E2E 验收组织已编辑 ${suffix}`
  await page.getByRole('button', { name: /Create child|创建下级组织/ }).click()
  const createDialog = page.getByRole('dialog', { name: /Create child|创建下级组织/ })
  await createDialog.getByLabel(/Name|名称/).fill(initialName)
  await createDialog.getByLabel(/Code|编码/).fill(code)
  await createDialog.getByLabel(/Type|类型/).selectOption('department')
  await createDialog.getByRole('button', { name: /Save|保存/ }).click()

  await expect(page.getByRole('heading', { name: initialName })).toBeVisible()
  const organizationID = new URL(page.url()).searchParams.get('organization_id')
  expect(organizationID).toBeTruthy()
  await expect(page.getByText(code, { exact: false }).first()).toBeVisible()

  await page.getByRole('button', { name: /^(Edit|编辑)$/ }).click()
  const editDialog = page.getByRole('dialog', { name: /^(Edit|编辑)$/ })
  await editDialog.getByLabel(/Name|名称/).fill(updatedName)
  await editDialog.getByRole('button', { name: /Save|保存/ }).click()
  await expect(page.getByRole('heading', { name: updatedName })).toBeVisible()

  page.once('dialog', dialog => dialog.accept())
  await page.getByRole('button', { name: /^(Deactivate|停用)$/ }).click()
  await expect(page.getByRole('button', { name: /^(Activate|启用)$/ })).toBeVisible()
  await expect(page.locator('.organization-detail-title .badge')).toHaveText('inactive')

  await page.getByRole('button', { name: /^(Activate|启用)$/ }).click()
  await expect(page.getByRole('button', { name: /^(Deactivate|停用)$/ })).toBeVisible()
  await expect(page.locator('.organization-detail-title .badge')).toHaveText('active')

  await page.getByRole('link', { name: /View assets|查看资产/ }).click()
  await expect(page).toHaveURL(new RegExp(`/vehicles\\?organization_id=${organizationID}$`))
  await page.goto(`/organizations?organization_id=${organizationID}`)
  await expect(page.getByRole('heading', { name: updatedName })).toBeVisible()
  await page.screenshot({ path: '/tmp/openfms-v110-organization-management.png', fullPage: true })

  page.once('dialog', dialog => dialog.accept())
  await page.getByRole('button', { name: /^(Archive|归档)$/ }).click()
  await expect(page.locator('.organization-detail-title .badge')).toHaveText('archived')
  await expect(page.getByRole('button', { name: /^(Edit|编辑)$/ })).toHaveCount(0)
})
