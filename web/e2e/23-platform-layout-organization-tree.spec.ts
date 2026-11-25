import { expect, test } from '@playwright/test'
import { loginAs, projectVersion } from './helpers'

test.describe('Platform layout and organization tree', () => {
  test('admin can switch global organization scope from a tree picker', async ({ page }) => {
    await loginAs(page, 'admin')

    await expect(page.getByText(projectVersion)).toBeVisible()
    const globalScope = page.getByRole('button', { name: /Organization scope|组织范围/ })
    await expect(globalScope).toContainText(/All tenant organizations|当前租户全部组织/)

    await globalScope.click()
    const popover = page.locator('.global-scope-popover')
    await expect(popover.getByRole('tree', { name: /Organization tree|组织树/ })).toBeVisible()
    await expect(popover).toContainText('OpenFMS Demo')
    await expect(popover).toContainText('上海城市配送车队')
    await popover.getByText('上海城市配送车队').click()

    await expect(globalScope).toContainText('上海城市配送车队')
    const storedScope = await page.evaluate(() => localStorage.getItem('openfms.active_organization_scope'))
    expect(storedScope).toContain('organization')
  })

  test('asset workspace uses a page-level organization tree filter inside the global scope', async ({ page }) => {
    await loginAs(page, 'admin')

    const globalScope = page.getByRole('button', { name: /Organization scope|组织范围/ })
    await globalScope.click()
    await page.locator('.global-scope-popover').getByText('上海城市配送车队').click()
    await page.goto('/vehicles')

    await page.getByRole('button', { name: /Dock organization tree left|停靠组织树到左侧/ }).click()
    const treePanel = page.locator('.dockable-organization-tree-panel')
    await expect(treePanel).toContainText(/Current organization and descendants|当前组织及下级组织/)
    await expect(treePanel).toContainText('上海城市配送车队')
    await expect(treePanel).toContainText('浦东运营部')
    await expect(treePanel).not.toContainText('北京干线运输车队')
    await treePanel.getByRole('button', { name: '浦东运营部' }).click()

    await expect(page).toHaveURL(/\/vehicles\?.*organization_id=/)
    await expect(treePanel).toContainText('浦东运营部')
    await expect(globalScope).toContainText('上海城市配送车队')

    await page.getByRole('button', { name: /Reset Filters|重置筛选/ }).click()
    await expect(page).not.toHaveURL(/organization_id=/)
    await expect(globalScope).toContainText('上海城市配送车队')
  })

  test('organization scoped operator only sees authorized organization subtree', async ({ page }) => {
    await loginAs(page, 'east_ops')

    const globalScope = page.getByRole('button', { name: /Organization scope|组织范围/ })
    await globalScope.click()
    const popover = page.locator('.global-scope-popover')
    await expect(popover).toContainText('上海城市配送车队')
    await expect(popover).not.toContainText('北京干线运输车队')
    await expect(popover).not.toContainText(/All tenant organizations|当前租户全部组织/)
  })
})
