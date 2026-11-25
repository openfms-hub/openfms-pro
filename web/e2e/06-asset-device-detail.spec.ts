import { test, expect } from '@playwright/test'
import { apiGet, listItems } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test.describe('Asset and Device Detail Flow', () => {
  test('can navigate from vehicle list to asset detail', async ({ page }) => {
    await page.goto('/vehicles')
    await page.waitForSelector('.data-table tbody tr')

    const firstAssetLink = page.locator('tbody tr a[href^="/assets/"]').first()
    await expect(firstAssetLink).toBeVisible()
    await firstAssetLink.click()

    await expect(page).toHaveURL(/\/assets\/[0-9a-f-]+/)
    await expect(page.locator('.detail-page')).toBeVisible()
    await expect(page.locator('text=/Current State|实时状态/')).toBeVisible()
    await expect(page.getByRole('heading', { name: /Bound Devices|绑定设备/i })).toBeVisible()
  })

  test('can navigate from device list to device detail', async ({ page }) => {
    await page.goto('/devices')
    await page.waitForSelector('.data-table tbody tr')

    const firstDeviceLink = page.locator('tbody tr a[href^="/devices/"]').first()
    await expect(firstDeviceLink).toBeVisible()
    await firstDeviceLink.click()

    await expect(page).toHaveURL(/\/devices\/[0-9a-f-]+/)
    await expect(page.locator('.detail-page')).toBeVisible()
    await expect(page.locator('text=/Identities|设备身份/')).toBeVisible()
    await expect(page.locator('text=/Components|设备组件/')).toBeVisible()
  })

  test('asset detail API exposes state and bound devices', async ({ page }) => {
    const assetsResponse = await apiGet(page, '/api/assets')
    expect(assetsResponse.ok()).toBeTruthy()
    const assetsBody = await assetsResponse.json()
    const assets = listItems(assetsBody.data)
    expect(assets.length).toBeGreaterThan(0)

    const asset = assets[0]
    const detailResponse = await apiGet(page, `/api/assets/${asset.id}`)
    expect(detailResponse.ok()).toBeTruthy()
    const detailBody = await detailResponse.json()

    expect(detailBody.data.asset.id).toBe(asset.id)
    expect(detailBody.data.current_state).toBeDefined()
    expect(Array.isArray(detailBody.data.bound_devices)).toBeTruthy()
  })

  test('device detail API exposes identities, components, and bound asset', async ({ page }) => {
    const devicesResponse = await apiGet(page, '/api/devices')
    expect(devicesResponse.ok()).toBeTruthy()
    const devicesBody = await devicesResponse.json()
    const devices = listItems(devicesBody.data)
    const mdvr = devices.find((device: any) => device.model_code === 'demo-mdvr' && device.bound_asset) ?? devices.find((device: any) => device.bound_asset) ?? devices[0]
    expect(mdvr).toBeTruthy()

    const detailResponse = await apiGet(page, `/api/devices/${mdvr.id}`)
    expect(detailResponse.ok()).toBeTruthy()
    const detailBody = await detailResponse.json()

    expect(detailBody.data.id).toBe(mdvr.id)
    expect(Array.isArray(detailBody.data.identities)).toBeTruthy()
    expect(Array.isArray(detailBody.data.components)).toBeTruthy()
    expect(detailBody.data.bound_asset).toBeTruthy()
  })
})
