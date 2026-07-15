import { expect, test } from '@playwright/test'
import { loginAs, projectVersion } from './helpers'

test.describe('Dockable organization tree', () => {
  test('asset workspace supports hidden left and right dock positions', async ({ page }) => {
    await loginAs(page, 'admin')
    await page.goto('/vehicles')

    await expect(page.getByText(projectVersion)).toBeVisible()
    await expect(page.getByLabel(/Organization tree panel|组织树面板/)).toHaveCount(0)

    await page.getByRole('button', { name: /Dock organization tree left|组织树左侧停靠/ }).click()
    const leftPanel = page.getByLabel(/Organization tree panel|组织树面板/)
    await expect(leftPanel).toBeVisible()
    await expect(leftPanel).toHaveClass(/dock-left/)
    await expect(page.locator('.resource-workspace-dock-layout')).toHaveClass(/dock-left/)
    await expect(leftPanel).toContainText('上海城市配送车队')

    await page.getByRole('button', { name: /Dock organization tree right|组织树右侧停靠/ }).click()
    const rightPanel = page.getByLabel(/Organization tree panel|组织树面板/)
    await expect(rightPanel).toHaveClass(/dock-right/)
    await expect(page.locator('.resource-workspace-dock-layout')).toHaveClass(/dock-right/)

    await page.reload()
    await expect(page.getByLabel(/Organization tree panel|组织树面板/)).toHaveClass(/dock-right/)

    await page.getByRole('button', { name: /Hide organization tree|隐藏组织树/ }).click()
    await expect(page.getByLabel(/Organization tree panel|组织树面板/)).toHaveCount(0)
  })

  test('docked organization tree filters assets without changing global scope', async ({ page }) => {
    await loginAs(page, 'admin')

    const globalScope = page.getByRole('button', { name: /Organization scope|组织范围/ })
    await globalScope.click()
    await page.locator('.global-scope-popover').getByText('上海城市配送车队').click()
    await page.goto('/vehicles')

    await page.getByRole('button', { name: /Dock organization tree left|组织树左侧停靠/ }).click()
    const panel = page.getByLabel(/Organization tree panel|组织树面板/)
    await expect(panel).toContainText('浦东运营部')
    await expect(panel).not.toContainText('北京干线运输车队')
    await panel.getByText('浦东运营部').click()

    await expect(page).toHaveURL(/\/vehicles\?.*organization_id=/)
    await expect(panel.locator('.organization-tree-row.selected')).toContainText('浦东运营部')
    await expect(globalScope).toContainText('上海城市配送车队')

    await panel.getByRole('button', { name: /Clear|清除/ }).click()
    await expect(page).not.toHaveURL(/organization_id=/)
    await expect(globalScope).toContainText('上海城市配送车队')
  })
})
