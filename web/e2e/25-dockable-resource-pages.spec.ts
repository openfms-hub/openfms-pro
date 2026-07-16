import { expect, test } from '@playwright/test'
import { loginAs, projectVersion } from './helpers'

const pages = [
  { path: '/devices', heading: /Devices|设备/ },
  { path: '/alerts', heading: /Alert Center|告警中心/ },
  { path: '/drivers', heading: /Drivers|司机/ },
]

test.describe('Dockable organization tree resource pages', () => {
  test('device alert and driver workspaces use the docked organization tree as page filters', async ({ page }) => {
    await loginAs(page, 'admin')

    for (const resourcePage of pages) {
      await page.goto(resourcePage.path)
      await expect(page.getByText(projectVersion)).toBeVisible()
      await expect(page.getByRole('heading', { name: resourcePage.heading })).toBeVisible()

      await page.getByRole('button', { name: /Dock organization tree left|组织树左侧停靠/ }).click()
      const panel = page.getByLabel(/Organization tree panel|组织树面板/)
      await expect(panel).toBeVisible()
      await expect(panel).toHaveClass(/dock-left/)
      await expect(panel).toContainText('上海城市配送车队')

      await panel.getByText('上海城市配送车队').click()
      await expect(page).toHaveURL(new RegExp(`${resourcePage.path.replace('/', '\\/')}\\?.*organization_id=`))
      await expect(panel.locator('.organization-tree-row.selected')).toContainText('上海城市配送车队')

      await panel.getByRole('button', { name: /Clear|清除/ }).click()
      await expect(page).not.toHaveURL(/organization_id=/)
    }
  })
})
